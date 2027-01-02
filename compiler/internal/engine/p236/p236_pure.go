package p236

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p235"
	"unsafe"
)

func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, T, U, V, W, X, o, d, e, Y, f, j, Z, p int32
	var q, r, aa, ab, s, g, ac, h, k, ad, t, u, v, ae, af, w int32
	var i, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var c, x, av, aw, y, z, ax, ay, az, aA, aB, aC, aD, aE, l, n int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, A, B, aN, aO, C, aP, aQ, D int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, E, bl int64
	var bm, F, bn, bo, bp, bq, G, H, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, I, J, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, K int64
	var bZ, b0, b1, b2, b3, L, b4, N, O, b5, P, Q float64
	R = m.G0
	b = R - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+832)) < 131073 {
		goto b
	}
	Fn8678(m, b+832)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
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
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if x == c {
		goto c
	}
	if x != 7 {
		goto k
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bZ) == 0 {
		goto c
	}
k:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	Fn10157(m, b+800, b+656, 139696, 3865344)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	V = Fn10129(m, b+640, 3128, 3)
	a = m.M
	if V != 0 {
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	W = Fn10129(m, b+624, 3120, 3)
	a = m.M
	if W != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	w = X
l:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	L = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = L
	i = w + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	b4 = *(*float64)(unsafe.Add(a, uint32(i)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b4
	if C != 6 {
		goto m
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	Fn8778(m, b+688, b+416)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(D+-1) {
		goto n
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+688))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto e
	}
f:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	Fn9870(m, b+752, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
o:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bk
p:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = L
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	b5 = *(*float64)(unsafe.Add(a, uint32(i)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b5
	if E != 6 {
		goto q
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	Fn8778(m, b+672, b+176)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(F+-1) {
		goto r
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+672))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto g
	}
h:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn9870(m, b+704, b+64, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bQ
s:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bS
t:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn224(m, b+704, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto u
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
v:
	m.G0 = b + 2880
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aB == 7 {
		goto w
	}
	e = o
x:
	if e == 0 {
		f = o
		goto y
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = Y
y:
	if f == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(j)>>16) != f {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + Z
	q = j & 65535
	r = q << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	b1 = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b1
z:
	l = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aI
	Fn9870(m, b+704, b+592, b+576, b+560)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = 0
	b2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aJ == 7 {
		goto A
	}
	g = s
B:
	if g == 0 {
		h = s
		goto C
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ac
C:
	if h == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(k)>>16) != h {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	t = d + ad
	u = k & 65535
	v = u << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	b3 = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b3
D:
	A = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	Fn9881(m, b+704, b+528, b+512)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = d
	goto l
w:
	e = base.I32_trunc_sat_f64_u(b0)
	goto x
i:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	Fn9162(m, b+704, b+608, 444072, 3865416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto z
A:
	g = base.I32_trunc_sat_f64_u(b2)
	goto B
j:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	Fn9162(m, b+704, b+544, 444040, 3865488)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto D
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	Fn10157(m, b+720, b+496, 96720, 6221184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	Fn9876(m, b+768, b+480, b+464, b+448, b+432)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto p
e:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	Fn10157(m, b+736, b+384, 96720, 3866136)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	Fn9876(m, b+752, b+368, b+352, b+336, b+320)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto o
n:
	if D == 0 {
		goto f
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	ag = Fn10003(m, b+400)
	a = m.M
	if ag == 0 {
		goto f
	}
	goto e
q:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	Fn10157(m, b+704, b+256, 96720, 6221256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	Fn9876(m, b+704, b+240, b+224, b+208, b+192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bI
	goto t
g:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	Fn10157(m, b+704, b+144, 96720, 3866208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	br = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn9876(m, b+704, b+128, b+112, b+96, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = by
	goto s
r:
	if F == 0 {
		goto h
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	an = Fn10003(m, b+160)
	a = m.M
	if an == 0 {
		goto h
	}
	goto g
u:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto v
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, bj, bk, bl, bm, bn, ad, bo, bp, bq, ae, br, bs, bt, af int32
	var ag, k, u, l, v, bu, n, w, ah, bv, o, x, ai, bw, p, y int32
	var aj, bx, by, ak, z, I, al, am, an, A, ao, ap, aq, ar, J, B int32
	var C, as, at, K, au, av, D, bz, aw, ax, L, E, bA, bB, bC, bD int32
	var g, ay, bE, F, N, bF int32
	var d, az, bG, bH, aA, aB, bI, bJ, aC, bK, bL, aD, aE, bM, bN, O int64
	var bO, aF, aG, bP, bQ, bR, bS, bT, bU, aH, aI, bV, bW, P, bX, aJ int64
	var aK, bY, bZ, b0, b1, b2, b3, aL, b4, b5, b6, b7, aM, b8, b9, ca int64
	var cb, cc, aN, cd, aO, ce, cf, cg, ch, aP, ci, cj, ck, cl, cm, cn int64
	var co, aQ, cp, q, Q, h, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, R, S, T, U, a2, a3, V, W, G, X, a4, Y, a5, Z, aa int64
	var a6, a7, ab, a8, a9, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, ba, i, cz, cA, bb, j, cB, cC, r, ac, bc, bd, f, be float64
	var c, H, bf, bg, s, bh, t, e float64
	bi = m.G0
	b = bi - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+720)) < 131073 {
		goto e
	}
	Fn8678(m, b+720)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	Fn9878(m, b+704, b+464, b+448)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if base.I32_wrap_i64(aA) != 4 {
		goto l
	}
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	bI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	aC = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	Fn9070(m, b+688, 3, b+416, b+400)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+688))
	i = cx
m:
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aE
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	Fn9878(m, b+608, b+384, b+368)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	bO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	if base.I32_wrap_i64(O) != 4 {
		goto n
	}
	aF = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	Fn9070(m, b+608, 3, b+336, b+320)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bS
	cz = *(*float64)(unsafe.Add(a, uint32(b)+688))
	j = cz
o:
	aH = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aI
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn9878(m, b+608, b+304, b+288)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	bX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
	if base.I32_wrap_i64(P) != 4 {
		goto p
	}
	aJ = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn9070(m, b+608, 3, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	cB = *(*float64)(unsafe.Add(a, uint32(b)+688))
	r = cB
q:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = j
	ag = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	l = Fn10049(m, u, 72)
	a = m.M
	v = k + l
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b5
	Fn10109(m, l, ag, b+224)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b7
	Fn10109(m, l, 1, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	Fn8761(m, b+672, b+192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = r
	n = Fn10049(m, u, 72)
	a = m.M
	w = k + n
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n + 16
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	Fn10109(m, n, ah, b+176)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	Fn10109(m, n, 1, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(n)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	cd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	Fn8761(m, b+608, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = j
	ac = *(*float64)(unsafe.Add(a, uint32(b)+608))
	o = Fn10049(m, u, 72)
	a = m.M
	x = k + o
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	Fn10109(m, o, ai, b+128)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	Fn10109(m, o, 1, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(o)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	ci = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	Fn8762(m, b+608, b+96)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = r
	p = Fn10049(m, u, 72)
	a = m.M
	y = k + p
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p + 16
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	Fn10109(m, p, aj, b+80)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	Fn10109(m, p, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(p)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	cp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	Fn8762(m, b+608, b+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	bc = float64(0)
	bd = *(*float64)(unsafe.Add(a, uint32(b)+608))
	f = base.F64_sub(ac, bd)
	if base.F64_lt(f, float64(1)) == 0 {
		be = bc
		goto r
	}
	be = base.F64_mul(base.F64_div(bd, base.F64_sub(float64(1), f)), float64(100))
r:
	if base.F64_le(f, float64(0)) != 0 {
		t = bc
		goto b
	}
	if base.F64_ne(ac, i) != 0 {
		goto s
	}
	c = base.F64_div(base.F64_sub(j, r), f)
	if base.F64_gt(c, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto d
	}
	by = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(6))
	t = base.F64_convert_i32_s(by)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	e = base.F64_div(t, float64(6))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = e
	if base.F64_gt(e, float64(0)) == 0 {
		goto f
	}
	if base.F64_le(e, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_eq(e, base.F64_trunc(e)) != 0 {
		Z = 0
		goto t
	}
f:
	Z = base.I64_reinterpret_f64(base.F64_mul(base.F64_copysign(base.F64_sub(e, base.F64_trunc(e)), e), float64(360)))
t:
	bz = 3
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[6]))))
	L = aw * 12
	E = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	if uint32(bA) <= uint32(E) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7]))) = E + ax
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	bC = 72
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(E)>>4)))) = uint8(bC)
	g = E
v:
	ay = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	F = bE + g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	N = k + g
	*(*int32)(unsafe.Add(a, uint32(N))) = 2
	if 18444492273895866367 < uint64(Z) {
		goto w
	}
	aa = Z
x:
	if aa == 0 {
		goto y
	}
	a6 = aa
z:
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = a6
	a7 = base.I64_reinterpret_f64(base.F64_mul(f, float64(100)))
	if 18444492273895866367 < uint64(a7) {
		goto A
	}
	ab = a7
B:
	if ab == 0 {
		goto C
	}
	a8 = ab
D:
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = be
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	cq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	Fn10112(m, g, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(g)
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bF == 0 {
		goto E
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	Fn10004(m, l0, b+16, b)
	a = m.M
F:
	m.G0 = b + 2768
	return
a:
	return
l:
	if aA == 1 {
		ad = b + 704
		goto G
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bL
	Fn9067(m, b+608, b+432)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ad = b + 608
G:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cy = *(*float64)(unsafe.Add(a, uint32(ad)))
	ba = base.F64_div(cy, float64(255))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ba
	i = ba
	goto m
n:
	if O == 1 {
		ae = b + 704
		goto H
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	Fn9067(m, b+608, b+352)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ae = b + 608
H:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cA = *(*float64)(unsafe.Add(a, uint32(ae)))
	bb = base.F64_div(cA, float64(255))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bb
	j = bb
	goto o
p:
	if P == 1 {
		af = b + 704
		goto I
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn9067(m, b+608, b+272)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	af = b + 608
I:
	cC = *(*float64)(unsafe.Add(a, uint32(af)))
	r = base.F64_div(cC, float64(255))
	goto q
s:
	if base.F64_ne(ac, j) != 0 {
		goto J
	}
	t = base.F64_add(base.F64_div(base.F64_sub(r, i), f), float64(2))
	goto b
d:
	H = float64(6)
	q = base.I64_reinterpret_f64(H)
	Q = q << 1
	if Q == 0 {
		goto g
	}
	if base.F64_ne(H, H) != 0 {
		goto g
	}
	h = base.I64_reinterpret_f64(c)
	ak = 2047
	z = base.I32_wrap_i64(int64(uint64(h)>>52)) & ak
	if z != ak {
		goto K
	}
g:
	bf = base.F64_mul(c, H)
	s = base.F64_div(bf, bf)
c:
	t = s
	goto b
K:
	aR = h << 1
	if uint64(Q) < uint64(aR) {
		goto L
	}
	if aR == Q {
		goto M
	}
	bg = c
N:
	s = bg
	goto c
L:
	I = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if z != 0 {
		goto O
	}
	al = 0
	aS = h << 12
	if aS < 0 {
		A = al
		goto P
	}
	aT = aS
	am = al
Q:
	an = am + -1
	aU = aT << 1
	if -1 < aU {
		aT = aU
		am = an
		goto Q
	}
	A = an
P:
	aV = h << (uint(base.I64_extend_i32_u(1-A)) % 64)
	if I != 0 {
		aX = aV
		ao = A
		goto h
	}
	aY = aV
	ap = A
R:
	aZ = q << 12
	if 0 <= aZ {
		goto S
	}
	J = 0
T:
	R = q << (uint(base.I64_extend_i32_u(1-J)) % 64)
	S = aY
	B = ap
	C = J
U:
	if B <= C {
		V = S
		K = B
		goto i
	}
	T = S
	as = B
V:
	U = T - R
	if U <= -1 {
		a2 = T
		goto j
	}
	if U != 0 {
		a2 = U
		goto j
	}
	s = base.F64_mul(c, float64(0))
	goto c
M:
	bg = base.F64_mul(c, float64(0))
	goto N
h:
	R = q&4503599627370495 | 4503599627370496
	S = aX
	B = ao
	C = I
	goto U
O:
	aW = h&4503599627370495 | 4503599627370496
	if I == 0 {
		aY = aW
		ap = z
		goto R
	}
	aX = aW
	ao = z
	goto h
S:
	a0 = aZ
	aq = 0
W:
	ar = aq + -1
	a1 = a0 << 1
	if -1 < a1 {
		a0 = a1
		aq = ar
		goto W
	}
	J = ar
	goto T
i:
	W = V - R
	if W <= -1 {
		G = V
		goto k
	}
	if W != 0 {
		G = W
		goto k
	}
	s = base.F64_mul(c, float64(0))
	goto c
X:
	V = a3
	K = C
	goto i
j:
	a3 = a2 << 1
	at = as + -1
	if C < at {
		T = a3
		as = at
		goto V
	}
	goto X
k:
	if 4503599627370495 < uint64(G) {
		Y = G
		D = K
		goto Y
	}
	X = G
	au = K
Z:
	av = au + -1
	a4 = X << 1
	if uint64(X) < 2251799813685248 {
		X = a4
		au = av
		goto Z
	}
	Y = a4
	D = av
Y:
	if D <= 0 {
		goto aa
	}
	a5 = Y + -4503599627370496 | base.I64_extend_i32_u(D)<<52
ab:
	s = base.F64_reinterpret_i64(a5 | h&int64(-9223372036854775807-1))
	goto c
aa:
	a5 = int64(uint64(Y) >> (uint(base.I64_extend_i32_u(1-D)) % 64))
	goto ab
J:
	bh = float64(4)
	t = base.F64_add(base.F64_add(base.F64_div(base.F64_sub(i, j), f), bh), bh)
	goto b
u:
	bD = Fn10019(m, ax, 72)
	a = m.M
	g = bD
	goto v
w:
	aa = 9221120237041090560
	goto x
y:
	a6 = -2243003720663040
	goto z
A:
	ab = 9221120237041090560
	goto B
C:
	a8 = -2243003720663040
	goto D
E:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	goto F
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var N, a, O, P, Q, R, d, S, T, U, V, W, X, Y, p, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var c, an, ao, ap, q, aq, ar, as, at, au, r, av, aw, s, ax, ay int64
	var az, aA, aB, t, aC, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM int64
	var u, aN, l, n, g, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, v, w, h, a2, a3, e, x, y, z, a4, a5, a6, a7 int64
	var A, a8, i, a9, ba, bb, bc, bd, be, bf, bg, bh, B, C, D, E int64
	var f, F, G, bi, bj, j, H, I, bk, bl, bm, bn int64
	var bo, bp, J, K, bq, br, o, L, bs, bt, bu float64
	N = m.G0
	a = N - 3216
	m.G0 = a
	if 33030144 <= uint32(a+1152) {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(O-(a+1152)) < 131073 {
		goto b
	}
	Fn8678(m, a+1152)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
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
	an = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ao
	Fn10157(m, a+3200, a+544, 368, 4394976)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	R = *(*int32)(unsafe.Add(b, _consts[1]))
	d = R + l1
	bp = *(*float64)(unsafe.Add(b, uint32(d)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = bo
	q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = q
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aq
	Fn10157(m, a+1104, a+528, 6328, 4395048)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = au
	Fn9878(m, a+912, a+512, a+496)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if 1 < uint64(r+-1) {
		goto g
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+912))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto c
	}
d:
	bu = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = bu
	A = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = A
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a8
	Fn10157(m, a+1056, a+192, 509464, 4395408)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bc
	Fn9870(m, a+1008, a+176, a+160, a+144)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if bd&4294967167 != 67 {
		goto h
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bf
e:
	B = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4692522388179386368
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = 4692522800496246784
	Fn10143(m, a+976, 3, a+640)
	b = m.M
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = E
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f
	F = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = f
	G = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	bi = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bj
	Fn9118(m, a+928, a+112, a+96, a+80, a+64)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = j
	H = 4683347238523502592
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = H
	I = 4692524587202641920
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	bk = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bl
	Fn9183(m, a+3200, a+48, a+32, a+16, -1468418294)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a))) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bn
	Fn10015(m, a)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	bq = *(*float64)(unsafe.Add(b, uint32(d)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = bq
	s = int64(*(*uint8)(unsafe.Add(b, uint32(d)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = s
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ax
	Fn10157(m, a+1056, a+464, 6328, 4395120)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aB
	Fn9878(m, a+1088, a+448, a+432)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if t == 0 {
		goto f
	}
	if t != 7 {
		goto i
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if base.I32_trunc_sat_f64_u(br) == 0 {
		goto f
	}
i:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aD
	Fn10157(m, a+1024, a+416, 392, 4395192)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aH
	Fn10157(m, a+1008, a+400, 312776, 4395264)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	k = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if k != 0 {
		goto j
	}
	p = base.I32_trunc_sat_f64_u(o)
	if p != 0 {
		goto k
	}
	L = float64(5)
l:
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = base.I64_extend_i32_u(base.B2i32(p == 0))
m:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aL
	Fn9072(m, a+896, a+384)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
n:
	bs = *(*float64)(unsafe.Add(b, uint32(a)+896))
	aM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	u = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	bt = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = u
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aN
	Fn10157(m, a+3200, a+368, 509464, 4395336)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = n
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = l
	aO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aP
	Fn9870(m, a+992, a+352, a+336, a+320)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if aQ&4294967167 != 67 {
		goto o
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aS
p:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if aX&4294967167 != 67 {
		goto q
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aZ
r:
	v = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = w
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = 4692521975862525952
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aM
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = 4692521563545665536
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 4692522250740432896
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e
	Fn10143(m, a+944, 7, a+768)
	b = m.M
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e
	y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e
	z = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a5
	Fn9118(m, a+752, a+272, a+256, a+240, a+224)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a7
	Fn10015(m, a+208)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if r == 0 {
		goto d
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aw
	U = Fn10003(m, a+480)
	b = m.M
	if U == 0 {
		goto d
	}
	goto c
f:
	Fn10017(m, 42, 96968)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = k
	if k&4294967167 != 67 {
		goto m
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aJ
	goto n
k:
	L = o
	goto l
o:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aU
	Fn9072(m, a+3200, a+304)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
q:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a1
	Fn9072(m, a+3200, a+288)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
h:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bh
	Fn9072(m, a+3200, a+128)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var J, a, K, L, N, O, P, d, e, Q, j, R, S, T, U, V int32
	var W, X, Y, Z, aa, g, k, h, ab, ac, l, i, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an int32
	var c, n, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, o, aA int64
	var p, aB, aC, aD, aE, aF, aG, aH, q, aI, aJ, aK, aL, aM, aN, r int64
	var aO, aP, aQ, aR, s, t, aS, aT, u, aU, aV, v, w, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, f, a4, a5, a6, x, y, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, z, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var A int64
	var bH, bI, bJ, bK, B, C, D, bL, bM, E, F, bN, G, H, I float64
	J = m.G0
	a = J - 2944
	m.G0 = a
	if 33030144 <= uint32(a+880) {
		goto f
	}
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(K-(a+880)) < 131073 {
		goto f
	}
	Fn8678(m, a+880)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	n = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if n == c {
		goto g
	}
	if n != 7 {
		goto k
	}
	bH = *(*float64)(unsafe.Add(b, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto g
	}
k:
	ao = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ap
	Fn10157(m, a+848, a+592, 677776, 5150976)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = at
	Fn10157(m, a+816, a+576, 677760, 5151048)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = az
	Fn971(m, a+800, a, a+560, a+544)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto l
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto b
	}
l:
	bJ = *(*float64)(unsafe.Add(b, uint32(l2)))
	aA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Fn9120(m, a+784, 2)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	bK = *(*float64)(unsafe.Add(b, uint32(a)+784))
	e = d + base.I32_trunc_sat_f64_u(bK)
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(aA)
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = bJ
	Q = 1
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(Q)
	j = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[10])))
	if j != 0 {
		goto m
	}
	R = Fn10115(m, 677824)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(R)
	p = 72
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	aB = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aD
	Fn9394(m, a+2928, a+528, 2434200, a+512)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
n:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aH
	Fn976(m, a+2928, a, a+496, a+480)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if 1 < uint64(q+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto h
	}
b:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	m.G0 = a + 2944
	return
a:
	return
d:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a))) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bG
	Fn8951(m, a+2928, a+16, a)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	Fn10017(m, 42, 97192)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96968)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(j)
	goto n
h:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aN
	Fn9879(m, a+768, a+448, a+432)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+768))
	r = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if r != 1 {
		goto p
	}
	if base.F64_eq(D, float64(-1)) != 0 {
		goto b
	}
p:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aP
	W = *(*int32)(unsafe.Add(b, uint32(a)+872))
	if W != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	bL = *(*float64)(unsafe.Add(b, uint32(a)+864))
	X = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(bL))))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(X)
	g = a + 752
j:
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 1
	bM = *(*float64)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_add(bM, float64(-1))
r:
	E = *(*float64)(unsafe.Add(b, uint32(a)+768))
	v = *(*int64)(unsafe.Add(b, uint32(a)+744))
	F = *(*float64)(unsafe.Add(b, uint32(a)+736))
	w = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if w != 1 {
		goto s
	}
	if v != 1 {
		goto c
	}
	if base.F64_ne(E, F) != 0 {
		goto c
	}
	goto b
o:
	if q == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aJ
	U = Fn10003(m, a+464)
	b = m.M
	if U == 0 {
		goto b
	}
	goto h
q:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aR
	Fn9872(m, a+752, a+416)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if base.I32_wrap_i64(s) != 4 {
		goto t
	}
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = t
	aS = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aT
	u = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = t
	Fn9070(m, a+736, 1, a+384, a+368)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto r
t:
	if s == 1 {
		g = a + 752
		goto j
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aV
	Fn9067(m, a+2928, a+400)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = a + 2928
	goto j
c:
	f = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = a4
	if f == 0 {
		goto i
	}
	if f != 7 {
		goto u
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto i
	}
u:
	l = 0
	i = Fn10106(m, l, 2)
	b = m.M
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a6
	Fn10109(m, i, l, a+288)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+i))) = 1
	if r != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_add(D, float64(1))
w:
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 72
	bb = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = be
	G = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = G
	Fn9877(m, a+624, a+240, a+224)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bi
	Fn9212(m, a+2928, a+208, a+192)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = G
	if base.I32_wrap_i64(f) != 11 {
		goto x
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bk
	Fn8778(m, a+608, a+112)
	b = m.M
	z = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if 1 < uint64(z+-1) {
		goto y
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+608))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto e
	}
	goto d
s:
	k = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto z
	}
	if k&-129 == 67 {
		goto A
	}
z:
	if h != k {
		goto c
	}
	if h != 4 {
		goto B
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aZ
	ab = Fn10146(m, a+352, a+336)
	b = m.M
	if ab != 0 {
		goto c
	}
	goto b
A:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a3
	ac = Fn10130(m, a+320, a+304)
	b = m.M
	if ac != 0 {
		goto b
	}
	goto c
B:
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(F) {
		goto c
	}
	goto b
v:
	x = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = y
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = y
	Fn9558(m, a+2928, a+272, a+256)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ba
	goto w
x:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bw
	Fn10157(m, a+704, a+176, 663496, 6279792)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bC
	Fn9870(m, a+2928, a+160, a+144, a+128)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bo
	Fn10157(m, a+720, a+80, 663496, 5151120)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bu
	Fn9870(m, a+2928, a+64, a+48, a+32)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
y:
	if z == 0 {
		goto d
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bm
	ag = Fn10003(m, a+96)
	b = m.M
	if ag == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var Q, a, R, S, T, U, V, W, X, Y, Z, j, e, d, k, l int32
	var aa, ab, n, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, f, g, o, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var c, aB, aC, aD, aE, p, aF, aG, aH, aI, aJ, q, aK, aL, aM, r int64
	var aN, aO, aP, s, t, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, u int64
	var a0, a1, a2, a3, a4, v, a5, a6, w, x, y, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, z, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, i, bE, bF int64
	var bG, A, B, C, D, E, F, G, H, bH, bI, I, J, bJ, bK, bL int64
	var bM, K int64
	var bN, bO, h, bP, L, bQ, N, O, P, bR float64
	Q = m.G0
	a = Q - 2928
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto c
	}
	R = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(R-(a+864)) < 131073 {
		goto c
	}
	Fn8678(m, a+864)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aC
	Fn10157(m, a+848, a+608, 280936, 5103168)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(a)+856))
	if U != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	V = *(*int32)(unsafe.Add(b, _consts[1]))
	bN = *(*float64)(unsafe.Add(b, uint32(a)+848))
	W = *(*int32)(unsafe.Add(b, uint32(V+base.I32_trunc_sat_f64_u(bN))))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(W)
h:
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = 4607182418800017408
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = p
	aF = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if aF != p {
		goto i
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if base.F64_le(bO, float64(1)) == 0 {
		goto d
	}
b:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(b, uint32(l0))) = K
	m.G0 = a + 2928
	return
a:
	return
g:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aE
	Fn9872(m, a+832, a+592)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = 37
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = q
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = h
	j = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	aK = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aK
	bP = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = bP
	k = Fn10106(m, j, 2)
	b = m.M
	l = e + k
	*(*int32)(unsafe.Add(b, uint32(l))) = j
	aL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aM
	Fn10157(m, a+784, a+544, 280936, 5110944)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = L
	r = 72
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = r
	aN = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aP
	Fn9212(m, a+2912, a+528, a+512)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = L
	n = 0
	ac = *(*int32)(unsafe.Add(b, _consts[11]))
	ad = Fn10113(m, ac+8432, n)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if ae == n {
		goto j
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	Fn10157(m, a+704, a+496, 435952, 5111160)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aV
	Fn9870(m, a+736, a+480, a+464, a+448)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = h
	u = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	bQ = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = u
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = u
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a4
	Fn1174(m, a+816, ai, a+400, a+384, a+368)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(v+-1) {
		goto l
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+816))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto f
	}
	goto b
i:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aJ
	Y = Fn10149(m, a+576, a+560)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 1 {
		goto b
	}
	goto d
j:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aZ
	Fn8739(m, a+736, a+432, a+416)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto k
f:
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = h
	w = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = w
	P = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = P
	if w != 72 {
		goto m
	}
	al = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(P))+12))
	if al == 0 {
		goto n
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	Fn10157(m, a+752, a+256, 111680, 5111232)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ba
	Fn10157(m, a+720, a+240, 667232, 5111304)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bg
	Fn9870(m, a+2912, a+224, a+208, a+192)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bi
o:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bt
p:
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = i
	bE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bE
	if i == 0 {
		goto e
	}
	if i != 7 {
		goto q
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+848))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto e
	}
q:
	bF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bG
	Fn10157(m, a+2912, a+112, 280936, 5111448)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = B
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = C
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	Fn9940(m, a+2912, a+96, a+80)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	Fn10157(m, a+2912, a+64, 111736, 5111520)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = G
	bH = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bI
	Fn10157(m, a+2912, a+48, 675648, 5111592)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = J
	bJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	Fn9901(m, a+2912, a+32, a+16, a)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
l:
	if v == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a6
	ak = Fn10003(m, a+352)
	b = m.M
	if ak == 0 {
		goto b
	}
	goto f
m:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bv
	Fn10157(m, a+688, a+336, 111680, 6278496)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bx
	Fn10157(m, a+672, a+320, 667232, 6278568)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bD
	Fn9870(m, a+800, a+304, a+288, a+272)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
n:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bk
	Fn10157(m, a+768, a+176, 667232, 5111376)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	f = Fn10049(m, aq, 72)
	b = m.M
	g = e + f
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = f + 16
	o = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = o
	bl = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bm
	Fn10109(m, f, o, a+160)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(f)
	z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = z
	bn = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bp
	Fn9301(m, a+2912, a+144, a+128)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = br
	goto o
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, b, aC, aD, aE, aF, z, f, g, aG, h, r, aH, A, B, C int32
	var aI, aJ, aK, D, aL, aM, E, aN, c, F, i, aO, j, s, aP, G int32
	var H, I, aQ, J, k, aR, l, t, aS, K, L, N, aT, aU, aV, O int32
	var aW, aX, aY, P, n, aZ, o, u, a0, Q, R, S, a1, a2, T, p int32
	var a3, q, v, a4, U, V, W, a5, a6, e, X, a7, a8, a9, ba int32
	var d, Y, Z, bb, bc, aa, bd, be, bf, bg, bh, bi, ab, ac, bj, bk int64
	var ad, ae, bl, bm, af, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, ag, ah, bz, bA, bB, bC, bD, ai, bE, bF, bG, bH, bI, bJ, w int64
	var x, aj, ak, bK, bL, bM, bN, bO, bP, al, am, bQ, bR, an, bS, ao int64
	var ap, aq, ar, bT, bU, bV, bW, as, at, bX, bY, bZ, b0 int64
	var au, av, b1, b2, aw, ax, b3, b4, b5, b6, y, b7, ay, az, aA, b8 float64
	var b9, ca, cb, cc float64
	aB = m.G0
	b = aB - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+656)) < 131073 {
		goto d
	}
	Fn8678(m, b+656)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	Y = 4639270566145032192
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Fn9906(m, b+576, b+448, b+432)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aa+-1) {
		goto o
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+576))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto e
	}
f:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	ae = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ae
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	Fn9906(m, b+528, b+352, b+336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(af+-1) {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		e = D
		goto b
	}
	c = D
q:
	F = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto r
	}
	i = F
s:
	if i == 0 {
		j = F
		goto t
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aO
t:
	if j == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[12])))
	if int32(uint32(s)>>16) != j {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + aP
	H = s & 65535
	I = H << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	b4 = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b4
u:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	J = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto v
	}
	k = J
w:
	if k == 0 {
		l = J
		goto x
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aR
x:
	if l == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[13])))
	if int32(uint32(t)>>16) != l {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + aS
	L = t & 65535
	N = L << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	b6 = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b6
y:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn10157(m, b+608, b+272, 125312, 3270408)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aV != 195 {
		goto c
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bz != 1 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_ge(y, float64(0)) == 0 {
		goto c
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	O = c + base.I32_trunc_sat_f64_u(b7)
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(y, base.F64_convert_i32_s(aW)) == 0 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(y))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	ay = base.F64_convert_i32_u(aX)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ay
	aA = ay
z:
	if base.F64_eq(aA, float64(33)) != 0 {
		e = c
		goto b
	}
i:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	P = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto A
	}
	n = P
B:
	if n == 0 {
		o = P
		goto C
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aZ
C:
	if o == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[14])))
	if int32(uint32(u)>>16) != o {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + a0
	R = u & 65535
	S = R << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bH
	b9 = *(*float64)(unsafe.Add(a, uint32(Q+S+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b9
D:
	w = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	aj = 4639270566145032192
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	Fn9870(m, b+544, b+208, b+192, b+176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	T = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto E
	}
	p = T
F:
	if p == 0 {
		q = T
		goto G
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a3
G:
	if q == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[15])))
	if int32(uint32(v)>>16) != q {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	U = c + a4
	V = v & 65535
	W = V << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	cb = *(*float64)(unsafe.Add(a, uint32(U+W+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cb
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bR
	Fn9881(m, l0, b+144, b+128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
m:
	m.G0 = b + 2704
	return
a:
	return
e:
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf == 7 {
		goto H
	}
	g = z
I:
	if g == 0 {
		h = z
		goto J
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = aG
J:
	if h == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[16])))
	if int32(uint32(r)>>16) != h {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	A = f + aH
	B = r & 65535
	C = B << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bg
	b2 = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b2
K:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bk
	Fn9881(m, l0, b+384, b+368)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto m
o:
	if aa == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	aF = Fn10003(m, b+416)
	a = m.M
	if aF == 0 {
		goto f
	}
	goto e
H:
	g = base.I32_trunc_sat_f64_u(b1)
	goto I
n:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	Fn9162(m, b+544, b+400, 289440, 3270192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto K
b:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	X = e + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	cc = *(*float64)(unsafe.Add(a, uint32(X)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	bS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	Fn10157(m, b+544, b+112, 376, 3270624)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn8763(m, b+480, b+96)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	ar = 4688513293906608128
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	bT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	Fn9218(m, b+544, b+80, b+64, b+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto m
p:
	if af == 0 {
		aL = *(*int32)(unsafe.Add(a, _consts[1]))
		e = aL
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	aM = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = Fn10003(m, b+320)
	a = m.M
	if aN == aM {
		e = E
		goto b
	}
	c = E
	goto q
r:
	i = base.I32_trunc_sat_f64_u(b3)
	goto s
g:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	Fn9162(m, b+544, b+304, 45304, 3270264)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto u
v:
	k = base.I32_trunc_sat_f64_u(b5)
	goto w
h:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	Fn9162(m, b+544, b+288, 245536, 3270336)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto y
L:
	if base.I32_wrap_i64(ai) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(az) == 33 {
		e = c
		goto b
	}
	goto i
c:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	Fn9869(m, b+592, b+256, b+240)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if ai != 1 {
		goto L
	}
	aA = az
	goto z
A:
	n = base.I32_trunc_sat_f64_u(b8)
	goto B
j:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	Fn9162(m, b+544, b+224, 265264, 3270480)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto D
E:
	p = base.I32_trunc_sat_f64_u(ca)
	goto F
k:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	Fn9162(m, b+544, b+160, 289440, 3270552)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, g, Q, R, S, T, l int32
	var d, U, n, V, W, X, Y, Z, o, e, aa, p, ab, ac, ad, h int32
	var i, q, ae, af, ag, ah, r, s, f, ai, t, aj, ak, al, am, an int32
	var ao, ap int32
	var c, aq, ar, as, at, j, au, av, u, v, w, x, aw, ax, y, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, z, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, A, a1, a2 int64
	var a3, a4, a5, B, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, C, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, D, E, bC, bD, bE, bF, bG, bH, F int64
	var k, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW float64
	G = m.G0
	b = G - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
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
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	Fn10157(m, b+752, b+512, 316048, 5156664)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	Fn10157(m, b+736, b+496, 633880, 5156736)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+744))
	k = *(*float64)(unsafe.Add(a, uint32(b)+736))
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	Fn10157(m, b+720, b+480, 316048, 5156808)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	Fn10157(m, b+592, b+464, 633880, 5156880)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	Fn10157(m, b+592, b+448, 678264, 5156952)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ay
	if base.I32_wrap_i64(y) != 72 {
		goto c
	}
	P = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Q = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(bI))+12))
	if Q == P {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	Fn10157(m, b+592, b+304, 111680, 5157024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aB
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bJ
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	bK = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	Fn10157(m, b+672, b+288, 244576, 5157096)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	Fn10157(m, b+656, b+272, 128016, 5157168)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(l3)))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	l = 5
	Fn9120(m, b+640, l)
	a = m.M
	bN = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d = g + base.I32_trunc_sat_f64_u(bN)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aI)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694073936525131776
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bK
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bM
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bL
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if n != 0 {
		goto e
	}
	V = Fn10115(m, 678392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(V)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	Fn9394(m, b+592, b+256, 2434848, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	Fn9870(m, b+704, b+224, b+208, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ba
h:
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	Fn10157(m, b+592, b+64, 678248, 5157456)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	Fn10157(m, b+592, b+48, 111736, 5157528)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	Fn9901(m, b+592, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
j:
	m.G0 = b + 2816
	return
a:
	return
c:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	Fn10157(m, b+592, b+432, 111680, 6280512)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	bS = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bS
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	bT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	Fn10157(m, b+624, b+416, 244576, 6280584)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	Fn10157(m, b+592, b+400, 128016, 6280656)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+592))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = 5
	Fn9120(m, b+608, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+608))
	f = s + base.I32_trunc_sat_f64_u(bW)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bj)
	ai = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694073936525131776
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bT
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bU
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = bV
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if t != 0 {
		goto k
	}
	aj = Fn10115(m, 906000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aj)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	Fn9394(m, b+592, b+384, 5157384, b+368)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	Fn9870(m, b+592, b+352, b+336, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	goto h
d:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+720))
	Fn10157(m, b+688, b+176, 244576, 5157240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn10157(m, b+592, b+160, 128016, 5157312)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	o = 5
	Fn9120(m, b+656, o)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	e = g + base.I32_trunc_sat_f64_u(bQ)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = k
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694073936525131776
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bO
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bP
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aX)
	bR = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bR
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a0)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if p != 0 {
		goto m
	}
	ab = Fn10115(m, 678448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ab)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn9394(m, b+592, b+144, 2434920, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	h = Fn10049(m, ad, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn10109(m, h, q, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(h)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	Fn9301(m, b+704, b+96, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto f
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto n
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto l
i:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto j
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, e, k, d, f, K, l, L, N, O, P, Q, R int32
	var S, T, c, n, o, U, p, q, V, r, s, W, t, u, X, Y int32
	var Z, aa, v, ab, ac, ad, w, x, ae, af, ag, ah, ai, aj, ak, al int64
	var y, g, am, z, A, h, an, B, C, i, ao, D, E, j, ap, F int64
	var G int64
	var aq, ar, as, at, au, av, aw, ax, ay float64
	H = m.G0
	b = H - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	e = Fn10114(m, l1, 4)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	k = 2
	Fn9120(m, b+368, k)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = d + base.I32_trunc_sat_f64_u(aq)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(K)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if l != 0 {
		goto c
	}
	L = Fn10115(m, 112528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(L)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn9394(m, b+352, b+224, 2100840, b+208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn9304(m, b+352, b+192, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = Fn10113(m, Q+339, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(R)
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S == P {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	Fn9166(m, b+384, b+144, 6328, b+128, 2693184, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	c = d + e
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(n)
	o = d + n
	y = int64(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	ar = *(*float64)(unsafe.Add(a, uint32(o)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn9881(m, b+304, b+112, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+304))
	z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = as
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(p)
	q = d + p
	A = int64(*(*uint8)(unsafe.Add(a, uint32(q)+224)))
	at = *(*float64)(unsafe.Add(a, uint32(q)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9881(m, b+304, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+304))
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = au
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(r)
	s = d + r
	C = int64(*(*uint8)(unsafe.Add(a, uint32(s)+240)))
	av = *(*float64)(unsafe.Add(a, uint32(s)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn9881(m, b+304, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+304))
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aw
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(t)
	u = d + t
	E = int64(*(*uint8)(unsafe.Add(a, uint32(u)+208)))
	ax = *(*float64)(unsafe.Add(a, uint32(u)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn9881(m, b+304, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+304))
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ay
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2448
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var at, b, au, av, B, c, l, aw, n, r, ax, C, D, E, ay, az int32
	var aA, aB, F, o, aC, p, s, aD, G, H, I, aE, aF, aG, J, K int32
	var aH, h, q, aI, e, L, aJ, aK, aL, aM, aN, aO, aP, aQ, N, t int32
	var aR, aS, aT, O, aU, aV, aW int32
	var d, aX, aY, aZ, a0, u, v, a1, a2, a3, a4, i, a5, a6, P, a7 int64
	var a8, a9, ba, bb, bc, bd, be, w, x, bf, bg, bh, bi, bj, bk, bl int64
	var bm, Q, bn, R, S, bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, U, V, W, bC, y, X, Y, Z, aa, bD, z, ab int64
	var ac, ad, ae, bE, A, af, ag, bF, bG, bH, bI, ah, g, ai, aj, bJ int64
	var ak, bK, bL, bM, al, am, bN, bO, bP, bQ, an int64
	var bR, bS, f, ao, ap, aq, bT, bU, bV, bW, ar, as, j, k, bX float64
	at = m.G0
	b = at - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+576)) < 131073 {
		goto i
	}
	Fn8678(m, b+576)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto s
	}
	l = B
t:
	if l == 0 {
		n = B
		goto u
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aw
u:
	if n == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[21])))
	if int32(uint32(r)>>16) != n {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	C = c + ax
	D = r & 65535
	E = D << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aY
	bS = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bS
v:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	Fn9870(m, b+2624, b+376, b+360, b+344)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = f
	if 1 < uint64(i+-1) {
		goto w
	}
	ao = float64(0)
	if base.F64_gt(f, ao)|base.F64_lt(f, ao) == 1 {
		goto k
	}
c:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 2640
	return
a:
	return
s:
	l = base.I32_trunc_sat_f64_u(bR)
	goto t
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	Fn9162(m, b+2624, b+392, 433120, 3718320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto v
d:
	Fn10017(m, 42, 243456)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(P+-1) {
		goto x
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto e
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	K = c + J
	bV = *(*float64)(unsafe.Add(a, uint32(K)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bV
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(K)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	bn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn10157(m, b+528, b+216, 6328, 3718536)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	h = b + 448
	q = b + 200
	aI = m.G0
	e = aI - 48
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L == 6 {
		goto y
	}
	if L != 33 {
		goto z
	}
	bo = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bp
	Fn8721(m, e+32, e+16)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = br
	Fn8779(m, h, e)
	a = m.M
m:
	m.G0 = e + 48
	T = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(T+-1) {
		goto A
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+448))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto n
	}
	goto d
w:
	if i == 0 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	aA = Fn10003(m, b+328)
	a = m.M
	if aA == 0 {
		goto c
	}
	goto k
e:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	F = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto B
	}
	o = F
C:
	if o == 0 {
		p = F
		goto D
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aC
D:
	if p == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[22])))
	if int32(uint32(s)>>16) != p {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	G = c + aD
	H = s & 65535
	I = H << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bc
	bU = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bU
E:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	Fn9870(m, b+512, b+280, b+264, b+248)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn10157(m, b+496, b+232, 368, 3718464)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bm
	goto l
x:
	if P == 0 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	aB = Fn10003(m, b+312)
	a = m.M
	if aB != 0 {
		goto l
	}
	goto e
B:
	o = base.I32_trunc_sat_f64_u(bT)
	goto C
o:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	Fn9162(m, b+2624, b+296, 433736, 3718392)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto E
y:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*float64)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+base.I32_trunc_sat_f64_u(bW))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aL)>>4) & 1)
	goto m
z:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto m
n:
	Fn9120(m, b+2624, 4)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	Fn10157(m, b+464, b+168, 376, 3718608)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	Fn9306(m, b+2624, b+152, b+136)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = i + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	y = W
p:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto g
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto I
	}
	Z = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Z) {
		goto J
	}
	aa = Z
K:
	z = aa
q:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto h
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto L
	}
	ad = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ad) {
		goto M
	}
	ae = ad
N:
	A = ae
r:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn9895(m, b+480, b+120, b+104, b+88, 3, b+424)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	Fn10157(m, b+560, b+72, 430568, 3718680)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = base.I32_trunc_sat_f64_u(bX)
	t = c + N
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aR) < 3 {
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 2 < uint32(aS) {
		goto P
	}
O:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ah
b:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	if base.I32_wrap_i64(aj) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = base.F64_convert_i32_u(N)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	bK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	Fn9424(m, b+2624, b+56, 2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
Q:
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn9870(m, b+2624, b+40, b+24, b+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
A:
	if T == 0 {
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	aM = Fn10003(m, b+184)
	a = m.M
	if aM == 0 {
		goto d
	}
	goto n
f:
	y = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto p
F:
	if base.F64_ge(f, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
R:
	bC = Fn9997(m, f)
	a = m.M
	y = bC
	goto p
G:
	W = 9221120237041090560
	goto H
g:
	z = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
S:
	bD = Fn9997(m, j)
	a = m.M
	z = bD
	goto q
J:
	aa = 9221120237041090560
	goto K
h:
	A = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto h
	}
T:
	bE = Fn9997(m, k)
	a = m.M
	A = bE
	goto r
M:
	ae = 9221120237041090560
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aT)+16))
	if g == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ai
		*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ai
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2624)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		O = b + 2624
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
}
func Fn3629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, ax, b, E, e, i, u, F, ay, az, v, c, n, aA, o, w int32
	var aB, G, H, I, aC, aD, J, p, aE, q, x, aF, K, L, N, aG int32
	var aH, O, j, y, r, aI, aJ, aK, aL, P, Q, aM, aN, R, z, A int32
	var k, S, aO, aP, T, aQ, U, aR, V, W, h, f, d, X, Y, aS int32
	var aT, aU, aV, aW, aX, aY, Z, aa, s, aZ, t, B, a0, ab, ac, ad int32
	var a1, a2, a3, a4, a5, a6, ae, af, C, ag, ah, a7, D, a8, a9, ba int32
	var bb, bc int32
	var g, bd, be, bf, bg, ai, aj, bh, bi, bj, bk, bl, bm, ak, al, bn int64
	var bo, am, bp, bq, br, bs, bt, bu, bv, bw, bx, an, ao, ap, aq, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ar int64
	var as, bO, bP, bQ, bR, at, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, au int64
	var b4, b5, b6, b7, av, aw, b8, b9, ca float64
	_, _, _ = aN, aO, aX
	l = 0
	ax = m.G0
	b = ax - 2672
	m.G0 = b
	E = -1
	e = l
	i = l
	u = l
	F = l
k:
	if E == 1 {
		h = e
		f = i
		d = u
		X = F
		goto b
	}
	if 33030144 <= uint32(b+608) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+608)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = u
	Fn8678(m, b+608)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto l
	}
	n = v
m:
	if n == 0 {
		o = v
		goto n
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
n:
	if o == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[24])))
	if int32(uint32(w)>>16) != o {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	G = c + aB
	H = w & 65535
	I = H << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = be
	b5 = *(*float64)(unsafe.Add(a, uint32(G+I+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = b5
o:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	Fn10157(m, b+560, b+304, 263488, 3619896)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
	J = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto p
	}
	p = J
q:
	if p == 0 {
		q = J
		goto r
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aE
r:
	if q == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[25])))
	if int32(uint32(x)>>16) != q {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	K = c + aF
	L = x & 65535
	N = L << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	b7 = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = b7
s:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	Fn10157(m, b+544, b+272, 146256, 3620040)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(am+-1) {
		goto t
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aw = float64(0)
	j = e
	y = base.F64_gt(av, aw) | base.F64_lt(av, aw)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_s(y)
	r = b + 568
	aI = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if aI != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if bc != 2 {
		goto w
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
x:
	m.G0 = b + 2672
	return
a:
	a6 = int32(m.ExcTag)
	b1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a6 == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
b:
	if X != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	Y = d + l1
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bv
	b8 = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	bw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	Fn10157(m, b+440, b+208, 376, 3620184)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn8763(m, b+424, b+192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	aq = 4688745290860068864
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	by = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	Fn9218(m, b+528, b+176, b+160, b+144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	bC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	Fn9933(m, b+392, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 2
	aW = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = aW
B:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = Z + -1
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto C
	}
	s = aa
D:
	if s == 0 {
		t = aa
		goto E
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = aZ
E:
	if t == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[27])))
	if int32(uint32(B)>>16) != t {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	ab = d + a0
	ac = B & 65535
	ad = ac << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	ca = *(*float64)(unsafe.Add(a, uint32(ab+ad+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = ca
F:
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	bS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	if base.I32_wrap_i64(at) != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto g
l:
	n = base.I32_trunc_sat_f64_u(b4)
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	Fn9162(m, b+488, b+320, 245536, 3619824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto o
p:
	p = base.I32_trunc_sat_f64_u(b6)
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	Fn9162(m, b+472, b+288, 245536, 3619968)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto s
t:
	if base.B2i32(am == 0) != 0 {
		j = e
		y = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	O = Fn10003(m, b+256)
	a = m.M
	j = O
	y = O
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn9166(m, b+456, b+240, 263488, b+224, 3620112, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	Q = P + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = aL
	aM = *(*int32)(unsafe.Add(a, _consts[28]))
	if P < aM {
		U = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	aN = 0
	R = *(*int32)(unsafe.Add(a, _consts[26]))
	z = *(*int32)(unsafe.Add(a, _consts[28]))
	if R <= z {
		S = z
		goto H
	}
	A = z
I:
	if A != 0 {
		goto J
	}
	k = 8
K:
	if k < R {
		A = k
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = k
	S = k
H:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[29]))
	T = Fn8674(m, aP, S*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = T
	if T != 0 {
		goto L
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	V = aR + U*164 + -164
	W = b + 340
	if W == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	h = j
	f = r
	d = c
	X = 0
	goto b
L:
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	U = aQ
	goto i
J:
	k = A << 1
	goto K
M:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[26]))
	ar = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 1
	Z = aY
	goto B
C:
	s = base.I32_trunc_sat_f64_u(b9)
	goto D
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	Fn9162(m, b+360, b+48, 245536, 3620256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	bT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	Fn9166(m, b+344, b+32, 263488, b+16, 3620328, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bY
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if a4 != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	Fn10015(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto g
y:
	ae = int32(b1)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 340
	ah = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ah == 0 {
		goto j
	}
	if ag == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 == ag {
		goto N
	}
	D = 0
O:
	if D != 0 {
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+2668))
		a9 = *(*int32)(unsafe.Add(a, uint32(b)+2664))
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2660))
		E = D
		e = a9
		i = ba
		u = a8
		F = af
		goto k
	}
	Fn66(m, C, af)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	D = ah
	goto O
w:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto x
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, p, c, h, ab, q, ac, ad, r, i, ae, j, l int32
	var af, s, t, u, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, v, e, az, w, aA, aB, x, f, aC int32
	var y, aD, aE, k, aF, aG, z, aH, aI, g int32
	var d, A, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, n, o, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, B, a2, a3, a4, a5, C, D, a6, a7 int64
	var a8, a9, ba, bb, E, bc, bd, F, G, H, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, I, br, bs, J, bt, bu, bv, bw, K int64
	var L, bx, by, N, bz, bA, O, bB, bC, bD, bE, P, bF, bG, bH, bI int64
	var bJ, Q, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, R, S, T, U, V, W, bS, X, bT, bU, bV float64
	Y = m.G0
	b = Y - 2704
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+640)) < 131073 {
		goto g
	}
	Fn8678(m, b+640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	p = 2
	Fn9120(m, b+608, p)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	h = c + base.I32_trunc_sat_f64_u(bP)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ab)
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if q != 0 {
		goto k
	}
	ac = Fn10115(m, 893560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ac)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	Fn9394(m, b+2688, b+448, 2611320, b+432)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aP
	r = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto m
	}
	i = r
n:
	if i == 0 {
		j = r
		goto o
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ae
o:
	if j == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[33])))
	if int32(uint32(l)>>16) != j {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	s = c + af
	t = l & 65535
	u = t << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aR
	bR = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = bR
p:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn9876(m, b+2688, b+400, b+384, b+368, b+352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	Fn10157(m, b+512, b+336, 693296, 2611392)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(B+-1) {
		goto q
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+512))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto d
	}
b:
	Fn9120(m, b+2688, 2)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	bV = *(*float64)(unsafe.Add(a, uint32(b)+608))
	k = c + base.I32_trunc_sat_f64_u(bV)
	aF = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695741345908654080
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aG)
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if z != 0 {
		goto r
	}
	aH = Fn10115(m, 893656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aH)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	Fn9394(m, b+2688, b+112, 2611608, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	g = b + 608
e:
	bN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	m.G0 = b + 2704
	return
a:
	return
k:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto l
m:
	i = base.I32_trunc_sat_f64_u(bQ)
	goto n
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	Fn9162(m, b+2688, b+416, 872160, 6098568)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto p
d:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	Fn10157(m, b+2688, b+304, 268120, 6098640)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	Fn10157(m, b+592, b+288, 625464, 6098712)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+600))
	switch am + -11 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	Fn10157(m, b+576, b+240, 293344, 6098784)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
i:
	T = *(*float64)(unsafe.Add(a, uint32(b)+576))
	E = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if E != 1 {
		goto u
	}
	if base.F64_ne(T, float64(0)) != 0 {
		goto b
	}
v:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	Fn10157(m, b+2688, b+224, 268120, 6098856)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	Fn10157(m, b+2688, b+208, 143416, 6098928)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	be = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	switch base.I32_wrap_i64(H) + -11 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	Fn10157(m, b+2688, b+160, 293344, 6099000)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bq
j:
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	I = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if I != 1 {
		goto y
	}
	if base.F64_ne(U, float64(0)) != 0 {
		goto f
	}
c:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn10157(m, b+2688, b+80, 268120, 6099504)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	Fn10157(m, b+2688, b+64, 622176, 6099576)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	bS = *(*float64)(unsafe.Add(a, uint32(b)+576))
	v = 3
	Fn9120(m, b+560, v)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(b)+560))
	e = c + base.I32_trunc_sat_f64_u(X)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693593930980130816
	bT = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bT
	bA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bS
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if w != 0 {
		goto z
	}
	aA = Fn10115(m, 893584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(aA)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	Fn9394(m, b+2688, b+48, 2611464, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
A:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	x = 2
	Fn9120(m, b+544, x)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = c + base.I32_trunc_sat_f64_u(bU)
	aC = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695741414628130816
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if y != 0 {
		goto B
	}
	aD = Fn10115(m, 893624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aD)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	bF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	Fn9394(m, b+2688, b+16, 2611536, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = b + 544
	goto e
q:
	if B == 0 {
		goto d
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	aj = Fn10003(m, b+320)
	a = m.M
	if aj != 0 {
		goto b
	}
	goto d
s:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	Fn8796(m, b+576, b+272)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto i
t:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	Fn8760(m, b+576, b+256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto i
u:
	if base.I32_wrap_i64(E) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto b
	}
	goto v
w:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	Fn8796(m, b+2688, b+192)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bm
	goto j
x:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	Fn8760(m, b+2688, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bi
	goto j
f:
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	Fn4504(m, b+2688, b+144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(J+-1) {
		goto C
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto b
	}
	goto c
y:
	if base.I32_wrap_i64(I) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto c
	}
	goto f
C:
	if J == 0 {
		goto c
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	aw = Fn10003(m, b+128)
	a = m.M
	if aw != 0 {
		goto b
	}
	goto c
z:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	g = b + 544
	goto e
r:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(z)
	g = b + 608
	goto e
}
func Fn5087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, T, k, U, V, c, e, g, W, h, l, X, o, p int32
	var q, Y, r, s, Z, aa, t, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, u, i, ao, j, v, n, ap, w, x, y, aq, ar int32
	var as, at, z, au, A, av, B, aw, C, ax int32
	var d, D, ay, az, E, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var F, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, G, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, H, I, bF, bG, bH int64
	var bI, J, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, K, bS, bT, bU, bV int64
	var bW, bX int64
	var bY, bZ, b0, L, b1, N, O, b2, P, Q, b3, b4, b5, b6, b7 float64
	R = m.G0
	b = R - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+720)) < 131073 {
		goto d
	}
	Fn8678(m, b+720)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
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
	k = Fn10114(m, l1, 1)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if D == d {
		goto e
	}
	if D != 7 {
		goto n
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto e
	}
n:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	Fn10157(m, b+608, b+576, 368, 3917112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + k
	E = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bZ
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto o
	}
	Fn10056(m, k)
	a = m.M
o:
	b0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aA == 7 {
		goto p
	}
	g = 0
q:
	if g == 0 {
		h = V
		goto r
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = W
r:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	o = c + X
	p = l & 65535
	q = p << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	f = aB
	r = o + q + l&65528 + 8
s:
	L = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	if f == 0 {
		goto g
	}
	s = base.I32_trunc_sat_f64_u(L)
	if f != 7 {
		goto t
	}
	if s == 0 {
		goto g
	}
t:
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aG
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = Fn10113(m, Z+3177, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aa)
	t = base.I32_wrap_i64(f)
	if t == 81 {
		goto u
	}
	if t != 72 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	if ab == 0 {
		goto w
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	Fn10157(m, b+640, b+384, 296120, 3917328)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	Fn9876(m, b+608, b+368, b+352, b+336, b+320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
x:
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b1
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(G+-1) {
		goto y
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn10157(m, b+704, b+32, 368, 3917688)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	C = c + B
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = b7
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto z
	}
	Fn10056(m, B)
	a = m.M
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto A
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2768
	return
a:
	return
k:
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b2
	goto h
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bo
	Fn9626(m, b+608, b+432, b+416, b+400)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto k
g:
	Fn10017(m, 42, 97192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g = base.I32_trunc_sat_f64_u(b0)
	goto q
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	Fn9162(m, b+608, b+560, 443848, 3917184)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	f = aE
	r = b + 608
	goto s
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	Fn10157(m, b+624, b+256, 296120, 6223704)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn9876(m, b+656, b+240, b+224, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
u:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aZ
	Fn8778(m, b+592, b+544)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(F+-1) {
		goto B
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+592))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto l
	}
	goto c
w:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	Fn8725(m, b+608, b+304, b+288, b+272)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto x
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	Fn10157(m, b+640, b+512, 296120, 3917400)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	Fn9876(m, b+608, b+496, b+480, b+464, b+448)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto k
B:
	if F == 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	af = Fn10003(m, b+528)
	a = m.M
	if af == 0 {
		goto c
	}
	goto l
i:
	u = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bv == 7 {
		goto C
	}
	i = u
D:
	if i == 0 {
		j = u
		goto E
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
E:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[38])))
	if int32(uint32(n)>>16) != j {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	w = c + ap
	x = n & 65535
	y = x << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bw
	b4 = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = b4
F:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	Fn10157(m, b+688, b+144, 128016, 3917544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	Fn10157(m, b+608, b+128, 128040, 3917616)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn9874(m, b+608, b+112, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	z = c + v
	J = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = b5
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto G
	}
	Fn10056(m, v)
	a = m.M
G:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	A = c + au
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bJ
	b6 = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b6
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto H
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	Fn10004(m, l0, b+64, b+48)
	a = m.M
	goto b
y:
	if G == 0 {
		goto j
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	an = Fn10003(m, b+176)
	a = m.M
	if an == 0 {
		goto j
	}
	goto i
C:
	i = base.I32_trunc_sat_f64_u(b3)
	goto D
m:
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	Fn9162(m, b+608, b+160, 447872, 3917472)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto F
H:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto b
A:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto b
}
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, f, g, d, q, r, h, R, i, o, S, s, t int32
	var u, T, v, U, V, w, W, X, x, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, y, ai, z, e, A, aj, ak, al, am, an, ao, ap, aq int32
	var ar int32
	var c, B, C, D, as, at, au, av, j, aw, ax, ay, az, aA, E, aB int64
	var aC, k, aD, aE, aF, F, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO int64
	var aP, aQ, aR, G, aS, aT, aU, aV, H, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, I, a9, ba, bb, bc, J, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, n, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var K, bJ, bK, bL, bM, p, bN, bO, bP, bQ, bR, L, N, bS, bT, bU float64
	var bV, bW float64
	O = m.G0
	b = O - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+816)) < 131073 {
		goto d
	}
	Fn8678(m, b+816)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 5)
	a = m.M
	d = f + g
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = K
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(B)
	q = base.I32_wrap_i64(B)
	if uint32(q) < 3 {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	bJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bJ
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto k
	}
	Fn10056(m, g)
	a = m.M
k:
	bK = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bK
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	r = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l3)))
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if as == 7 {
		goto m
	}
	h = r
n:
	if h == 0 {
		i = r
		goto o
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	i = R
o:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+i<<2&28)+uint32(_consts[39])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	s = f + S
	t = o & 65535
	u = t << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	bM = *(*float64)(unsafe.Add(a, uint32(s+u+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bM
p:
	j = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aw
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	p = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = p
	v = base.I32_wrap_i64(j)
	if uint32(v) < 3 {
		goto q
	}
	Fn10056(m, g)
	a = m.M
q:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	Fn9878(m, b+784, b+560, b+544)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bN
	E = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto r
	}
	Fn10056(m, g)
	a = m.M
r:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	Fn8719(m, b+656, b+528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(bO, float64(0)) != 0 {
		goto s
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aD
	if k == 0 {
		goto f
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+800))
	w = base.I32_trunc_sat_f64_u(bP)
	if k != 7 {
		goto t
	}
	if w == 0 {
		goto f
	}
t:
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn10113(m, W+3658, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(X)
	x = base.I32_wrap_i64(k)
	if x == 81 {
		goto u
	}
	if x != 72 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+w)+12))
	if Y == 0 {
		goto w
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	Fn10157(m, b+656, b+192, 97256, 4156008)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bQ
	F = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	Fn9870(m, b+656, b+176, b+160, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
x:
	bR = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bR
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto y
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2864
	return
a:
	return
m:
	h = base.I32_trunc_sat_f64_u(bL)
	goto n
e:
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	Fn9162(m, b+656, b+576, 214592, 4155792)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto p
h:
	bW = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bW
	goto g
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Fn9106(m, b+656, b+240, b+224, b+208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	y = f + ah
	bT = *(*float64)(unsafe.Add(a, uint32(y)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bT
	I = int64(*(*uint8)(unsafe.Add(a, uint32(y)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	Fn10157(m, b+752, b+512, 6328, 4156152)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	z = 4
	Fn9120(m, b+720, z)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+720))
	e = f + base.I32_trunc_sat_f64_u(bU)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(v)
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bc)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = p
	bV = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bV
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	if A != 0 {
		goto z
	}
	aj = Fn10115(m, 462384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aj)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	Fn9394(m, b+656, b+496, 2277240, b+480)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
A:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	Fn9900(m, b+704, b+464, b+448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	Fn10157(m, b+688, b+432, 289144, 4156224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	Fn9870(m, b+672, b+416, b+400, b+384)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto B
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	Fn10004(m, l0, b+368, b+352)
	a = m.M
	goto b
v:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	Fn10157(m, b+720, b+80, 97256, 6234864)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn9870(m, b+752, b+64, b+48, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	Fn8778(m, b+624, b+336)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(G+-1) {
		goto C
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+624))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto i
	}
	goto c
w:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	aL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn8733(m, b+656, b+128, b+112, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto x
i:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Fn10157(m, b+656, b+304, 97256, 4156080)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bS
	H = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	Fn9870(m, b+656, b+288, b+272, b+256)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
C:
	if G == 0 {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	ac = Fn10003(m, b+320)
	a = m.M
	if ac == 0 {
		goto c
	}
	goto i
z:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(A)
	goto A
B:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto b
y:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	goto b
}
func Fn5428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var Q, a, R, S, T, U, V, W, X, Y, Z, l, d, aa, ab, ac int32
	var n, e, ad, ae, af, ag, ah, ai, o, f, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av int32
	var c, p, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, q, aG, aH, aI int64
	var aJ, aK, aL, g, aM, aN, aO, aP, aQ, r, s, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, t, u, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, v, w, h, i, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, x int64
	var y, bl, bm, bn, bo, bp, bq, br, bs, z, A, bt, bu, bv, bw, bx int64
	var by, j, bz, bA, bB, k, bC, bD, bE, bF, bG, B, bH, C, bI, bJ int64
	var D, E int64
	var bK, bL, F, G, H, I, J, K, L, N, bM, O, P float64
	Q = m.G0
	a = Q - 2832
	m.G0 = a
	if 33030144 <= uint32(a+784) {
		goto g
	}
	R = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(R-(a+784)) < 131073 {
		goto g
	}
	Fn8678(m, a+784)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if p == c {
		goto h
	}
	if p != 7 {
		goto k
	}
	bK = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto h
	}
k:
	aw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ax
	Fn10157(m, a+752, a+528, 214592, 3689520)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aB
	Fn10157(m, a+720, a+512, 268120, 3689592)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	Fn10157(m, a+704, a+496, 130592, 3689664)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+712))
	if q == 0 {
		goto i
	}
	if q != 7 {
		goto l
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+704))
	if base.I32_trunc_sat_f64_u(bL) == 0 {
		goto i
	}
l:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aH
	Fn10157(m, a+672, a+480, 368, 3689736)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aL
	Fn10157(m, a+576, a+464, 140296, 3689808)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = g
	aM = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aM
	if 1 < uint64(g+-1) {
		goto m
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+704))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto j
	}
b:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	m.G0 = a + 2832
	return
a:
	return
n:
	Fn10017(m, 42, 96824)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96968)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aQ
	Fn10157(m, a+656, a+432, 430136, 3689880)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+672))
	r = *(*int64)(unsafe.Add(b, uint32(a)+664))
	I = *(*float64)(unsafe.Add(b, uint32(a)+656))
	s = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if s != 1 {
		goto p
	}
	if r != 1 {
		goto d
	}
	if base.F64_ne(H, I) != 0 {
		goto d
	}
c:
	v = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = v
	Fn10157(m, a+576, a+272, 430256, 3690024)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	bb = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = be
	Fn9870(m, a+576, a+256, a+240, a+224)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bi
	Fn10157(m, a+608, a+208, 430200, 3690096)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bk
	Fn10157(m, a+592, a+192, 183536, 3690168)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+624))
	x = *(*int64)(unsafe.Add(b, uint32(a)+600))
	N = *(*float64)(unsafe.Add(b, uint32(a)+592))
	y = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto b
	}
	if base.F64_eq(L, N) != 0 {
		goto e
	}
	goto b
m:
	if g == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aO
	Y = Fn10003(m, a+448)
	b = m.M
	if Y == 0 {
		goto b
	}
	goto j
d:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a2
	Fn10157(m, a+624, a+352, 430152, 3689952)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+672))
	t = *(*int64)(unsafe.Add(b, uint32(a)+632))
	K = *(*float64)(unsafe.Add(b, uint32(a)+624))
	u = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if u != 1 {
		goto r
	}
	if t != 1 {
		goto b
	}
	if base.F64_eq(J, K) != 0 {
		goto c
	}
	goto b
p:
	l = base.I32_wrap_i64(r)
	d = base.I32_wrap_i64(s)
	if d&-129 != 67 {
		goto s
	}
	if l&-129 == 67 {
		goto t
	}
s:
	if d != l {
		goto d
	}
	if d != 4 {
		goto u
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aU
	aa = Fn10146(m, a+416, a+400)
	b = m.M
	if aa != 0 {
		goto d
	}
	goto c
t:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aY
	ab = Fn10130(m, a+384, a+368)
	b = m.M
	if ab != 0 {
		goto c
	}
	goto d
u:
	if base.I32_trunc_sat_f64_u(H) != base.I32_trunc_sat_f64_u(I) {
		goto d
	}
	goto c
r:
	n = base.I32_wrap_i64(t)
	e = base.I32_wrap_i64(u)
	if e&-129 != 67 {
		goto v
	}
	if n&-129 == 67 {
		goto w
	}
v:
	if e != n {
		goto b
	}
	if e != 4 {
		goto x
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a6
	ad = Fn10146(m, a+336, a+320)
	b = m.M
	if ad == 0 {
		goto c
	}
	goto b
w:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ba
	ae = Fn10130(m, a+304, a+288)
	b = m.M
	if ae == 0 {
		goto b
	}
	goto c
x:
	if base.I32_trunc_sat_f64_u(J) == base.I32_trunc_sat_f64_u(K) {
		goto c
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(b, uint32(a)+776))
	if al == 0 {
		goto o
	}
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = z
	A = 2
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = A
	bt = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	Fn9166(m, a+576, a+112, 140296, a+96, 3690240, 1)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = by
	Fn10157(m, a+576, a+80, 207456, 3690312)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = j
	bz = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bz
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto y
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		goto b
	}
y:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bB
	Fn10157(m, a+576, a+64, 140296, 3690384)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = k
	bC = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bC
	if 1 < uint64(k+-1) {
		goto z
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+656))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto f
	}
	goto b
q:
	o = base.I32_wrap_i64(x)
	f = base.I32_wrap_i64(y)
	if f&-129 != 67 {
		goto A
	}
	if o&-129 == 67 {
		goto B
	}
A:
	if f != o {
		goto b
	}
	if f != 4 {
		goto C
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bo
	aj = Fn10146(m, a+176, a+160)
	b = m.M
	if aj == 0 {
		goto e
	}
	goto b
B:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bs
	ak = Fn10130(m, a+144, a+128)
	b = m.M
	if ak == 0 {
		goto b
	}
	goto e
C:
	if base.I32_trunc_sat_f64_u(L) == base.I32_trunc_sat_f64_u(N) {
		goto e
	}
	goto b
f:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bG
	Fn10157(m, a+576, a+32, 207456, 3690456)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = B
	bH = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bH
	if base.I32_wrap_i64(B) == 0 {
		goto n
	}
	C = 2
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = C
	bI = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bJ
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = D
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn9166(m, a+640, a+16, 140296, a, 3690528, 1)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	if k == 0 {
		goto b
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bE
	ap = Fn10003(m, a+48)
	b = m.M
	if ap == 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, s, aa, ab, ac, t int32
	var ad, ae, af, ag, ah, ai, g, k, aj, ak, u, f, al, v, am, an int32
	var ao, ap, aq, ar, as, at, au, w, d, x, y, av, aw, ax, ay int32
	var c, az, aA, aB, aC, aD, aE, aF, aG, z, e, aH, aI, aJ, h, l int64
	var aK, aL, n, o, A, aM, aN, B, C, aO, aP, aQ, aR, p, aS, D int64
	var aT, aU, aV, E, aW, aX, aY, aZ, a0, a1, F, G, H, a2, I, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var i, bk, bl, bm, bn, bo, q, J, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, K int64
	var L, bE, bF, N, O, bG, bH, bI, j, P, bJ, r, bK float64
	_ = Z
	Q = m.G0
	b = Q - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+880)) < 131073 {
		goto e
	}
	Fn8678(m, b+880)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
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
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	Fn10157(m, b+848, b+576, 183536, 5027784)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	Fn10157(m, b+832, b+560, 111736, 5027856)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	Fn9900(m, b+816, b+544, b+528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn10113(m, W+8386, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(X)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	aH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	Fn5615(m, b+864, b+512, l1, b+496, b+480, b+464)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	h = *(*int64)(unsafe.Add(a, uint32(b)+872))
	Z = base.B2i32(h == 0)
	if h == 0 {
		goto j
	}
	s = base.I32_trunc_sat_f64_u(L)
	if h != 7 {
		goto f
	}
	if s != 0 {
		goto f
	}
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	aa = Fn10129(m, b+416, 666728, 8)
	a = m.M
	if aa != 0 {
		goto b
	}
	if h == 0 {
		goto k
	}
	t = base.I32_trunc_sat_f64_u(L)
l:
	if h != 7 {
		goto g
	}
	if t != 0 {
		goto g
	}
k:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = A
m:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	ae = Fn10129(m, b+384, 667112, 9)
	a = m.M
	if ae == 0 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	Fn10157(m, b+2928, b+368, 667232, 5028072)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aS
	if p == 0 {
		goto n
	}
	if p != 7 {
		goto h
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(bE) != 0 {
		goto h
	}
n:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = D
o:
	E = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(E+-1) {
		goto p
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+784))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto b
	}
c:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2944
	return
a:
	return
b:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	Fn10157(m, b+2928, b+320, 593312, 5028216)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	k = g + l1
	bG = *(*float64)(unsafe.Add(a, uint32(k)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	H = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	Fn10157(m, b+752, b+304, 465008, 5028288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))))
	u = 3
	Fn9120(m, b+736, u)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(b)+736))
	f = g + base.I32_trunc_sat_f64_u(bI)
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693980203158863872
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693980271878340608
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bH
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	if v != 0 {
		goto q
	}
	am = Fn10115(m, 667904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(am)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	Fn9394(m, b+2928, b+288, 2424624, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
r:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	Fn9870(m, b+720, b+256, b+240, b+224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	Fn10157(m, b+704, b+208, 593496, 5028360)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	Fn10157(m, b+688, b+192, 139696, 5028432)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	ar = Fn10129(m, b+176, 666728, 8)
	a = m.M
	if ar == 0 {
		goto d
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn10157(m, b+2928, b+160, 128032, 5028504)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = j
	if 1 < uint64(i+-1) {
		goto s
	}
	P = float64(0)
	if base.F64_gt(j, P)|base.F64_lt(j, P) != 1 {
		goto d
	}
	r = j
	q = i
i:
	w = 3
	Fn9120(m, b+672, w)
	a = m.M
	bK = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = g + base.I32_trunc_sat_f64_u(bK)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693980959073107968
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(w)
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	if y != 0 {
		goto t
	}
	av = Fn10115(m, 667944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(av)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn9394(m, b+2928, b+112, 2424696, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
u:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	Fn9870(m, b+656, b+80, b+64, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn9870(m, b+2928, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	Fn10157(m, b+2928, b+400, 139696, 5028000)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	goto m
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	Fn10157(m, b+2928, b+448, 139696, 5027928)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	ac = Fn10129(m, b+432, 666728, 8)
	a = m.M
	if ac != 0 {
		goto b
	}
	t = s
	goto l
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	Fn10157(m, b+2928, b+352, 667240, 5028144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bF
	goto o
p:
	if E == 0 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	ah = Fn10003(m, b+336)
	a = m.M
	if ah == 0 {
		goto c
	}
	goto b
q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto r
d:
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	Fn10157(m, b+2928, b+128, 128032, 5028576)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	r = bJ
	q = bo
	goto i
s:
	if i == 0 {
		goto d
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	at = Fn10003(m, b+144)
	a = m.M
	if at != 0 {
		r = j
		q = i
		goto i
	}
	goto d
t:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(y)
	goto u
}
func Fn5810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, e, d, ao int32
	var ap, aq, ar, as, r, f, at, g, k, au, s, t, u, av, aw, v int32
	var ax, ay, az, aA, aB, aC, w, aD int32
	var c, aE, aF, aG, aH, x, aI, aJ, y, z, aK, aL, aM, aN, A, B int64
	var C, aO, aP, D, E, aQ, aR, aS, aT, F, G, H, I, aU, h, aV int64
	var aW, aX, aY, aZ, a0, a1, i, j, J, K, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, l, bd, be, bf, bg, L, N, n, bh, bi, O int64
	var o, bj, bk, bl, bm, bn, bo, bp, bq, P, Q, R, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB int64
	var S, T, U, V, bC, bD, p, bE, bF, bG, q, bH, bI, bJ, W, bK float64
	var X, Y, Z, aa, bL, ab, bM float64
	ac = m.G0
	b = ac - 2848
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+784)) < 131073 {
		goto d
	}
	Fn8678(m, b+784)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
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
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	Fn10157(m, b+768, b+528, 183536, 6133416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	Fn5794(m, b+2832, b+512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(x+-1) {
		goto n
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto e
	}
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	Fn10157(m, b+2832, b+448, 183536, 6133632)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	Fn5793(m, b+2832, b+432)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(C+-1) {
		goto o
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto g
	}
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	Fn10157(m, b+2832, b+368, 183536, 6133704)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	bC = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))))
	bD = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	Fn9876(m, b+688, b+352, b+336, b+320, b+304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn9900(m, b+2832, b+288, b+272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if i == 0 {
		goto p
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if i != 7 {
		l = i
		q = p
		goto i
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		l = i
		q = p
		goto i
	}
p:
	bE = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bE
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	bF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bF
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn9876(m, b+640, b+256, b+240, b+224, b+208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	Fn10157(m, b+624, b+192, 593888, 6133776)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	Fn9900(m, b+2832, b+176, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	l = bc
	q = bG
i:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = q
	r = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l3)))
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bd == 7 {
		goto q
	}
	f = r
r:
	if f == 0 {
		g = r
		goto s
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = at
s:
	if g == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[49])))
	if int32(uint32(k)>>16) != g {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	s = e + au
	t = k & 65535
	u = t << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = be
	bI = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = bI
t:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn10157(m, b+720, b+128, 3152, 6133920)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bh
	if n != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
k:
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bj
	if 1 < uint64(o+-1) {
		goto v
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto l
	}
c:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto w
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2848
	return
a:
	return
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto x
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	Fn10004(m, l0, b+480, b+464)
	a = m.M
	goto b
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	ah = Fn10003(m, b+496)
	a = m.M
	if ah == 0 {
		goto f
	}
	goto e
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto y
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	Fn10004(m, l0, b+400, b+384)
	a = m.M
	goto b
o:
	if C == 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	al = Fn10003(m, b+416)
	a = m.M
	if al == 0 {
		goto h
	}
	goto g
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
q:
	f = base.I32_trunc_sat_f64_u(bH)
	goto r
j:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	Fn9162(m, b+2832, b+144, 261408, 6133848)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	v = base.B2i32(n != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bJ) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(v)
	if v != 1 {
		goto k
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bi
	O = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	W = float64(1)
	bK = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(bK) != 0 {
		goto z
	}
	X = float64(0)
A:
	if base.I32_wrap_i64(O) != 0 {
		goto B
	}
	Y = X
C:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = Y
	goto k
z:
	X = W
	goto A
B:
	Y = W
	goto C
l:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	Fn10157(m, b+2832, b+96, 111736, 6133992)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bo
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bL
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	Fn10157(m, b+2832, b+80, 244576, 6134064)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn10157(m, b+2832, b+64, 128016, 6134136)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ab
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if br != 1 {
		goto m
	}
	if R != 1 {
		goto m
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+704))
	w = base.F64_lt(bM, ab)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(w)
	goto c
v:
	if o == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	ax = Fn10003(m, b+112)
	a = m.M
	if ax == 0 {
		goto c
	}
	goto l
m:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	aB = Fn10149(m, b+48, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	w = base.B2i32(aB == -1)
	goto D
w:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	goto b
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, f, L, o, v, w, N, O, x, P, Q, R, S int32
	var T, U, V, W, X, y, Y, Z, z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap int32
	var c, A, aq, ar, g, p, as, at, au, av, aw, ax, ay, az, h, aA int64
	var aB, aC, aD, aE, aF, B, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, q, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, i, a7, a8, a9, ba, bb, bc, C, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, j, bw, bx int64
	var by, bz, bA, d, r, bB, bC, bD, bE, bF, bG, k, bH, bI, bJ, bK int64
	var bL, e, s, bM, bN, bO, bP, bQ, bR int64
	var bS, D, bT, E, F, bU, bV, G, H, bW, bX, l, t, bY, n, u float64
	I = m.G0
	b = I - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+896)) < 131073 {
		goto g
	}
	Fn8678(m, b+896)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	f = Fn10114(m, l1, 1)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if A == c {
		goto h
	}
	if A != 7 {
		goto q
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto h
	}
q:
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	Fn10157(m, b+816, b+704, 704712, 5388720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+816))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	v = o + f
	g = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = D
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto r
	}
	Fn10056(m, f)
	a = m.M
s:
	if g != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto i
	}
t:
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p == 0 {
		goto j
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = base.I32_trunc_sat_f64_u(bT)
	if p != 7 {
		goto u
	}
	if w == 0 {
		goto j
	}
u:
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = Fn10113(m, N+8506, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(O)
	x = base.I32_wrap_i64(p)
	if x == 81 {
		goto v
	}
	if x != 72 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(o+w)+12))
	if P == 0 {
		goto x
	}
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	Fn10157(m, b+848, b+192, 296120, 5388936)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn9870(m, b+864, b+176, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+864))
	e = bL
	n = bY
y:
	if e == 0 {
		goto z
	}
	if e != 7 {
		s = e
		u = n
		goto k
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		s = e
		u = n
		goto k
	}
z:
	s = 7
	u = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = u
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto A
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2944
	return
a:
	return
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	Fn9626(m, b+864, b+240, b+224, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
l:
	if d == 0 {
		goto B
	}
	if d != 7 {
		r = d
		t = l
		goto m
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		r = d
		t = l
		goto m
	}
B:
	r = 7
	t = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = t
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto C
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	Fn10004(m, l0, b+368, b+352)
	a = m.M
	goto d
b:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+864))
	d = bA
	l = bX
	goto l
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	Fn9626(m, b+864, b+592, b+576, b+560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
n:
	Fn10017(m, 42, 97192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 97192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if q == 0 {
		goto n
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = base.I32_trunc_sat_f64_u(bV)
	if q != 7 {
		goto D
	}
	if y == 0 {
		goto n
	}
D:
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = Fn10113(m, Y+8507, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(Z)
	z = base.I32_wrap_i64(q)
	if z == 81 {
		goto E
	}
	if z != 72 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o+y)+12))
	if aa == 0 {
		goto G
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn10157(m, b+848, b+544, 296120, 5389224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a3
	Fn9870(m, b+864, b+528, b+512, b+496)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
r:
	if g == 0 {
		goto i
	}
	goto s
w:
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	Fn10157(m, b+832, b+80, 296120, 6287640)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn9870(m, b+816, b+64, b+48, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+816))
	e = aY
	n = bU
	goto y
v:
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	Fn8778(m, b+784, b+336)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(B+-1) {
		goto H
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+784))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto o
	}
	goto e
x:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Fn8725(m, b+864, b+128, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
o:
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn10157(m, b+848, b+304, 296120, 5389008)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	Fn9870(m, b+864, b+288, b+272, b+256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
H:
	if B == 0 {
		goto e
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	T = Fn10003(m, b+320)
	a = m.M
	if T == 0 {
		goto e
	}
	goto o
F:
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	Fn10157(m, b+832, b+432, 296120, 6287712)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	Fn9870(m, b+816, b+416, b+400, b+384)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = bv
	l = bW
	goto l
E:
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	Fn8778(m, b+736, b+688)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(C+-1) {
		goto I
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+736))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto p
	}
	goto f
G:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	Fn8725(m, b+864, b+480, b+464, b+448)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
p:
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	Fn10157(m, b+848, b+656, 296120, 5389296)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	Fn9870(m, b+864, b+640, b+624, b+608)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
I:
	if C == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	ae = Fn10003(m, b+672)
	a = m.M
	if ae == 0 {
		goto f
	}
	goto p
C:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto d
A:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto d
}
func Fn7116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, h, p, i, j, aa, d, q, ab, ac, ad, ae, af int32
	var ag, r, ah, ai, aj, ak, al, am, s, l, e, t, an, ao, u, ap int32
	var n, aq, ar, as, v, at, au, av, aw, ax, ay, k, az, aA, aB, o int32
	var aC, aD, aE, aF int32
	var c, w, aG, aH, aI, aJ, aK, x, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var y, z, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var A, a7, B, C, a8, a9, D, E, f, ba, bb, bc, bd, g, F, G int64
	var be, bf, bg, bh, bi, bj, bk, H, I, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, J, K, bv, L, bw, bx, by, N, O, bz, bA, bB, bC int64
	var P, bD, bE, Q, bF, bG, R, S, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, T, U, bR, bS, V, W, bT, bU float64
	X = m.G0
	b = X - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+864)) < 131073 {
		goto i
	}
	Fn8678(m, b+864)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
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
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	p = h + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[50]))))
	bP = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	i = b + 656
	j = b + 552
	aa = m.G0
	d = aa - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if q == 6 {
		goto m
	}
	if q != 33 {
		goto n
	}
	aH = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aI
	Fn8721(m, d+32, d+16)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	Fn8779(m, i, d)
	a = m.M
j:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(x+-1) {
		goto o
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+656))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*float64)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(bQ))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(ad)>>4) & 1)
	goto j
n:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto j
k:
	Fn9120(m, b+800, 4)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	Fn10157(m, b+784, b+520, 376, 5453736)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	Fn9306(m, b+640, b+504, b+488)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = -2251799813685248
	y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	r = 0
	Fn9895(m, b+848, b+472, b+456, b+440, r, b+632)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aY
	Fn7117(m, b+640, l1, b+424, b+408)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	Fn10157(m, b+832, b+392, 316048, 5453808)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	Fn10157(m, b+816, b+376, 703200, 5453880)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	Fn9881(m, b+640, b+360, b+344)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = A
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	C = A & 4294967295
	if C == 72 {
		goto p
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	Fn9115(m, b+640, b+328)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	Fn10116(m, b+312)
	a = m.M
p:
	bR = *(*float64)(unsafe.Add(a, uint32(b)+800))
	s = base.I32_trunc_sat_f64_u(bR)
	l = h + s
	e = r
q:
	if C != 72 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t <= e {
		goto b
	}
	if uint32(t) <= uint32(e) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(an) <= uint32(e) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+ao+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bv
	if base.I32_wrap_i64(K) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = base.F64_convert_i32_u(s)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	bw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9424(m, b+752, b+168, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
t:
	k = e + 1
e:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = by
	N = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+736, b+152, 711600, 5453952)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	Fn10157(m, b+720, b+136, 667232, 5454024)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	Fn1978(m, b+704, l1, b+120)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if o < 6 {
		goto f
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bU) == 0) != 0 {
		goto f
	}
	if o|128 == 195 {
		goto f
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = P
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	Q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Fn9293(m, b+688, b+104, b+88)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
u:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	S = 4694359603389923328
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	Fn9233(m, b+672, b+72, b+56)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	Fn9870(m, b+640, b+40, b+24, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = k
	goto q
o:
	if x == 0 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	ae = Fn10003(m, b+536)
	a = m.M
	if ae == 0 {
		goto l
	}
	goto k
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	goto d
b:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if bg != 0 {
		goto v
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(bT) == 0 {
		goto w
	}
v:
	Fn10117(m)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn9116(m, b+640, b+264)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
w:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	Fn10157(m, b+640, b+248, 712168, 5454096)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	bl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	Fn9881(m, b+640, b+232, b+216)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto x
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	Fn10004(m, l0, b+200, b+184)
	a = m.M
y:
	m.G0 = b + 2912
	return
r:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	Fn9207(m, b+640, b+296)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bd
	bS = *(*float64)(unsafe.Add(a, uint32(b)+784))
	n = h + base.I32_trunc_sat_f64_u(bS)
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aq) < 3 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ar) <= 2 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+as)+16))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+608))
	if 1 < uint64(G+-1) {
		goto A
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+600))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		k = e
		goto e
	}
	goto b
s:
	if f&4398046511104 != 0 {
		u = b + 640
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
g:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	goto h
z:
	if g&4398046511104 != 0 {
		v = b + 600
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
A:
	if G == 0 {
		k = e
		goto e
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	at = Fn10003(m, b+280)
	a = m.M
	if at == 0 {
		k = e
		goto e
	}
	goto b
x:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto y
f:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	goto u
}
func Fn7591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, ae, af, t, c, e, ag, f, n, ah, u, v, w, ai, aj int32
	var ak, x, g, al, h, o, am, y, z, A, an, ao, ap, aq, ar, B int32
	var i, as, j, p, at, C, D, E, au, av, F, k, aw, l, q, ax int32
	var G, H, I, ay, az, aA, J, aB, aC, aD, aE, aF, aG, aH int32
	var d, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, K, L, a2, a3, N, O, a4, a5, a6, a7, a8 int64
	var a9, P, ba, bb, bc, bd, be, bf, bg, bh, r, s, Q, R, bi, bj int64
	var bk, bl, bm, bn, bo, bp, S, T, bq, br, U, V, bs, bt, bu, bv int64
	var W, bw, bx, X, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, Y int64
	var b2, b3, b4, b5, Z, aa, b6, b7, b8, b9, ca, ab, ac float64
	ad = m.G0
	b = ad - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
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
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aI == 7 {
		goto l
	}
	e = t
m:
	if e == 0 {
		f = t
		goto n
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ag
n:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[52])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + ah
	v = n & 65535
	w = v << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	b3 = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b3
o:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	Fn10157(m, b+656, b+544, 129200, 3810408)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	Fn9870(m, b+704, b+528, b+512, b+496)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	x = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aY == 7 {
		goto p
	}
	g = x
q:
	if g == 0 {
		h = x
		goto r
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = al
r:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[53])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + am
	z = o & 65535
	A = z << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	b5 = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = b5
s:
	K = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	Fn10157(m, b+608, b+464, 127936, 3810552)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	Fn9870(m, b+608, b+448, b+432, b+416)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	Fn10157(m, b+704, b+400, 128088, 3810624)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(P+-1) {
		goto t
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto f
	}
b:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bl
	F = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bm == 7 {
		goto u
	}
	k = F
v:
	if k == 0 {
		l = F
		goto w
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
w:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[54])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	G = c + ax
	H = q & 65535
	I = H << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bn
	b9 = *(*float64)(unsafe.Add(a, uint32(G+I+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = b9
x:
	S = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	Fn10157(m, b+608, b+288, 132536, 3810840)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	Fn9870(m, b+608, b+272, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l1)
	J = c + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	ca = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ca
	if W != 6 {
		goto y
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	Fn8778(m, b+576, b+144)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(X+-1) {
		goto z
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto h
	}
i:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	Fn9870(m, b+608, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto A
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
B:
	m.G0 = b + 2768
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(b2)
	goto m
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	Fn9162(m, b+704, b+560, 443768, 3810336)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(b4)
	goto q
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	Fn9162(m, b+608, b+480, 443768, 3810480)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto s
f:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bd
	B = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if be == 7 {
		goto C
	}
	i = B
D:
	if i == 0 {
		j = B
		goto E
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = as
E:
	if j == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[55])))
	if int32(uint32(p)>>16) != j {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + at
	D = p & 65535
	E = D << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bf
	b7 = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = b7
F:
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	Q = 4687716422854377472
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	Fn9870(m, b+608, b+352, b+336, b+320)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
t:
	if P == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	ar = Fn10003(m, b+384)
	a = m.M
	if ar == 0 {
		goto b
	}
	goto f
C:
	i = base.I32_trunc_sat_f64_u(b6)
	goto D
k:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	Fn9162(m, b+608, b+368, 241168, 3810696)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto F
u:
	k = base.I32_trunc_sat_f64_u(b8)
	goto v
g:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	Fn9162(m, b+608, b+304, 443768, 3810768)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto x
y:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	Fn10157(m, b+624, b+224, 96720, 6217872)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	Fn9876(m, b+672, b+208, b+192, b+176, b+160)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
h:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	Fn10157(m, b+640, b+112, 96720, 3810912)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	Fn9876(m, b+608, b+96, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
z:
	if X == 0 {
		goto i
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	aB = Fn10003(m, b+128)
	a = m.M
	if aB == 0 {
		goto i
	}
	goto h
A:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto B
}
func Fn7610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var P, a, Q, R, f, e, d, S, p, T, U, V, q, W, X, r int32
	var s, t, Y, Z, aa, ab, ac, u, ad, v, ae, w, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, x, as, at, au, av, aw, ax int32
	var c, y, z, A, ay, B, C, az, aA, aB, aC, aD, aE, aF, aG, l int64
	var aH, aI, aJ, g, D, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var h, aV, aW, aX, aY, aZ, a0, a1, a2, a3, i, a4, a5, a6, a7, E int64
	var a8, a9, F, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, j, bt, bu, bv, bw, G, k, bx, by, bz int64
	var bA, bB, bC, bD, bE, H, bF, bG, I, bH, bI, bJ, bK, J int64
	var bL, bM, bN, n, bO, o, K, bP, bQ, L, N, bR, bS, O, bT, bU float64
	var bV float64
	P = m.G0
	a = P - 2928
	m.G0 = a
	if 33030144 <= uint32(a+880) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(Q-(a+880)) < 131073 {
		goto c
	}
	Fn8678(m, a+880)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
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
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = Fn10114(m, l1, 4)
	b = m.M
	d = f + e
	bL = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = bL
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto k
	}
	Fn10056(m, e)
	b = m.M
k:
	bM = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = bM
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto l
	}
	Fn10056(m, e)
	b = m.M
l:
	S = *(*int32)(unsafe.Add(b, uint32(d)))
	p = f + S
	bN = *(*float64)(unsafe.Add(b, uint32(p)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = bN
	A = int64(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = A
	ay = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ay
	Fn10157(m, a+848, a+624, 127168, 5604864)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = B
	az = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aE
	Fn9876(m, a+720, a+608, a+592, a+576, a+560)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aG
	Fn10157(m, a+720, a+544, 611128, 5604936)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+720))
	l = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*uint8)(unsafe.Add(b, uint32(d)+48)) = uint8(l)
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = n
	q = base.I32_wrap_i64(l)
	if uint32(q) < 3 {
		goto d
	}
	Fn10056(m, e)
	b = m.M
	if q != 72 {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(n))))
	g = 1
	o = base.F64_convert_i32_u(W)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = o
	r = 0
	s = Fn10106(m, r, 2)
	b = m.M
	t = f + s
	*(*int32)(unsafe.Add(b, uint32(t))) = r
	K = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = K
	D = 72
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = D
	aK = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aM
	Fn9212(m, a+720, a+512, a+496)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = K
	Z = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if Z == 0 {
		goto n
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aO
	Fn10157(m, a+800, a+480, 317672, 5605008)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aS
	Fn9881(m, a+832, a+464, a+448)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
o:
	h = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = h
	aV = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aV
	if h == 0 {
		goto e
	}
	bP = *(*float64)(unsafe.Add(b, uint32(a)+800))
	u = base.I32_trunc_sat_f64_u(bP)
	if h != 7 {
		goto p
	}
	if u == 0 {
		goto e
	}
p:
	ad = 0
	v = *(*int32)(unsafe.Add(b, _consts[11]))
	ae = Fn10113(m, v+6289, ad)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(ae)
	w = base.I32_wrap_i64(h)
	if w == 81 {
		goto q
	}
	if w != 72 {
		goto r
	}
	af = *(*int32)(unsafe.Add(b, uint32(f+u)+12))
	if af == 0 {
		goto s
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aX
	Fn10157(m, a+752, a+272, 460416, 5605224)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a3
	Fn9870(m, a+720, a+256, a+240, a+224)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
t:
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+720))
	E = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = bQ
	k = E
f:
	if base.I32_wrap_i64(g) == 4 {
		goto g
	}
	if k&4294967295 == 4 {
		goto g
	}
	if g == 1 {
		O = o
		goto u
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = by
	Fn9067(m, a+720, a+96)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+720))
	O = bS
u:
	if k == 1 {
		x = a + 768
		goto v
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bA
	Fn9067(m, a+640, a+80)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = a + 640
v:
	bT = *(*float64)(unsafe.Add(b, uint32(x)))
	as = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+64)) = uint8(as)
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = base.F64_sub(O, bT)
h:
	bF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bG
	Fn10157(m, a+720, a+32, 721928, 5605368)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = I
	bV = *(*float64)(unsafe.Add(b, uint32(a)+720))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = bV
	av = Fn10113(m, v+6290, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(av)
	if base.I32_wrap_i64(I) == 0 {
		goto w
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a))) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bK
	Fn9166(m, a+720, a+16, 244040, a, 5606952, 1)
	b = m.M
	aw = m.ExcPending
	if aw == 0 {
		J = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(b, uint32(l0))) = J
		m.G0 = a + 2928
		return
	}
a:
	return
d:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aI
	Fn9872(m, a+720, a+528)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	bO = *(*float64)(unsafe.Add(b, uint32(a)+720))
	g = aJ
	o = bO
	goto m
n:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aU
	Fn9073(m, a+832, a+432)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto o
i:
	bR = *(*float64)(unsafe.Add(b, uint32(a)+720))
	G = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = bR
	k = G
	goto f
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = j
	bt = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	Fn9502(m, a+720, a+320, a+304, a+288)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto i
e:
	Fn10017(m, 42, 97192)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bl
	Fn10157(m, a+736, a+160, 460416, 6306576)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = br
	Fn9870(m, a+768, a+144, a+128, a+112)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+776))
	k = bs
	goto f
q:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a9
	Fn8778(m, a+672, a+416)
	b = m.M
	F = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if 1 < uint64(F+-1) {
		goto x
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+672))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto j
	}
	goto b
s:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = i
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	Fn8726(m, a+720, a+208, a+192, a+176)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
j:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bd
	Fn10157(m, a+752, a+384, 460416, 5605296)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bj
	Fn9870(m, a+720, a+368, a+352, a+336)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
x:
	if F == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bb
	aj = Fn10003(m, a+400)
	b = m.M
	if aj == 0 {
		goto b
	}
	goto j
g:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bE
	Fn9070(m, a+720, 1, a+64, a+48)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+720))
	H = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*uint8)(unsafe.Add(b, uint32(d)+64)) = uint8(H)
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = bU
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto h
	}
	Fn10056(m, e)
	b = m.M
	goto h
w:
	Fn10017(m, 42, 96824)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, z, c, e, aA, f, r, aB, A, B, C, aC, aD int32
	var aE, g, h, D, E, aF, i, s, aG, F, G, H, aH, aI, aJ, aK int32
	var j, t, aL, I, J, K, aM, aN, aO, L, k, aP, l, u, aQ, N int32
	var O, P, aR, aS, aT, Q, n, aU, o, v, aV, R, S, T, aW, aX int32
	var aY, U, p, aZ, q, w, a0, V, W, X, a1, a2 int32
	var d, a3, a4, a5, a6, a7, a8, Y, Z, a9, ba, bb, bc, aa, bd, be int64
	var ab, bf, bg, bh, bi, bj, ac, ad, bk, bl, bm, bn, ae, bo, bp, bq int64
	var br, bs, af, ag, bt, bu, bv, bw, bx, by, ah, ai, x, aj, bz, bA int64
	var bB, bC, ak, al, bD, bE, bF, bG, am, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, an, ao, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, ap, aq, bZ int64
	var b0 int64
	var b1, b2, ar, as, b3, y, b4, at, au, b5, b6, b7, av, aw, b8, b9 float64
	var ca, cb float64
	ax = m.G0
	b = ax - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+656)) < 131073 {
		goto d
	}
	Fn8678(m, b+656)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a4
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto o
	}
	e = z
p:
	if e == 0 {
		f = z
		goto q
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aA
q:
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[58])))
	if int32(uint32(r)>>16) != f {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + aB
	B = r & 65535
	C = B << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	b2 = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b2
r:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	Fn9870(m, b+544, b+400, b+384, b+368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(aa+-1) {
		goto s
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+544))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto f
	}
g:
	L = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto t
	}
	k = L
u:
	if k == 0 {
		l = L
		goto v
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aP
v:
	if l == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[59])))
	if int32(uint32(u)>>16) != l {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aQ
	O = u & 65535
	P = O << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	b7 = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b7
w:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	Fn9870(m, b+432, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(am+-1) {
		goto x
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto c
	}
y:
	Q = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto z
	}
	n = Q
A:
	if n == 0 {
		o = Q
		goto B
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aU
B:
	if o == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[60])))
	if int32(uint32(v)>>16) != o {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + aV
	S = v & 65535
	T = S << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	b9 = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b9
C:
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn10157(m, b+576, b+96, 433816, 6188352)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn9870(m, l0, b+80, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
b:
	U = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto D
	}
	p = U
E:
	if p == 0 {
		q = U
		goto F
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aZ
F:
	if q == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[61])))
	if int32(uint32(w)>>16) != q {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	V = c + a0
	W = w & 65535
	X = W << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	cb = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cb
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn9887(m, b+560, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		m.G0 = b + 2704
		return
	}
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(b1)
	goto p
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	Fn9162(m, b+560, b+416, 902192, 6187992)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bg == 7 {
		goto G
	}
	g = 0
H:
	h = c + g
	D = b + 464
	y = float64(0)
I:
	E = 0
	if g == E {
		i = E
		goto J
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	i = aF
J:
	if i == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+6188064+i<<2&28)))
	if int32(uint32(s)>>16) != i {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = c + aG
	G = s & 65535
	H = G << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bh
	b4 = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b4
K:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bn
	Fn9870(m, b+528, b+320, b+304, b+288)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ae+-1) {
		goto L
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+528))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto m
	}
	goto b
s:
	if aa == 0 {
		goto g
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	aE = Fn10003(m, b+352)
	a = m.M
	if aE == 0 {
		goto g
	}
	goto f
G:
	g = base.I32_trunc_sat_f64_u(b3)
	goto H
l:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	Fn9162(m, b+560, b+336, 433904, 6188064)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto K
m:
	if g != 0 {
		goto M
	}
	j = 0
N:
	if j == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+6188136+j<<2&28)))
	if int32(uint32(t)>>16) != j {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = c + aL
	J = t & 65535
	K = J << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	b5 = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b5
O:
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn9887(m, b+560, b+240, b+224)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ab&4294967167 != 67 {
		goto P
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
Q:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ai
	*(*int64)(unsafe.Add(a, uint32(D))) = ai
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ah
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4686476173738246144
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = y
	Fn10143(m, l0, 5, b+448)
	a = m.M
	y = base.F64_add(y, float64(1))
	goto I
L:
	if ae == 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	aJ = Fn10003(m, b+272)
	a = m.M
	if aJ == 0 {
		goto b
	}
	goto m
M:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	j = aK
	goto N
n:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	Fn9162(m, b+560, b+256, 902168, 6188136)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto O
P:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	Fn9072(m, b+560, b+208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto Q
t:
	k = base.I32_trunc_sat_f64_u(b6)
	goto u
h:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	Fn9162(m, b+560, b+192, 433904, 6188208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto w
c:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto b
x:
	if am == 0 {
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	aT = Fn10003(m, b+128)
	a = m.M
	if aT != 0 {
		goto y
	}
	goto c
z:
	n = base.I32_trunc_sat_f64_u(b8)
	goto A
i:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	Fn9162(m, b+560, b+112, 268120, 6188280)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto C
D:
	p = base.I32_trunc_sat_f64_u(ca)
	goto E
j:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	Fn9162(m, b+560, b+32, 902168, 6188424)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, ax, ay, az, c, t, D, g, aA, h, u, aB, E, F, G int32
	var aC, aD, aE, aF, H, i, aG, j, v, aH, I, J, K, aI, aJ, aK int32
	var w, aL, L, k, aM, l, x, aN, N, O, P, aO, aP, Q, n, aQ int32
	var o, y, aR, R, S, T, aS, U, aT, aU, V, p, aV, q, z, aW int32
	var W, X, Y, aX, aY, Z, r, aZ, s, A, a0, aa, ab, ac, a1, a2 int32
	var a3, a4 int32
	var d, ad, a5, a6, a7, a8, a9, ae, ba, bb, bc, e, bd, be, bf, bg int64
	var bh, bi, af, ag, ah, bj, bk, bl, bm, bn, bo, bp, ai, aj, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, B, ak, al, bz, bA, bB, am, bC, bD int64
	var bE, bF, bG, bH, an, ao, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var ap, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, f, aq, b4, b5, ar, as, C, at, b6, b7, b8, b9, au float64
	var av, ca, cb, cc, cd float64
	aw = m.G0
	b = aw - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ax-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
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
	az = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn10114(m, l1, 1)
	a = m.M
	D = c + t
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = b1
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto p
	}
	Fn10056(m, t)
	a = m.M
p:
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto q
	}
	g = 0
r:
	if g == 0 {
		h = az
		goto s
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aA
s:
	if h == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[62])))
	if int32(uint32(u)>>16) != h {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + aB
	F = u & 65535
	G = F << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a6
	b3 = *(*float64)(unsafe.Add(a, uint32(E+G+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = b3
t:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	Fn10157(m, b+480, b+336, 97528, 3522552)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	Fn7774(m, b+2544, b+320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = f
	if 1 < uint64(e+-1) {
		goto u
	}
	aq = float64(0)
	if base.F64_gt(f, aq)|base.F64_lt(f, aq) == 1 {
		goto d
	}
	C = f
v:
	at = float64(0)
	if base.F64_gt(C, at)|base.F64_lt(C, at) == 1 {
		goto e
	}
f:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bt
	Q = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto w
	}
	n = Q
x:
	if n == 0 {
		o = Q
		goto y
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aQ
y:
	if o == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[63])))
	if int32(uint32(y)>>16) != o {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + aR
	S = y & 65535
	T = S << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	U = R + T + y&65528 + 8
	B = bv
z:
	b9 = *(*float64)(unsafe.Add(a, uint32(U)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	ak = 4637863191261478912
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	bz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	Fn9870(m, b+384, b+160, b+144, b+128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(am+-1) {
		goto A
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+384))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto h
	}
i:
	Z = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto B
	}
	r = Z
C:
	if r == 0 {
		s = Z
		goto D
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = aZ
D:
	if s == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[64])))
	if int32(uint32(A)>>16) != s {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aa = c + a0
	ab = A & 65535
	ac = ab << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bN
	cd = *(*float64)(unsafe.Add(a, uint32(aa+ac+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cd
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	a2 = *(*int32)(unsafe.Add(a, _consts[11]))
	a3 = Fn10113(m, a2+2273, t)
	a = m.M
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(a3)
	bS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	Fn9870(m, b+2544, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
E:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
F:
	m.G0 = b + 2560
	return
a:
	return
q:
	g = base.I32_trunc_sat_f64_u(b2)
	goto r
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	Fn9162(m, b+2544, b+352, 245536, 3522480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto t
e:
	L = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto G
	}
	k = L
H:
	if k == 0 {
		l = L
		goto I
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aM
I:
	if l == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[65])))
	if int32(uint32(x)>>16) != l {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aN
	O = x & 65535
	P = O << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bn
	b7 = *(*float64)(unsafe.Add(a, uint32(N+P+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = b7
J:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn9881(m, l0, b+208, b+192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto F
K:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	aL = Fn10003(m, b+288)
	a = m.M
	if aL == 0 {
		goto f
	}
	goto e
d:
	H = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf == 7 {
		goto L
	}
	i = H
M:
	if i == 0 {
		j = H
		goto N
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aG
N:
	if j == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[66])))
	if int32(uint32(v)>>16) != j {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + aH
	J = v & 65535
	K = J << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bg
	b5 = *(*float64)(unsafe.Add(a, uint32(I+K+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = b5
O:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn10157(m, b+448, b+256, 263592, 3522696)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(ah+-1) {
		goto P
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+448))
	as = float64(0)
	w = base.F64_gt(ar, as) | base.F64_lt(ar, as) ^ 1
n:
	C = base.F64_convert_i32_u(w)
	goto v
u:
	if e == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	aF = Fn10003(m, b+304)
	a = m.M
	if aF == 0 {
		goto K
	}
	goto d
L:
	i = base.I32_trunc_sat_f64_u(b4)
	goto M
m:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn9162(m, b+2544, b+272, 245536, 3522624)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto O
P:
	if base.B2i32(ah == 0) != 0 {
		w = 1
		goto n
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	aK = Fn10003(m, b+240)
	a = m.M
	w = base.B2i32(aK == 0)
	goto n
G:
	k = base.I32_trunc_sat_f64_u(b6)
	goto H
l:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	Fn9162(m, b+2544, b+224, 307040, 3522768)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto J
w:
	n = base.I32_trunc_sat_f64_u(b8)
	goto x
g:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	Fn9162(m, b+2544, b+176, 267832, 3522840)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	U = b + 2544
	B = by
	goto z
h:
	V = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto Q
	}
	p = V
R:
	if p == 0 {
		q = V
		goto S
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aV
S:
	if q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[67])))
	if int32(uint32(z)>>16) != q {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	W = c + aW
	X = z & 65535
	Y = X << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bF
	cb = *(*float64)(unsafe.Add(a, uint32(W+Y+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cb
T:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn9881(m, b+2544, b+80, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	goto E
A:
	if am == 0 {
		goto i
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	aU = Fn10003(m, b+112)
	a = m.M
	if aU == 0 {
		goto i
	}
	goto h
Q:
	p = base.I32_trunc_sat_f64_u(ca)
	goto R
o:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	Fn9162(m, b+2544, b+96, 307136, 3522912)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto T
B:
	r = base.I32_trunc_sat_f64_u(cc)
	goto C
j:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	Fn9162(m, b+2544, b+48, 306832, 3522984)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, al, d, h, c, am, an, ao, i, ap, aq int32
	var ar, j, as, at, au, av, k, aw, ax, ay, az, l, aA, aB, aC, n int32
	var o, aD, aE, aF, p, aG, aH, aI, q, aJ, aK, aL, r, aM, aN, aO int32
	var s, aP, aQ, aR, t, aS, aT, u, aU, aV, aW, aX int32
	var e, v, aY, aZ, w, x, a0, a1, a2, a3, y, a4, a5, z, A, a6 int64
	var a7, B, C, a8, a9, D, E, ba, bb, F, G, bc, bd, H, I, be int64
	var bf, J, K, bg, bh, L, N, bi, bj, O, P, bk, bl, Q, R, bm int64
	var bn, S, T, bo, bp, U, V, bq, br, W, X, bs, bt, Y, Z, aa int64
	var bu, f, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var ab, ac, bJ, bK int64
	var ad, ae, bL, bM, g, af, bN float64
	ag = m.G0
	b = ag - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+944)) < 131073 {
		goto f
	}
	Fn8678(m, b+944)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(v+-1) {
		goto g
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto e
	}
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	Fn10157(m, b+928, b+592, 97528, 2641056)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+928))
	c = h + base.I32_trunc_sat_f64_u(bL)
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	switch am + -9 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	case 4:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 11:
		goto p
	case 15:
		goto q
	case 18:
		goto r
	}
a:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto s
	}
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2992
	return
d:
	return
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto t
	}
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if v == 0 {
		goto e
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aZ
	aj = Fn10003(m, b+608)
	a = m.M
	if aj != 0 {
		goto h
	}
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(Z == 0) == 0 {
		goto u
	}
	g = float64(1)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = g
	af = float64(0)
	if base.F64_gt(g, af)|base.F64_lt(g, af) != 0 {
		goto w
	}
	u = h + l1
	bN = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bN
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	bu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	Fn10157(m, b+896, b+160, 6328, 2641128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	Fn9876(m, b+640, b+144, b+128, b+112, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bC
w:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 0 {
		goto x
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
y:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	Y = 4681596266256269312
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	aT = Fn10130(m, b+416, b+400)
	a = m.M
	if aT == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto z
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = aQ
A:
	if t != 84 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	bq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	W = 4681626502826033152
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	aS = Fn10130(m, b+576, b+560)
	a = m.M
	if aS != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto B
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = aN
C:
	if s != 79 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	bo = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	U = 4681625403314405376
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	aP = Fn10130(m, b+544, b+528)
	a = m.M
	if aP == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto D
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = aK
E:
	if r != 68 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = R
	bm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	S = 4681623204291149824
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	aM = Fn10130(m, b+512, b+496)
	a = m.M
	if aM == 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto F
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = aH
G:
	if q != 68 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	bk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	Q = 4681600114546966528
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	aJ = Fn10130(m, b+480, b+464)
	a = m.M
	if aJ == 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto H
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = aE
I:
	if p != 68 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	bi = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	O = 4681610559907430400
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	aG = Fn10130(m, b+448, b+432)
	a = m.M
	if aG == 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto J
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aB
K:
	o = n & 65535
	if o == 73 {
		goto y
	}
	if o != 68 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	bg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	L = 4681594616988827648
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	aD = Fn10130(m, b+384, b+368)
	a = m.M
	if aD == 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto L
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ay
M:
	if l != 68 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	be = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	J = 4681621555023708160
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	aA = Fn10130(m, b+352, b+336)
	a = m.M
	if aA == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto N
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = au
O:
	if k != 68 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	ba = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	F = 4681589669186502656
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	aw = Fn10130(m, b+320, b+304)
	a = m.M
	if aw != 0 {
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	bc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	H = 4681591318453944320
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	ax = Fn10130(m, b+288, b+272)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto P
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = aq
Q:
	if j != 68 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	B = 4681616607221383168
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	as = Fn10130(m, b+256, b+240)
	a = m.M
	if as != 0 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	D = 4681618256488824832
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	at = Fn10130(m, b+224, b+208)
	a = m.M
	if at == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto R
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = an
S:
	if i != 68 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	z = 4681615507709755392
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	ap = Fn10130(m, b+192, b+176)
	a = m.M
	if ap == 0 {
		goto a
	}
	goto b
R:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = ao
	goto S
P:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = ar
	goto Q
N:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = av
	goto O
L:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = az
	goto M
J:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = aC
	goto K
H:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aF
	goto I
F:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aI
	goto G
D:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = aL
	goto E
B:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = aO
	goto C
z:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = aR
	goto A
u:
	bM = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(Z == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bM) == 0))
	goto v
x:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn9504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, ae, af, ag, ah, D, ai, aj, ak, al, am, E, an, ao, ap, aq int64
	var ar, F, as, at, au, i, G, H, av, aw, ax, ay, I, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, J, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, K, aV, aW, L, aX, aY, aZ, a0, a1, a2, N, a3 int64
	var a4, a5, a6, a7, O, a8, a9, ba, bb, bc, P, bd, be, bf, Q, bg int64
	var bh, bi, bj, bk, bl, bm int64
	var bn, b, bo, j, e, k, bp, l, n, R, bq, br, o, p, S, bs int32
	var bt, bu, q, r, T, bv, bw, f, d, g, U, bx, by, bz, bA, z int32
	var A, V, W, X, h, Y, bB, bC, bD, bE, s, bF, t, u, Z, bG int32
	var bH, v, w, aa, bI, bJ, bK, x, y, ab, bL, bM int32
	var bN, bO, bP, bQ, B, ac, bR, C, ad, bS, bT, bU float64
	c = 0
	bn = m.G0
	b = bn - 928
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
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = af
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo != 0 {
		goto g
	}
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bN) != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	e = j + l1
	bO = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bO
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(k)
	if k == 195 {
		goto i
	}
	if k == 72 {
		goto j
	}
	if k != 67 {
		goto k
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	l = Fn10049(m, bp, 72)
	a = m.M
	n = j + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn10109(m, l, R, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	ai = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9287(m, b+832, b+80, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
h:
	bP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bP
	bQ = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bQ
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	av = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
l:
	m.G0 = b + 928
	return
g:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	B = *(*float64)(unsafe.Add(a, uint32(d)+56))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = B
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if I != 1 {
		goto m
	}
	if g != 1 {
		goto b
	}
	if base.F64_eq(ac, B) != 0 {
		goto d
	}
b:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aI
n:
	bz = 7
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	z = Fn10049(m, bA, bz)
	a = m.M
	A = f + z
	*(*int64)(unsafe.Add(a, uint32(A))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	V = z + 16
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto o
	}
	X = W
p:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(z)
	C = *(*float64)(unsafe.Add(a, uint32(d)+56))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = C
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J != 1 {
		goto q
	}
	if h != 1 {
		goto c
	}
	if base.F64_eq(ad, C) != 0 {
		goto e
	}
c:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aT
r:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	L = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	Fn9303(m, b+816, b+464, b+448, 132808088)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	Fn9306(m, b+912, b+432, b+416)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bT
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = base.I64_extend_i32_u(s)
	if s == 195 {
		goto s
	}
	if s == 72 {
		goto t
	}
	if s != 67 {
		goto u
	}
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	t = Fn10049(m, bF, 72)
	a = m.M
	u = f + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	Fn10109(m, t, Z, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(t)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	Fn9287(m, b+784, b+288, b+272)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
f:
	bU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bU
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	Fn9894(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto l
j:
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	q = Fn10049(m, bu, 72)
	a = m.M
	r = j + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn10109(m, q, T, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(q)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	as = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn9289(m, b+832, b+128, b+112)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto h
k:
	Fn10017(m, 42, 49992)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	br = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	o = Fn10049(m, br, 72)
	a = m.M
	p = j + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	S = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn10109(m, o, S, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(o)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn9232(m, b+832, b+176, b+160)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		goto h
	}
a:
	return
d:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	bR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bR
	goto n
m:
	U = base.I32_wrap_i64(I)
	if U&-129 != 67 {
		goto v
	}
	if g&127 == 67 {
		goto w
	}
v:
	if U != g {
		goto b
	}
	if g != 4 {
		goto x
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	bx = Fn10146(m, b+592, b+576)
	a = m.M
	if bx == 0 {
		goto d
	}
	goto b
x:
	if base.I32_trunc_sat_f64_u(ac) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
w:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	by = Fn10130(m, b+560, b+544)
	a = m.M
	if by == 0 {
		goto b
	}
	goto d
o:
	X = V
	goto p
e:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aU
	bS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bS
	goto r
q:
	Y = base.I32_wrap_i64(J)
	if Y&-129 != 67 {
		goto y
	}
	if h&127 == 67 {
		goto z
	}
y:
	if Y != h {
		goto c
	}
	if h != 4 {
		goto A
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	bB = Fn10146(m, b+528, b+512)
	a = m.M
	if bB == 0 {
		goto e
	}
	goto c
A:
	if base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(C) {
		goto e
	}
	goto c
z:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	bC = Fn10130(m, b+496, b+480)
	a = m.M
	if bC == 0 {
		goto c
	}
	goto e
t:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	x = Fn10049(m, bK, 72)
	a = m.M
	y = f + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	Fn10109(m, x, ab, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(x)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	bd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	Fn9289(m, b+784, b+336, b+320)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto f
u:
	Fn10017(m, 42, 49992)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	v = Fn10049(m, bH, 72)
	a = m.M
	w = f + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aa
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	Fn10109(m, v, aa, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(v)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	Fn9232(m, b+784, b+384, b+368)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, aG, aH, aI, aJ, x, y, aK, aL, z, A, aM, aN, B, aO, aP int64
	var C, D, aQ, aR, aS, aT, E, F, aU, aV, G, aW, aX, H, I, aY int64
	var aZ, J, K, a0, a1, L, N, a2, a3, a4, a5, O, P, a6, a7, Q int64
	var a8, a9, R, S, ba, bb, T, U, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC int64
	var bD, b, bE, bF, bG, V, W, X, bH, r, bI, bJ, Y, Z, aa, bK int32
	var s, bL, ab, ac, ad, bM, ae, af, ag, bN, bO, ah, ai, aj, bP, t int32
	var bQ, bR, u, bS, ak, p, bT, bU, bV, al, q, am, an, ao, v, bW int32
	var bX, n, ap, aq, bY, bZ, b0, ar, as, at, au, av, b1, aw, ax, b2 int32
	var g, b3, h, ay, az, i, aA, aB, j, k, l, aC, aD, e, b4, d float64
	var b5, b6, b7, f, b8, b9, aE, w, aF, c float64
	o = 0
	bD = m.G0
	b = bD - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	Fn9227(m, b+720, b+528, b+512)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	g = float64(0)
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(b3, g) != 0 {
		c = g
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	y = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	Fn9303(m, b+752, b+496, b+480, 378559351)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	A = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = A
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	Fn8774(m, b+720, b+464, b+448)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto c
	}
	X = base.I32_trunc_sat_f64_s(h)
n:
	B = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(B+-1) {
		goto o
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+752))
	az = float64(0)
	r = base.F64_gt(ay, az) | base.F64_lt(ay, az) ^ 1
d:
	if r == 0 {
		goto p
	}
	if X&1 != 0 {
		c = g
		goto b
	}
p:
	C = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	Fn9303(m, b+720, b+416, b+400, -2091850227)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aT
	E = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	Fn8774(m, b+720, b+384, b+368)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto e
	}
	aa = base.I32_trunc_sat_f64_s(i)
q:
	G = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(G+-1) {
		goto r
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aB = float64(0)
	s = base.F64_gt(aA, aB) | base.F64_lt(aA, aB) ^ 1
f:
	if s == 0 {
		goto s
	}
	if aa&1 != 0 {
		c = g
		goto b
	}
s:
	H = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	Fn8774(m, b+720, b+336, b+320)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto g
	}
	ad = base.I32_trunc_sat_f64_s(j)
t:
	J = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	Fn8774(m, b+624, b+304, b+288)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ag = base.I32_trunc_sat_f64_s(k)
u:
	if ag|ad != 0 {
		c = g
		goto b
	}
	L = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn9303(m, b+720, b+272, b+256, 1217607948)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	O = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Fn8774(m, b+720, b+240, b+224)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aj = base.I32_trunc_sat_f64_s(l)
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(Q+-1) {
		goto w
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aD = float64(0)
	t = base.F64_gt(aC, aD) | base.F64_lt(aC, aD) ^ 1
j:
	if t == 0 {
		goto x
	}
	if aj&1 != 0 {
		c = g
		goto b
	}
x:
	R = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn8774(m, b+720, b+192, b+176)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = float64(1)
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(b4, float64(0)) != 0 {
		c = e
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	U = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bd
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	Fn9303(m, b+736, b+160, b+144, 344506837)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if u == 72 {
		goto y
	}
	if u == 81 {
		goto z
	}
	if u != 0 {
		goto A
	}
	Fn10017(m, 42, 64128)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 768
	return
c:
	if base.F64_lt(h, float64(0)) != 0 {
		goto B
	}
	V = 2147483647
C:
	if base.F64_ne(h, h) != 0 {
		goto D
	}
	W = V
E:
	X = W
	goto n
B:
	V = -2147483648
	goto C
D:
	W = 0
	goto E
o:
	if base.B2i32(B == 0) != 0 {
		r = 1
		goto d
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	bH = Fn10003(m, b+432)
	a = m.M
	r = base.B2i32(bH == 0)
	goto d
e:
	if base.F64_lt(i, float64(0)) != 0 {
		goto F
	}
	Y = 2147483647
G:
	if base.F64_ne(i, i) != 0 {
		goto H
	}
	Z = Y
I:
	aa = Z
	goto q
F:
	Y = -2147483648
	goto G
H:
	Z = 0
	goto I
r:
	if base.B2i32(G == 0) != 0 {
		s = 1
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	bK = Fn10003(m, b+352)
	a = m.M
	s = base.B2i32(bK == 0)
	goto f
g:
	if base.F64_lt(j, float64(0)) != 0 {
		goto J
	}
	ab = 2147483647
K:
	if base.F64_ne(j, j) != 0 {
		goto L
	}
	ac = ab
M:
	ad = ac
	goto t
J:
	ab = -2147483648
	goto K
L:
	ac = 0
	goto M
h:
	if base.F64_lt(k, float64(0)) != 0 {
		goto N
	}
	ae = 2147483647
O:
	if base.F64_ne(k, k) != 0 {
		goto P
	}
	af = ae
Q:
	ag = af
	goto u
N:
	ae = -2147483648
	goto O
P:
	af = 0
	goto Q
i:
	if base.F64_lt(l, float64(0)) != 0 {
		goto R
	}
	ah = 2147483647
S:
	if base.F64_ne(l, l) != 0 {
		goto T
	}
	ai = ah
U:
	aj = ai
	goto v
R:
	ah = -2147483648
	goto S
T:
	ai = 0
	goto U
w:
	if base.B2i32(Q == 0) != 0 {
		t = 1
		goto j
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	bP = Fn10003(m, b+208)
	a = m.M
	t = base.B2i32(bP == 0)
	goto j
A:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn9292(m, b+720, b+32, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c = e
	goto b
z:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bo != 1 {
		goto V
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	f = b6
W:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	q = base.I32_trunc_sat_f64_u(d)
X:
	if base.F64_ne(d, base.F64_convert_i32_u(q)) != 0 {
		c = e
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	an = am + base.I32_trunc_sat_f64_u(b8)
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != -1 {
		av = ao
		goto Y
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	v = b + 112
	bW = 0
	bX = m.G0
	n = bX - 16
	m.G0 = n
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*float64)(unsafe.Add(a, uint32(v)))
	aq = ap + base.I32_trunc_sat_f64_u(b9)
	bY = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY-bZ+ap)))
	if b0&2147483647 == 2147483646 {
		au = bW
		goto Z
	}
	bv = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bw
	ar = Fn9061(m, n)
	a = m.M
	as = 0
	if as < ar {
		goto aa
	}
	at = as
ab:
	au = at
Z:
	m.G0 = n + 16
	av = au
Y:
	if uint32(av) <= uint32(q) {
		c = e
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
ad:
	*(*uint8)(unsafe.Add(a, uint32(am+b1+q)+4)) = uint8(ax)
	c = e
	goto b
y:
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	p = base.I32_trunc_sat_f64_u(d)
ae:
	if 2147483646 < uint32(p) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(p)) != 0 {
		goto m
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	Fn10112(m, base.I32_trunc_sat_f64_u(b5), p, b+48)
	a = m.M
	c = e
	goto b
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto af
	}
	ak = 0
ag:
	p = ak
	goto ae
af:
	ak = -1
	goto ag
m:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	Fn9292(m, b+720, b+96, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c = e
	goto b
V:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if bU != 1 {
		goto ah
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bq
ai:
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	f = b7
	goto W
ah:
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	Fn9062(m, b+720, b+128)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ai
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aj
	}
	al = 0
ak:
	q = al
	goto X
aj:
	al = -1
	goto ak
aa:
	at = ar
	goto ab
ac:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aw = 0
		goto al
	}
	aE = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aE)), f)
	if base.F64_lt(w, float64(0)) != 0 {
		goto am
	}
	aF = w
an:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
al:
	ax = aw
	goto ad
am:
	aF = base.F64_add(w, aE)
	goto an
}
