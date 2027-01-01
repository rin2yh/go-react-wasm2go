package p71

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p70"
	"unsafe"
)

func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, P, Q, f, c, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, g, ac, ad, h, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, i, aq, j, ar, as int32
	var d, at, au, av, aw, k, l, ax, ay, n, o, az, aA, p, q, aB int64
	var aC, r, s, aD, aE, t, u, aF, aG, v, w, aH, aI, x, y, aJ int64
	var aK, z, A, aL, aM, B, C, aN, aO, aP, D, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, E, F, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, G, H, bh, bi, I, bj, bk, bl int64
	var bm, bn, J int64
	var e, bo, bp, K, bq float64
	_, _ = R, S
	L = m.G0
	b = L - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+880)) < 131073 {
		goto e
	}
	Fn1438(m, b+880)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = au
	Fn1263(m, b+864, l1, b+624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	Fn3828(m, b+864, b+608, 86328, 1580048)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+864))
	k = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if k != 1 {
		goto h
	}
	if base.F64_eq(e, float64(3)) != 0 {
		goto f
	}
	if base.F64_eq(e, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(e, float64(27)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(5)) != 0 {
		goto d
	}
c:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn384(m, b+672, l1, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2928
	return
a:
	return
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	Fn410(m, b+672, l1, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	Fn407(m, b+672, l1, b+192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	i = Fn3826(m, b+176, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	if i != 0 {
		goto i
	}
	K = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = K
	if i != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aq + l1
	bq = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bq
	I = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	Fn379(m, b+672, l1, b+144, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	Fn3828(m, b+848, b+320, 86568, 1580192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	Fn393(m, b+672, l1, b+304, b+288)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
l:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	Fn411(m, b+672, l1, b+368)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	Fn410(m, b+672, l1, b+416)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
n:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	Fn3828(m, b+848, b+512, 148144, 1580120)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	ai = Fn3826(m, b+496, b+480)
	a = m.M
	if ai != 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	Fn410(m, b+672, l1, b+464)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	Fn23(m, b+672, l1, b+560)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	h = ad + l1
	bp = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bp
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	Fn393(m, b+672, l1, b+32, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn23(m, b+672, l1, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
d:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	ax = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	n = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	T = Fn3826(m, b+592, b+576)
	a = m.M
	if T != 0 {
		goto o
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	az = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	p = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	U = Fn3826(m, b+544, b+528)
	a = m.M
	if U != 0 {
		goto n
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	r = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	V = Fn3826(m, b+448, b+432)
	a = m.M
	if V != 0 {
		goto m
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	t = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	W = Fn3826(m, b+400, b+384)
	a = m.M
	if W != 0 {
		goto l
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	v = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	X = Fn3826(m, b+352, b+336)
	a = m.M
	if X != 0 {
		goto k
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	x = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	Y = Fn3826(m, b+272, b+256)
	a = m.M
	if Y != 0 {
		goto g
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	z = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	Z = Fn3826(m, b+240, b+224)
	a = m.M
	if Z != 0 {
		goto g
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	B = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	aa = Fn3826(m, b+112, b+96)
	a = m.M
	if aa == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	g = ab + l1
	bo = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bo
	C = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	Fn393(m, b+672, l1, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	f = base.I32_trunc_sat_f64_u(e)
	c = base.I32_wrap_i64(k)
	R = base.B2i32(c != 1)
	if c != 1 {
		goto p
	}
	if f == 3 {
		goto f
	}
p:
	if c != 1 {
		goto q
	}
	if f == 26 {
		goto c
	}
q:
	S = base.B2i32(c != 1)
	if c != 1 {
		goto r
	}
	if f == 27 {
		goto c
	}
r:
	if c != 1 {
		goto d
	}
	if f == 5 {
		goto c
	}
	goto d
i:
	K = float64(0)
	goto j
}
func Fn190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, aa, b, q, z, e, f, g, r, A, ab, ac, ad, ae, c, af int32
	var ag, ah, ai, aj, ak, al, l, n, o, am, an, ao, ap, B, C, aq int32
	var ar, D, s, t, p, E, as, at, F, au, G, av, H, I, h, i int32
	var j, d, J, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var u, v, w, aJ, K, L, x, N, O, aK, y, aL, aM, aN, aO, aP int32
	var P, aQ, aR, aS, aT, Q, R, aU, aV, aW, aX, S, aY, aZ, T, a0 int64
	var a1, a2, a3, a4, U, a5, a6, a7, a8, a9, ba, bb, V, W, X, bc int64
	var bd, be, bf, bg, bh, Y, bi, bj, bk, bl, bm, bn, bo, bp, bq, Z int64
	var br, bs int64
	var bt, bu, bv, bw, bx, by, bz float64
	_, _, _, _ = ar, as, aA, aC
	k = 0
	aa = m.G0
	b = aa - 6688
	m.G0 = b
	q = 33030144
	z = -1
	e = k
	f = k
	g = k
	r = k
	A = k
k:
	if z == 1 {
		h = e
		i = f
		j = g
		d = r
		J = A
		goto c
	}
	if uint32(q) <= uint32(b+432) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+432)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = r
	Fn1438(m, b+432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ad
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ae + l1
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = 4681196044023758848
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	Fn3745(m, l1)
	a = m.M
	if uint32(q) <= uint32(b+2544) {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+2544)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	Fn1438(m, b+2544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	aQ = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	Fn3828(m, b+2528, b+240, 84560, 1416824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	Fn3828(m, b+2512, b+224, 84576, 1416896)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Q
	R = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	Fn2475(m, b+2480, b+208, b+192, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	Fn897(m, b+344, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	bt = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bt
	l = b + 408
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	n = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	o = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn3828(m, b+328, b+160, 85736, 1417832)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+328))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	bv = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bu
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	bw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bw
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	Fn3716(m, 42, 85048)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 6688
	return
m:
	br = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
n:
	if Y == 0 {
		goto o
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto b
a:
	aJ = int32(m.ExcTag)
	bo = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aJ == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if J != 0 {
		goto r
	}
	if uint32(q) <= uint32(b+4624) {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+4624)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	Fn1438(m, b+4624)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	Fn898(m, b+4608, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = U
	bx = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bx
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	Fn1235(m, b+296, l1, b+112, b+96, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aB + -1
	ba = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 2
s:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(i))) = X
	by = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = by
	if X != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	Fn3716(m, 42, 85048)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn1570(m, b+312, b+144, 85736, b+128, 1417904, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	if B < aq {
		G = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	ar = 0
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	if D <= s {
		E = s
		goto u
	}
	t = s
v:
	if t != 0 {
		goto w
	}
	p = 8
x:
	if p < D {
		t = p
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = p
	E = p
u:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	F = Fn1434(m, at, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = F
	if F != 0 {
		goto y
	}
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	H = av + G*164 + -164
	I = b + 260
	if I == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	h = n
	i = l
	j = o
	d = c
	J = 0
	goto c
y:
	au = *(*int32)(unsafe.Add(a, _consts[21]))
	G = au
	goto h
w:
	p = t << 1
	goto x
z:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aD + -1
	V = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	Fn1570(m, b+264, b+64, 85736, b+48, 1417976, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if aG != 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	Fn3714(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
A:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+380))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aI != 2 {
		goto n
	}
	if Y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	bi = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	u = b + 32
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto i
	}
	if v&2147483519 == 67 {
		goto i
	}
	bz = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != 0) != 0 {
		w = u
		goto B
	}
i:
	w = b + 16
B:
	bm = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto b
p:
	K = int32(bo)
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	x = *(*int32)(unsafe.Add(a, uint32(K)))
	N = b + 260
	O = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if O == 0 {
		goto j
	}
	if N == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if aK == N {
		goto C
	}
	y = 0
D:
	if y != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		aM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		z = y
		e = aN
		f = aO
		g = aM
		r = aL
		A = L
		goto k
	}
	Fn21(m, x, L)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	y = O
	goto D
o:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
}
func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, aj, c, ak, al, am, y, z, A, an, ao, ap, aq int32
	var ar, as, B, at, C, D, E, au, F, G, av, aw, ax, j, k, ay int32
	var n, H int32
	var d, az, aA, aB, o, aC, aD, aE, aF, aG, aH, aI, aJ, aK, I, aL int64
	var aM, aN, aO, aP, J, K, aQ, aR, L, N, aS, aT, O, P, e, Q int64
	var R, aU, aV, aW, aX, aY, aZ, a0, a1, S, a2, T, a3, a4, a5, a6 int64
	var a7, a8, p, a9, ba, U, q, r, l, bb, s, bc, bd, be, bf, V int64
	var g, h, W, t, X, bg, bh, bi, Y, i, Z, u, aa, bj, f, ab float64
	var v, ac, bk, ad, ae, af, w, x, bl float64
	ag = m.G0
	b = ag - 2560
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+480)) < 131073 {
		goto d
	}
	Fn1438(m, b+480)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aj + l1
	g = base.F64_convert_i32_u(l1)
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+472)))
	o = aB
e:
	if base.I32_wrap_i64(o) != 9 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	Fn2007(m, b+448, b+320)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aI == 1 {
		y = b + 448
		goto i
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	Fn1534(m, b+2544, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = b + 2544
i:
	h = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
k:
	if A&32768 == 0 {
		goto l
	}
	bg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bg
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	Fn260(m, b+2544, l1, b+288, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2560
	return
a:
	return
c:
	Fn3745(m, l1)
	a = m.M
	goto b
m:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	w = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	x = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(j) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = w
	if k != 1 {
		goto n
	}
	n = base.B2i32(j&255 != 1) | base.F64_ne(x, w)
f:
	if n != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = uint8(H)
	bl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = bl
	if uint32(H) < 3 {
		goto b
	}
	goto c
g:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	Fn3828(m, b+2544, b+336, 48512, 1534688)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	goto h
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto o
	}
	W = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), W)), h)
	if base.F64_lt(t, float64(0)) != 0 {
		goto p
	}
	X = t
q:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
o:
	A = z
	goto k
p:
	X = base.F64_add(t, W)
	goto q
l:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	Fn3828(m, b+2544, b+256, 146928, 1534760)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	Fn3828(m, b+2544, b+240, 5712, 1534832)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l2))) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn240(m, b+2544, l1, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	bh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bh
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	bi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bi
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	Fn467(m, b+2544, l1, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn3828(m, b+2544, b+96, 122232, 1573280)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	T = 37
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = g
	Y = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = Y
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(B) & 255
	if S == 1 {
		C = b + 448
		goto r
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	Fn1534(m, b+2544, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = b + 2544
r:
	i = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
t:
	if B&255 == 1 {
		f = Y
		goto u
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn1534(m, b+2528, b+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	f = bj
u:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
w:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if av != 1 {
		goto x
	}
	bk = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_eq(bk, base.F64_convert_i32_s(G&E)) != 0 {
		goto y
	}
x:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	Fn242(m, b+2544, l1, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
y:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+400))
	p = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if p != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto A
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = ad
	if 3 <= uint32(base.I32_wrap_i64(p)) {
		goto c
	}
	goto b
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		D = 0
		goto B
	}
	Z = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), Z)), i)
	if base.F64_lt(u, float64(0)) != 0 {
		goto C
	}
	aa = u
D:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
B:
	E = D
	goto t
C:
	aa = base.F64_add(u, Z)
	goto D
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		F = 0
		goto E
	}
	ab = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ab)), f)
	if base.F64_lt(v, float64(0)) != 0 {
		goto F
	}
	ac = v
G:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
E:
	G = F
	goto w
F:
	ac = base.F64_add(v, ab)
	goto G
A:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn3828(m, b+2544, b+32, 148128, 1573352)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	q = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	ae = *(*float64)(unsafe.Add(a, uint32(b)+464))
	r = q & 4294967295
	if r != 7 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto I
	}
H:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = ae
	if 3 <= uint32(base.I32_wrap_i64(r)) {
		goto c
	}
	goto b
I:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(l)
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	af = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	s = l & 4294967295
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto J
	}
	Fn3745(m, l1)
	a = m.M
J:
	if s != 7 {
		o = s
		goto e
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		o = s
		goto e
	}
	goto m
n:
	if k&127 != 67 {
		goto K
	}
	if j&127 == 67 {
		bc = *(*int64)(unsafe.Add(a, uint32(b)+2536))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
		bd = *(*int64)(unsafe.Add(a, uint32(b)+2528))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
		be = *(*int64)(unsafe.Add(a, uint32(b)+2544))
		*(*int64)(unsafe.Add(a, uint32(b))) = be
		bf = *(*int64)(unsafe.Add(a, uint32(b)+2552))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
		ay = Fn3809(m, b+16, b)
		a = m.M
		n = base.B2i32(ay == 0)
		goto f
	}
K:
	if k != j&255 {
		goto b
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(w))
	goto f
}
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var J, b, K, L, h, e, N, O, P, Q, R, S, T, i, c, U int32
	var V, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao int32
	var f, k, ap, aq, ar, as, at, l, n, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, g, o, aE, aF, aG, aH, aI, p, aJ, aK, q, aL, aM int64
	var aN, aO, r, aP, s, t, u, v, aQ, aR, d, w, x, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, y, z, A, B, a4, a5, C int64
	var D, a6, a7, a8, a9, ba, bb, E int64
	var bc, bd, be, bf, bg, bh, F, G, H, I, bi, bj float64
	J = m.G0
	b = J - 4880
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+752)) < 131073 {
		goto d
	}
	Fn1438(m, b+752)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	e = h + l1
	bc = *(*float64)(unsafe.Add(a, uint32(e)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bc
	k = int64(*(*uint8)(unsafe.Add(a, uint32(e)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	ap = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	Fn3828(m, b+720, b+496, 85752, 1397096)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if O != 7 {
		goto b
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	if P != 1 {
		goto b
	}
	be = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if base.F64_ne(be, float64(0)) != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	Fn3828(m, b+704, b+480, 84560, 1397168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	Fn3828(m, b+688, b+464, 84576, 1397240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	n = 4685736477290659840
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	Fn2475(m, b+2832, b+448, b+432, b+416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	Fn292(m, b+2832, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	az = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	i = 7
	Fn1522(m, b+2832, i)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	bg = *(*float64)(unsafe.Add(a, uint32(b)+720))
	c = h + base.I32_trunc_sat_f64_u(bg)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(i)
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aD)
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(V)
	W = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(W)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4611686018427387904
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	bh = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bh
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	if j != 0 {
		goto i
	}
	X = Fn3796(m, 189216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(X)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	Fn2031(m, b+2832, b+400, 1072232, b+384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn297(m, b+2832, l1, b+368)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(p+-1) {
		goto k
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4611686018427387904
	if 33030144 <= uint32(b+2832) {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+2832)) < 131073 {
		goto g
	}
	Fn1438(m, b+2832)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn892(m, b+2816, l1, b+160, b+144, b+128, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	Fn471(m, l5, l1, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if al != 7 {
		goto l
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto h
	}
l:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	z = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = z
	A = 4685747472406937600
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn594(m, b+2832, l1, b+80, b+64, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	D = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn300(m, b+2832, l1, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto m
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
n:
	m.G0 = b + 4880
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto j
e:
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(q+-1) {
		goto o
	}
	H = *(*float64)(unsafe.Add(a, uint32(l5)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto c
	}
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	w = 4685743898994147328
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	Fn1520(m, b+640, b+320, b+304, b+288, b+272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	Fn3714(m, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if p == 0 {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	aa = Fn3702(m, b+352)
	a = m.M
	if aa == 0 {
		goto f
	}
	goto e
c:
	aN = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	Fn3828(m, b+2832, b+240, 84560, 1397312)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bi
	r = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	Fn3828(m, b+2832, b+224, 84576, 1397384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	u = 4685745823139495936
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	Fn2475(m, b+2832, b+208, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
o:
	if q == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	ab = Fn3702(m, b+336)
	a = m.M
	if ab != 0 {
		goto p
	}
	goto c
m:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto n
}
func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, d, K, L, N, O, P, Q, e, f, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac int32
	var c, g, h, ad, ae, af, ag, ah, ai, aj, ak, i, j, al, am, an int64
	var ao, k, l, ap, aq, n, o, ar, as, at, au, av, aw, ax, ay, p int64
	var q, az, aA, aB, aC, aD, aE, r, s, aF, aG, aH, aI, aJ, aK, t int64
	var u, v, w, aL, aM, x, y, z, A, aN, aO, B, aP, aQ, aR, aS int64
	var C int64
	var D, aT, aU, E, F, aV, aW, aX, aY, aZ, a0, a1, a2 float64
	G = m.G0
	b = G - 2768
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+688)) < 131073 {
		goto d
	}
	Fn1438(m, b+688)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	c = 0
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
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	d = J + l1
	D = *(*float64)(unsafe.Add(a, uint32(d)+504))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = D
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h
	if g != h {
		goto g
	}
	if base.F64_lt(D, float64(0)) != 0 {
		goto e
	}
h:
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	aT = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	aU = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aU
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	Fn2482(m, b+480, b+384, b+368)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = *(*int64)(unsafe.Add(a, uint32(b)+488))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if o != 1 {
		goto i
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(E, F) != 0 {
		goto b
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	aV = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	aW = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aW
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn2482(m, b+576, b+240, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if W == 0 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn1570(m, b+2752, b+208, 91560, b+192, 1531592, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aX
	aY = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aY
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	Fn2477(m, b+2752, b+176, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	Fn2477(m, b+2752, b+128, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+504))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = a1
	if B != 1 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aQ
f:
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+512)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(d)+504)) = base.F64_add(a2, float64(-1))
l:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2768
	return
a:
	return
j:
	Fn3716(m, 42, 85048)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	Fn3828(m, b+672, b+64, 84560, 1531304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn3828(m, b+656, b+48, 84576, 1531376)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 4686511632988241920
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	Fn2475(m, b+2752, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
g:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	K = Fn3822(m, b+416, b+400)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 1 {
		goto h
	}
	goto e
b:
	av = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	Fn3828(m, b+624, b+320, 84560, 1531448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn3828(m, b+608, b+304, 84576, 1531520)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 4686512457621962752
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	Fn2475(m, b+2752, b+288, b+272, b+256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
i:
	e = base.I32_wrap_i64(n)
	f = base.I32_wrap_i64(o)
	if f&-129 != 67 {
		goto m
	}
	if e&-129 == 67 {
		goto n
	}
m:
	if f != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(F) {
		goto b
	}
	goto c
n:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	R = Fn3809(m, b+352, b+336)
	a = m.M
	if R != 0 {
		goto c
	}
	goto b
k:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	Fn1525(m, b+2736, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var L, b, N, O, P, Q, c, R, q, S, T, r, s, U, f, V int32
	var W, X, Y, Z, aa, ab, ac, ad, h, ae, af, ag, ah, i, ai, aj int32
	var ak, al, am, t, u, v, w, an, ao, ap int32
	var g, aq, ar, x, as, at, j, au, av, y, aw, ax, ay, az, z, A int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, k, a4 int64
	var a5, a6, a7, a8, B, C, a9, ba, bb, bc, bd, D, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, l, E, F, bt, n, G, e, H, o, I, d, J, p, K, bu float64
	L = m.G0
	b = L - 4720
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+624)) < 131073 {
		goto e
	}
	Fn1438(m, b+624)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	Fn394(m, b+2672, l1, b+512)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Q + l1
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = -4616189618054758400
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_trunc_sat_f64_u(bs)
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if x != 7 {
		goto j
	}
	if q == 0 {
		F = float64(0)
		goto k
	}
j:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	Fn3828(m, b+2672, b+496, 86568, 1573712)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	Fn3828(m, b+608, b+480, 86568, 1573784)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	E = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if j != 1 {
		goto l
	}
	f = base.B2i32(y != 1) | base.F64_ne(l, E)
b:
	F = base.F64_convert_i32_u(f)
k:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = F
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W == 0 {
		goto m
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	Fn1570(m, b+2672, b+432, 146216, b+416, 1573856, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	Fn1188(m, b+2672, l1, b+400, b+384, b+368, b+352)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	Fn1397(m, b+2672, l1, b+336, b+320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2672) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+2672)) < 131073 {
		goto f
	}
	Fn1438(m, b+2672)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(ad)
	bt = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = 0
	if x != 7 {
		goto n
	}
	if q == 0 {
		goto g
	}
n:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto o
	}
	G = float64(0)
	if base.F64_gt(n, G)|base.F64_lt(n, G) != 1 {
		goto c
	}
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = e
	k = base.I64_extend_i32_u(i) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	if 1 < uint32((i+-1)&255) {
		goto p
	}
	H = float64(0)
	if base.F64_gt(e, H)|base.F64_lt(e, H) == 1 {
		goto h
	}
	o = e
q:
	I = float64(0)
	if base.F64_gt(o, I)|base.F64_lt(o, I) == 1 {
		goto i
	}
d:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	C = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn1788(m, b+592, b+144, b+128, -1554927784)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bb == 1 {
		t = b + 592
		goto r
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	Fn1534(m, b+528, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = b + 528
r:
	d = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
t:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	w = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(v | w)
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn1570(m, b+2672, b+96, 48512, b+80, 1579112, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	Fn413(m, b+2672, l1, b+64, b+48, b+32, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn3828(m, b+2672, b, 145080, 1579328)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	br = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*float64)(unsafe.Add(a, uint32(l0))) = bu
u:
	m.G0 = b + 4720
	return
a:
	return
l:
	r = base.I32_wrap_i64(y)
	s = base.I32_wrap_i64(j)
	if s&-129 != 67 {
		goto v
	}
	if r&-129 == 67 {
		aw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+2672))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(b)+616))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
		U = Fn3809(m, b+464, b+448)
		a = m.M
		f = base.B2i32(U == 0)
		goto b
	}
v:
	if s != r {
		f = 1
		goto b
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(E))
	goto b
m:
	Fn3716(m, 42, 85048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	Fn412(m, b+2672, l1, b+288, b+272, b+256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	Fn1145(m, l0, l1, b+240, b+224, b+208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
o:
	if h&255 == 0 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	ae = Fn3702(m, b+304)
	a = m.M
	if ae != 0 {
		goto g
	}
	goto c
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	Fn388(m, b+2672, l1, b+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	aj = Fn3702(m, b+176)
	a = m.M
	if aj == 0 {
		goto d
	}
	goto i
h:
	o = base.F64_convert_i32_u(base.B2i32(ac != 1) | base.F64_ne(bt, float64(0)))
	goto q
p:
	if i&255 == 0 {
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	ai = Fn3702(m, b+192)
	a = m.M
	if ai == 0 {
		goto w
	}
	goto h
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		u = 0
		goto x
	}
	J = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), J)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	K = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
x:
	v = u
	goto t
y:
	K = base.F64_add(p, J)
	goto z
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, b, am, an, s, d, t, ao, u, v, ap, w, x, aq, ar, as int32
	var at, au, av, y, aw, z, ax, ay, az, aA, aB, A, B, n, j, aC int32
	var aD, aE, aF, i, aG, C, k, D, aH, E, aI, F, aJ, G, aK int32
	var e, H, aL, aM, aN, aO, aP, aQ, aR, I, J, K, aS, aT, L, N int64
	var aU, aV, O, f, aW, aX, aY, o, aZ, a0, a1, a2, a3, p, a4, a5 int64
	var a6, P, a7, a8, Q, a9, ba, bb, bc, bd, R, S, T, U, V, be int64
	var W, bf, bg, X, c, bh, bi, bj, Y int64
	var Z, aa, bk, g, ab, q, ac, bl, h, ad, r, ae, bm, l, af, ag float64
	var ah, ai, aj, ak, bn, bo float64
	al = m.G0
	b = al - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+784)) < 131073 {
		goto f
	}
	Fn1438(m, b+784)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	d = s + l1
	Z = *(*float64)(unsafe.Add(a, uint32(d)+4056))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = Z
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4080)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = base.I64_extend_i32_u(t) & 255
	if H == 1 {
		g = Z
		goto i
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	Fn1534(m, b+656, b+432)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+656))
	g = bk
i:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	if t&255 == 1 {
		h = aa
		goto l
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	Fn1534(m, b+640, b+416)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+640))
	h = bl
l:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))))
	if aq != 1 {
		goto b
	}
	bm = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if base.F64_ne(bm, base.F64_convert_i32_s(x&v)) != 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	Fn3828(m, b+720, b+400, 86328, 1160144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aR
	I = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	if I != 1 {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_ne(l, float64(3))&base.F64_ne(l, float64(1))&base.F64_ne(l, float64(0))&base.F64_ne(l, float64(11)) == 0 {
		goto g
	}
o:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	K = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	as = Fn3826(m, b+384, b+368)
	a = m.M
	if as != 0 {
		goto g
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	N = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	at = Fn3826(m, b+352, b+336)
	a = m.M
	if at == 0 {
		goto b
	}
g:
	af = base.F64_convert_i32_u(l1)
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[53]))
	y = Fn3696(m, au, 6)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + aw
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(z))) = av + 211
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(y)
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	Fn66(m, b+656, b+320, l1, b+304, b+288, b+272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	if 1 < uint64(o+-1) {
		goto p
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto c
	}
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = af
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a2
	ai = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	if p != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto r
	}
q:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn2494(m, b+560, b+240, b+224)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(P+-1) {
		goto s
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto d
	}
b:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2832
	return
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		u = 0
		goto t
	}
	ab = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto u
	}
	ac = q
v:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
t:
	v = u
	goto k
u:
	ac = base.F64_add(q, ab)
	goto v
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		w = 0
		goto w
	}
	ad = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ad)), h)
	if base.F64_lt(r, float64(0)) != 0 {
		goto x
	}
	ae = r
y:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
w:
	x = w
	goto n
x:
	ae = base.F64_add(r, ad)
	goto y
c:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4684288970232692736
	goto h
p:
	if o == 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	ay = Fn3702(m, b+256)
	a = m.M
	if ay != 0 {
		goto h
	}
	goto c
e:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	E = 0
	aI = *(*int32)(unsafe.Add(a, _consts[53]))
	F = Fn3696(m, E, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + aJ
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G))) = aI + 876
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(F)
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn467(m, b+656, l1, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
r:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[57]))))
	n = A * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	if uint32(aC) <= uint32(j) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58]))) = j + B
	aD = *(*int32)(unsafe.Add(a, _consts[60]))
	aE = 72
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(j)>>4)))) = uint8(aE)
	i = j
A:
	aG = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	k = C + i
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	D = i + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, C+D, int32(0), int32(32))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn3790(m, i, 0, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+i))) = 1
	R = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(i)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	Fn2106(m, b+656, b+144, b+128, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+656))
	W = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = bo
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto e
	}
	Fn3745(m, l1)
	a = m.M
	goto e
d:
	bn = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = af
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn2503(m, b+656, b+192, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
s:
	if P == 0 {
		goto d
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	aA = Fn3702(m, b+208)
	a = m.M
	if aA != 0 {
		goto b
	}
	goto d
z:
	aF = Fn3718(m, B, 72)
	a = m.M
	i = aF
	goto A
}
func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, n, s, t, o, h, X, Y, Z, aa, e, ab, i int32
	var u, v, ac, w, ad, x, y, ae, j, af, p, q, k, ag, ah, ai int32
	var aj, ak, al, z, f, am, an, ao, A, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, B, az, aA, C, aB, D, aC, aD, aE int32
	var c, E, F, G, aF, aG, H, aH, aI, I, J, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, K, r, a0 int64
	var L, a1, a2, N, O, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, l, P, bw, bx, by, bz, bA, bB, bC, Q int64
	var bD, bE, R, d, S, bF, bG, T, bH, bI, bJ float64
	U = m.G0
	b = U - 2656
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+576)) < 131073 {
		goto g
	}
	Fn1438(m, b+576)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	c = 0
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[57]))))
	o = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	if uint32(X) <= uint32(h) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))) = h + t
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	Z = 37
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(h)>>4)))) = uint8(Z)
	e = h
o:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab+e))) = l1
	i = e + 32
	u = 0
p:
	v = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	w = ac + i
	*(*uint8)(unsafe.Add(a, uint32(w+-16))) = uint8(v)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(w+-24))) = E
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ad + i
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(x+-8))) = E
	y = u + 2
	if 2 != y {
		i = i + 32
		u = y
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae+e)+4)) = 2
	j = n + e
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bD
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto q
	}
	Fn3745(m, e)
	a = m.M
q:
	bE = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = bE
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto r
	}
	Fn3745(m, e)
	a = m.M
r:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	Fn3828(m, b+2640, b+416, 148200, 1244960)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	R = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = R
	p = base.I32_trunc_sat_f64_u(R)
	q = base.I32_wrap_i64(H)
	if q != 7 {
		goto s
	}
	if p == 0 {
		goto d
	}
s:
	k = n + p
	d = float64(0)
t:
	if q == 72 {
		goto u
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	Fn2476(m, b+2640, b+400)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = S
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = J
	if I != J {
		goto v
	}
	if base.F64_lt(d, S) != 0 {
		goto h
	}
d:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn3828(m, b+2640, b+80, 94944, 1245320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if bs != 1 {
		goto w
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.F64_eq(bI, float64(3)) != 0 {
		goto i
	}
w:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	Fn3828(m, b+528, b+64, 148328, 1245392)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	l = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	if base.I32_wrap_i64(l) != 7 {
		goto x
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	B = base.I32_trunc_sat_f64_u(bJ)
	if B == 0 {
		goto j
	}
	if l != 7 {
		goto b
	}
	if B != 0 {
		goto b
	}
y:
	Fn3716(m, 42, 87936)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	aa = Fn3718(m, t, 37)
	a = m.M
	e = aa
	goto o
k:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = T
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn3828(m, b+2640, b+240, 134296, 1245032)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bH
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	Fn3828(m, b+496, b+224, 86568, 1245104)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bb
	Fn3828(m, b+480, b+208, 148224, 1245176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn3828(m, b+464, b+192, 148304, 1245248)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	Fn521(m, b+448, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	bo = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	Fn3655(m, b+2640, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto t
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	if base.I32_wrap_i64(r) != 0 {
		N = r
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(p)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	Fn2168(m, b+512, b+256, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	N = a2
z:
	bG = *(*float64)(unsafe.Add(a, uint32(b)+512))
	O = N
	T = bG
	goto k
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = K
	goto c
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	O = aZ
	T = bF
	goto k
u:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(d, base.F64_convert_i32_u(al)) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(d)
A:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(am) <= uint32(f) {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(an) <= uint32(f) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+ao+f<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = g
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = d
	if q&-129 != 67 {
		goto C
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	Fn1690(m, b+2640, b+320, b+304)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	ah = Fn3822(m, b+384, b+368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto d
	}
	goto h
C:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	Fn2482(m, b+2640, b+352, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto D
	}
	z = 0
E:
	f = z
	goto A
D:
	z = -1
	goto E
m:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	Fn2482(m, b+2640, b+288, b+272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
B:
	if g&4398046511104 != 0 {
		A = b + 2640
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
i:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2656
	return
j:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn522(m, b+2640, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
b:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[53]))
	C = Fn3696(m, az, 6)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + aB
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1003
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(C)
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	Fn2502(m, b+2640, b+48, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
x:
	if l == 0 {
		goto y
	}
	goto b
	goto b
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, O, d, P, Q, R, g int32
	var S, T, h, U, V, W, X, i, Y, Z, aa, ab, e, ac int32
	var c, ad, ae, j, af, ag, ah, ai, aj, ak, al, am, an, ao, k, ap int64
	var aq, ar, as, at, l, au, av, aw, n, ax, ay, az, aA, o, p, aB int64
	var aC, aD, aE, aF, aG, q, r, aH, aI, s, aJ, t, u, aK, aL, aM int64
	var aN, aO, aP, v, aQ, aR, w, f, x, aS, aT, aU, aV, aW, aX, aY int64
	var y, aZ, a0, z, a1, a2, A, a3, a4, B, a5, a6, a7, a8, a9, ba int64
	var bb, bc int64
	var bd, be, bf, bg, C, D, bh, bi, bj, bk, bl float64
	E = m.G0
	b = E - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+672)) < 131073 {
		goto f
	}
	Fn1438(m, b+672)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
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
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	Fn3828(m, b+656, b+400, 368, 1299464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto j
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto b
	}
j:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	Fn3828(m, b+640, b+384, 368, 1299536)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	J = Fn3808(m, b+368, 161216, 4)
	a = m.M
	if J != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn3828(m, b+528, b+352, 368, 1299608)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	e = b + 640
g:
	bb = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 2720
	return
a:
	return
k:
	Fn3716(m, 42, 85048)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	Fn3828(m, b+528, b+336, 173456, 1299680)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	if base.I32_wrap_i64(k) != 7 {
		goto l
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto m
	}
l:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn3828(m, b+528, b+320, 173456, 1299752)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = at
	e = b + 640
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	d = O + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2768)))
	bf = *(*float64)(unsafe.Add(a, uint32(d)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	Fn3828(m, b+624, b+304, 173472, 1299824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2784)))
	bg = *(*float64)(unsafe.Add(a, uint32(d)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	if n != 1 {
		goto n
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
o:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	C = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = base.F64_add(C, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = D
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2784)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(d)+2776)) = D
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g < 6 {
		goto c
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	o = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	Fn1776(m, b+528, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
p:
	q = 4684781001686122496
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn1721(m, b+528, b+240, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	h = base.I32_wrap_i64(s)
	if h < 6 {
		goto d
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bi) == 0) != 0 {
		goto d
	}
	if h|128 == 195 {
		goto d
	}
	t = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Fn1776(m, b+528, b+208, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
q:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	w = 4685201290005839872
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1721(m, b+608, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = C
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	x = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	Fn1878(m, b+576, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aT != 1 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aU != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	bj = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(bj, bk)
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a2
i:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	B = 4684781001686122496
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1721(m, l2, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto k
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn1570(m, b+528, b+16, 173456, b, 1299896, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	e = b + 656
	goto g
n:
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn1525(m, b+528, b+288)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
c:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aG
	goto p
d:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	goto q
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn1985(m, b+560, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if i < 6 {
		goto e
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bl) == 0) != 0 {
		goto e
	}
	if i|128 == 195 {
		goto e
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	z = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn1776(m, b+544, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, ai, b, E, o, p, q, r, F, aj, ak, al, k, h, s, n int32
	var t, G, u, am, H, I, an, ao, J, v, w, l, K, ap, aq, L int32
	var ar, N, as, O, P, d, e, c, f, Q, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, R, S, aD, aE, aF, x, y, z, aG, T, U, A int32
	var V, W, aH, B, aI, aJ, aK, aL, aM int32
	var C, D, aN, g, aO, X, Y, aP, aQ, aR, Z, aS, aT, aU float64
	var i, aa, ab, aV, aW, ac, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, ad, ae int64
	var bl, bm, bn, bo, bp, bq, br, af, bs, bt, bu, ag, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, ah, bE, bF int64
	_, _, _, _ = ao, ap, ay, aB
	j = 0
	ai = m.G0
	b = ai - 2544
	m.G0 = b
	E = -1
	C = float64(0)
	o = j
	p = j
	q = j
	r = j
	F = j
j:
	if E == 1 {
		g = C
		d = o
		e = p
		c = q
		f = r
		Q = F
		goto c
	}
	if 33030144 <= uint32(b+464) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+464)) < 131073 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = r
	Fn1438(m, b+464)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = al
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	aa = 37
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	h = k + l1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(s)
	n = k + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+144)))
	D = *(*float64)(unsafe.Add(a, uint32(n)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	aN = *(*float64)(unsafe.Add(a, uint32(h)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(n)+136)) = aN
	u = b + 456
	if uint32(G) < 3 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = k
	Fn3745(m, s)
	a = m.M
k:
	am = 0
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = I
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = am
	an = *(*int32)(unsafe.Add(a, _consts[22]))
	if H < an {
		N = I
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = k
	ao = 0
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	if J <= v {
		K = v
		goto l
	}
	w = v
m:
	if w != 0 {
		goto n
	}
	l = 8
o:
	if l < J {
		w = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = l
	K = l
l:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	L = Fn1434(m, aq, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = L
	if L != 0 {
		goto p
	}
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2544
	return
q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	if ag == 0 {
		goto s
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
a:
	aG = int32(m.ExcTag)
	bB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aG == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
c:
	if Q != 0 {
		goto v
	}
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ab
	aO = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aO
	if ab != 6 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	Fn1938(m, b+360, b+192)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if 1 < uint64(ac+-1) {
		goto x
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+360))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto f
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	Fn1958(m, b+328, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+336))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+328))
	Z = aR
	af = br
y:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = Z
z:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aC + -1
	aS = *(*float64)(unsafe.Add(a, uint32(b)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = aS
	bs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 2
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = f + R
	*(*uint8)(unsafe.Add(a, uint32(S)+144)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(S)+136)) = g
	if uint32(d&255) < 3 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	Fn3745(m, R)
	a = m.M
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if aD != 1 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	Fn3714(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	O = as + N*164 + -164
	P = b + 292
	if P == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	g = D
	d = t
	e = u
	c = h
	f = k
	Q = 0
	goto c
p:
	ar = *(*int32)(unsafe.Add(a, _consts[21]))
	N = ar
	goto e
n:
	l = w << 1
	goto o
D:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = az + -1
	ad = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 1
	goto A
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	Fn3828(m, b+376, b+272, 26592, 1672136)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	Fn2480(m, b+312, b+256, b+240, b+224, b+208)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = aQ
	bk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	goto z
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	Fn3828(m, b+392, b+160, 26592, 1133864)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn2480(m, b+344, b+144, b+128, b+112, b+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+344))
	Z = aP
	af = a9
	goto y
x:
	if ac == 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	at = Fn3702(m, b+176)
	a = m.M
	if at == 0 {
		goto g
	}
	goto f
C:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+428))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aF != 2 {
		goto r
	}
	if ag == 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2519)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2532)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = f
	bv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	x = b + 32
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto h
	}
	if y&2147483519 == 67 {
		goto h
	}
	aT = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aT) != 0) != 0 {
		z = x
		goto E
	}
h:
	z = b + 16
E:
	bz = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	goto b
t:
	T = int32(bB)
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	A = *(*int32)(unsafe.Add(a, uint32(T)))
	V = b + 292
	W = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if W == 0 {
		goto i
	}
	if V == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if aH == V {
		goto F
	}
	B = 0
G:
	if B != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(b)+2540))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+2536))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+2532))
		aU = *(*float64)(unsafe.Add(a, uint32(b)+2520))
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2519)))
		E = B
		C = aU
		o = aL
		p = aK
		q = aJ
		r = aI
		F = U
		goto j
	}
	Fn21(m, A, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	B = W
	goto G
s:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto b
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, ag, b, E, v, o, w, F, ah, ai, aj, d, j, ak, p, k int32
	var G, al, am, an, ao, H, I, ap, aq, J, x, y, l, K, ar, as int32
	var L, at, N, au, O, P, e, g, c, z, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, Q, R, A, S, T, aI, B, aJ, aK int32
	var aL, aM, aN int32
	var C, aO, h, D, U, aP, f, aQ, aR, aS, aT, aU, aV, aW float64
	var i, V, aX, W, aY, aZ, a0, a1, X, Y, Z, a2, a3, aa, ab, a4 int64
	var a5, a6, a7, ac, q, a8, a9, ba, bb, bc, bd, r, be, bf, bg, s int64
	var bh, bi, t, ad, bj, u, ae, bk, bl, bm, bn, bo, bp, af int64
	_, _, _, _, _ = ao, aq, ar, ay, aA
	n = 0
	ag = m.G0
	b = ag - 2736
	m.G0 = b
	E = -1
	v = n
	o = n
	w = n
	C = float64(0)
	F = n
i:
	if E == 1 {
		e = v
		g = o
		c = w
		f = C
		z = F
		goto d
	}
	if 33030144 <= uint32(b+640) {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+640)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = C
	Fn1438(m, b+640)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	d = aj + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = o
	j = b + 632
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = d
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	Fn3828(m, b+608, b+296, 208048, 1497752)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	D = *(*float64)(unsafe.Add(a, uint32(d)+136))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2696)) = D
	k = b + 600
	U = *(*float64)(unsafe.Add(a, uint32(b)+608))
	W = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if W != 1 {
		goto j
	}
	if p != 1 {
		goto b
	}
	if base.F64_eq(U, D) != 0 {
		goto c
	}
b:
	ao = 0
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = I
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	if H < ap {
		N = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = h
	aq = 0
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	if J <= x {
		K = x
		goto k
	}
	y = x
l:
	if y != 0 {
		goto m
	}
	l = 8
n:
	if l < J {
		y = l
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = l
	K = l
k:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	L = Fn1434(m, as, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = L
	if L != 0 {
		goto o
	}
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
r:
	m.G0 = b + 2736
	return
a:
	aH = int32(m.ExcTag)
	bn = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aH == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
d:
	if z != 0 {
		goto u
	}
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = f
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn710(m, b+496, b+216, b+200)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a7
	aw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aw != 7 {
		goto v
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto w
	}
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = c
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	aR = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = f
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	Fn2475(m, b+464, b+184, b+168, b+152)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
w:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = az + -1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = c
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bd
	aS = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aS
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = f
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Fn2486(m, b+416, b+136, b+120)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = c
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = f
	aT = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aT
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = f
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2486(m, b+384, b+104, b+88)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = c
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	aU = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn2486(m, b+352, b+72, b+56)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = c
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	aV = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn2486(m, b+320, b+40, b+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if z == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = f
	bl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn3714(m, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto g
c:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = h
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	aP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aP
	if X != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = h
	Fn3716(m, 42, 85048)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
j:
	G = base.I32_wrap_i64(W)
	if G&-129 != 67 {
		goto z
	}
	if p&127 == 67 {
		goto A
	}
z:
	if G != p {
		goto b
	}
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(D) {
		goto c
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = h
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	al = Fn3809(m, b+280, b+264)
	a = m.M
	if al == 0 {
		goto b
	}
	goto c
y:
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = h
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Fn1570(m, b+544, b+248, 208048, b+232, 1497824, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
f:
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	O = au + N*164 + -164
	P = b + 316
	if P == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	e = j
	g = k
	c = d
	f = h
	z = 0
	goto d
o:
	at = *(*int32)(unsafe.Add(a, _consts[21]))
	N = at
	goto f
m:
	l = y << 1
	goto n
B:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aB + -1
	bb = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bc
	goto x
s:
	Q = int32(bn)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	A = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 316
	T = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if T == 0 {
		goto h
	}
	if S == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == S {
		goto C
	}
	B = 0
D:
	if B != 0 {
		aW = *(*float64)(unsafe.Add(a, uint32(b)+2728))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+2724))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+2720))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+2716))
		E = B
		v = aK
		o = aL
		w = aJ
		C = aW
		F = R
		goto i
	}
	Fn21(m, A, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	B = T
	goto D
q:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto r
}
func Fn992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, Y, Z, g, aa, ab, ac, ad, ae, f, af, e, ag, ah int32
	var ai, h, aj, ak, al, am, i, an, ao, ap, aq, j, ar, as, at, au int32
	var av, k, aw, ax, ay, az, aA, aB, aC, aD, l, aE, aF, aG, n, aH int32
	var aI int32
	var aJ, aK, o, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, p, q int64
	var aW, aX, r, s, aY, aZ, t, u, a0, a1, v, w, a2, a3, x, y int64
	var a4, a5, z, A, a6, a7, B, C, a8, a9, D, E, ba, bb, F, G int64
	var bc, bd, H, I, be, bf, J, K, bg, bh, L, N, bi, bj, O, P int64
	var bk, bl, Q, R, bm, bn, S, T, bo, bp, U, V, bq, br int64
	var d, bs, c float64
	W = m.G0
	b = W - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+880)) < 131073 {
		goto d
	}
	Fn1438(m, b+880)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	Fn3828(m, b+864, b+592, 86568, 1551320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = o
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aL
	d = float64(0)
	if o&4294967167 != 67 {
		c = d
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	g = 0
	aa = Fn3808(m, b+576, g, g)
	a = m.M
	if aa != 0 {
		c = d
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	Fn2491(m, l1, b+560)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	ac = Fn3808(m, b+544, 198040, 6)
	a = m.M
	if ac != 0 {
		c = d
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	ad = Fn3808(m, b+528, 214784, 9)
	a = m.M
	if ad != 0 {
		c = d
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	ae = Fn3808(m, b+512, 214800, 16)
	a = m.M
	if ae != 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f|128 != 195 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = af + base.I32_trunc_sat_f64_u(bs)
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ag + -12 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 10:
		goto i
	case 12:
		goto j
	}
b:
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2928
	return
c:
	return
g:
	if f != 195 {
		goto k
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	n = aF
l:
	if n != 116 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	T = 4686633678778925056
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	aH = Fn3809(m, b+496, b+480)
	a = m.M
	if aH != 0 {
		c = d
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	V = 4686634503412645888
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	aI = Fn3809(m, b+464, b+448)
	a = m.M
	if aI != 0 {
		c = d
		goto a
	}
	goto b
e:
	if f != 195 {
		goto m
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	l = aC
n:
	if l != 116 {
		goto b
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	R = 4686633129023111168
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = R
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	aE = Fn3809(m, b+432, b+416)
	a = m.M
	if aE == 0 {
		goto b
	}
	c = d
	goto a
h:
	if f != 195 {
		goto o
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	k = au
p:
	if k != 116 {
		goto b
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = 4686628181220786176
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	aw = Fn3809(m, b+400, b+384)
	a = m.M
	if aw != 0 {
		c = d
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	G = 4686629005854507008
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = G
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	ax = Fn3809(m, b+368, b+352)
	a = m.M
	if ax != 0 {
		c = d
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	I = 4686629830488227840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = I
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	ay = Fn3809(m, b+336, b+320)
	a = m.M
	if ay != 0 {
		c = d
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = J
	K = 4686630655121948672
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = K
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	az = Fn3809(m, b+304, b+288)
	a = m.M
	if az != 0 {
		c = d
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	N = 4686631479755669504
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	aA = Fn3809(m, b+272, b+256)
	a = m.M
	if aA != 0 {
		c = d
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	P = 4686632304389390336
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = P
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	aB = Fn3809(m, b+240, b+224)
	a = m.M
	if aB == 0 {
		goto b
	}
	c = d
	goto a
f:
	if f != 195 {
		goto q
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	j = ap
r:
	if j != 116 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	y = 4686625707319623680
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	ar = Fn3809(m, b+208, b+192)
	a = m.M
	if ar != 0 {
		c = d
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	A = 4686626531953344512
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	as = Fn3809(m, b+176, b+160)
	a = m.M
	if as != 0 {
		c = d
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	C = 4686627356587065344
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	at = Fn3809(m, b+144, b+128)
	a = m.M
	if at == 0 {
		goto b
	}
	c = d
	goto a
j:
	if f != 195 {
		goto s
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	i = al
t:
	if i != 97 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	u = 4686623508296368128
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	an = Fn3809(m, b+112, b+96)
	a = m.M
	if an != 0 {
		c = d
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	w = 4686624607807995904
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	ao = Fn3809(m, b+80, b+64)
	a = m.M
	if ao == 0 {
		goto b
	}
	c = d
	goto a
i:
	if f != 195 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	h = ah
v:
	if h != 97 {
		goto b
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	q = 4686621309273112576
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	aj = Fn3809(m, b+48, b+32)
	a = m.M
	if aj != 0 {
		c = d
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	s = 4686622408784740352
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	ak = Fn3809(m, b+16, b)
	a = m.M
	if ak == 0 {
		goto b
	}
	c = d
	goto a
u:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	h = ai
	goto v
s:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	i = am
	goto t
q:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = aq
	goto r
o:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	k = av
	goto p
m:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	l = aD
	goto n
k:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = aG
	goto l
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, j, c, N, O, P, Q, R, S, T, U, V, W int32
	var o, h, i, X, Y, Z, aa, ab, p, e, ac, ad, ae, q, af, ag int32
	var ah, ai, aj, ak int32
	var g, r, al, am, an, s, ao, ap, aq, ar, t, u, v, w, x, as int64
	var at, au, av, aw, y, ax, ay, az, aA, aB, aC, aD, z, aE, aF, aG int64
	var aH, aI, aJ, aK, A, aL, aM, aN, aO, aP, aQ, aR, aS, B, aT, aU int64
	var aV, aW, aX, aY, f, aZ, k, C, a0, a1, l, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, D int64
	var bo, E, F, bp, G, bq, br, bs, bt, d, bu, bv, bw, H, bx, n float64
	var by, I float64
	_ = X
	J = m.G0
	b = J - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+624)) < 131073 {
		goto e
	}
	Fn1438(m, b+624)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
	bo = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	al = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	Fn2482(m, b+592, b+480, b+464)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(s+-1) {
		goto k
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto f
	}
c:
	G = base.F64_convert_i32_u(l1)
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
	bq = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	Fn2477(m, b+2672, b+336, b+320, b+304)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	Fn2491(m, b+528, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1360)))
	br = *(*float64)(unsafe.Add(a, uint32(c)+1352))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn2477(m, b+2672, b+272, b+256, b+240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	V = Fn3808(m, b+224, 155368, 13)
	a = m.M
	if V == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = G
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1360)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	bs = *(*float64)(unsafe.Add(a, uint32(c)+1352))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bs
	if A == 0 {
		goto m
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn1570(m, b+2672, b+208, 194288, b+192, 1420640, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
l:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = base.I32_trunc_sat_f64_u(bt)
	h = j + o
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = base.B2i32(i != 72)
	d = float64(0)
n:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	if i != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(Y)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = d
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = B
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aT != B {
		goto q
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_lt(d, bu) != 0 {
		goto g
	}
r:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2688
	return
a:
	return
f:
	aq = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	Fn3828(m, b+576, b+432, 84560, 1420496)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	Fn3828(m, b+2672, b+416, 84576, 1420568)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bp
	v = 4685912399151104000
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	Fn2480(m, b+2672, b+400, b+384, b+368, b+352)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
k:
	if s == 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	O = Fn3702(m, b+448)
	a = m.M
	if O == 0 {
		goto c
	}
	goto f
m:
	Fn3716(m, 42, 85048)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	Fn2476(m, b+608, b+176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto p
g:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = G
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	bv = *(*float64)(unsafe.Add(a, uint32(c)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bv
	if i != 72 {
		goto s
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(d)
t:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ac) <= uint32(e) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(ad) <= uint32(e) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+ae+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	l = 1
	n = base.F64_reinterpret_i64(f)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
d:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn2503(m, b+2672, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	by = *(*float64)(unsafe.Add(a, uint32(b)+592))
	I = base.F64_add(by, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = I
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	d = I
	goto n
q:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aa = Fn3822(m, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != -1 {
		goto r
	}
	goto g
s:
	if i&-129 != 67 {
		goto v
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	Fn1690(m, b+2672, b+96, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	goto d
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto w
	}
	p = 0
x:
	e = p
	goto t
w:
	p = -1
	goto x
i:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn2482(m, b+560, b+64, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(o)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn2168(m, b+2672, b+32, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	l = a1
	n = bx
	goto j
u:
	if f&4398046511104 == 0 {
		goto y
	}
	q = b + 2672
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	k = aZ
	H = bw
z:
	if base.I32_wrap_i64(k) != 0 {
		l = k
		n = H
		goto j
	}
	goto b
y:
	k = int64(uint64(f)>>43) & 255
	H = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto z
v:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	Fn2482(m, b+2672, b+128, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	goto d
}
func Fn1313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, j, L, N, k, O, P, Q, R, l, n, d int32
	var o, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj int32
	var c, ak, al, f, p, am, an, q, r, ao, ap, aq, g, s, ar, as int64
	var at, au, av, aw, ax, ay, az, t, u, aA, aB, aC, aD, v, aE, aF int64
	var aG, aH, aI, aJ, w, x, y, z, aK, aL, aM, aN, A, aO, B, C int64
	var aP, aQ, aR, D, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var e, E, bf, h, F, i, bg, G, bh float64
	H = m.G0
	b = H - 4736
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+560)) < 131073 {
		goto c
	}
	Fn1438(m, b+560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	c = 0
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
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	Fn3828(m, b+544, b+416, 100728, 1660184)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = *(*int64)(unsafe.Add(a, uint32(b)+552))
	p = f & 4294967295
	if p == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 4607182418800017408
i:
	am = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	an = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	Fn3828(m, b+528, b+400, 84560, 1660256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	Fn3828(m, b+2688, b+384, 84576, 1660328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bf
	if p != 2 {
		goto d
	}
	k = base.I32_trunc_sat_f64_u(e)
	if k != 1 {
		goto j
	}
	h = float64(100728)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = f
	if 1 < uint64(f+-1) {
		goto k
	}
	F = float64(0)
	if base.F64_gt(e, F)|base.F64_lt(e, F) != 1 {
		goto b
	}
	i = float64(228504)
f:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = i
	s = 4687086402691661824
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	Fn3655(m, b+2688, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
l:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn3828(m, b+2688, b+272, 122232, 1660400)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn3828(m, b+512, b+256, 90728, 1660472)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	l = 2
	Fn1522(m, b+496, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*float64)(unsafe.Add(a, uint32(b)+496))
	d = n + base.I32_trunc_sat_f64_u(G)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bh
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bg
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	if o != 0 {
		goto m
	}
	S = Fn3796(m, 228552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(S)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn2031(m, b+2688, b+240, 1086344, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	Fn3828(m, b+480, b+208, 122232, 1660544)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = G
	if 33030144 <= uint32(b+2688) {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+2688)) < 131073 {
		goto g
	}
	Fn1438(m, b+2688)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	w = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = y
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn1296(m, b+2672, l1, b+192, b+176, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aO
	if base.I32_wrap_i64(A) == 0 {
		goto o
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn1570(m, b+2672, b+128, 147208, b+112, 1590272, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aR
	D = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l3))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn3828(m, b+2688, b+96, 88000, 1660616)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	aa = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aa == 0 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn1570(m, b+2688, b+80, 88000, b+64, 1660688, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn1570(m, b+2688, b+48, 145080, b+32, 1660760, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto r
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn1570(m, b+2688, b+16, 5712, b, 1660832, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
		be = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = be
		m.G0 = b + 4736
		return
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	j = base.I32_trunc_sat_f64_u(e)
	if j != 0 {
		goto s
	}
	E = float64(0)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	if j == 0 {
		goto l
	}
	goto i
s:
	E = float64(1)
	goto t
d:
	h = float64(228488)
	goto e
j:
	if k != 0 {
		goto d
	}
	h = float64(228464)
	goto e
b:
	i = float64(228528)
	goto f
k:
	if f == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	O = Fn3702(m, b+368)
	a = m.M
	if O == 0 {
		goto b
	}
	i = float64(228504)
	goto f
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto n
r:
	Fn3716(m, 42, 85048)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3716(m, 42, 85048)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3716(m, 42, 85048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3716(m, 42, 85048)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aj, b, ak, al, am, x, y, an, z, A, p, j, ao, ap, aq, ar int32
	var e, as, B, k, C, at, q, D, c, au, E, av, aw, r, ax, ay int32
	var az, aA, aB, F, G, H, aC, I, J, K, aD, aE, aF, aG, aH, L int32
	var aI, aJ, aK, N, O, P, s, l, aL, aM, aN, i, n, Q, aO, aP int32
	var aQ, d, aR int32
	var f, R, aS, aT, t, S, aU, aV, aW, aX, aY, aZ, a0, a1, T, a2 int64
	var a3, a4, U, a5, a6, a7, a8, a9, ba, bb, bc, bd, V, W, be, bf int64
	var bg, bh, bi, bj, bk, bl, X, bm, bn, bo, bp, bq, Y, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, Z, bG, bH, bI int64
	var bJ, bK, aa, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, u, ab, bT, bU, ac, bV, bW, bX, g, ad, v, ae, h, af, w float64
	var ag, ah, bY, bZ, o, ai, b0 float64
	aj = m.G0
	b = aj - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+608)) < 131073 {
		goto e
	}
	Fn1438(m, b+608)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if R != 7 {
		goto g
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto c
	}
g:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	Fn3828(m, b+2656, b+432, 134520, 1208168)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = u
	S = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ab = *(*float64)(unsafe.Add(a, uint32(l7)))
	if t != 1 {
		goto h
	}
	if S != 1 {
		goto c
	}
	if base.F64_eq(u, ab) != 0 {
		goto d
	}
c:
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	bT = *(*float64)(unsafe.Add(a, uint32(l7)))
	bU = *(*float64)(unsafe.Add(a, uint32(l5)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[57]))))
	p = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	if uint32(ao) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))) = j + A
	ap = *(*int32)(unsafe.Add(a, _consts[60]))
	aq = 72
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(j)>>4)))) = uint8(aq)
	e = j
j:
	as = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	k = B + e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	C = e + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, B+C, int32(0), int32(32))
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	at = 0
	Fn3790(m, e, at, b+64)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e+q))) = 1
	D = 5
	Fn1522(m, b+576, D)
	a = m.M
	bV = *(*float64)(unsafe.Add(a, uint32(b)+576))
	c = q + base.I32_trunc_sat_f64_u(bV)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ac
	bW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bW
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(a0)
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bU
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bT
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(e)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	if E != 0 {
		goto k
	}
	av = Fn3796(m, 157680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(av)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	Fn2031(m, b+2656, b+48, 1066616, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	r = b + 576
	if T&4294967295 != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		d = r
		goto b
	}
m:
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	Fn592(m, b+2656, l1, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bb
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay != 7 {
		goto n
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bX) == 0 {
		d = r
		goto b
	}
n:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn1327(m, b+2656, l1, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = r
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	m.G0 = b + 2672
	return
a:
	return
o:
	Fn3716(m, 42, 85048)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if R == 0 {
		goto o
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	W = 4684656207116369920
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	Fn1788(m, b+592, b+384, b+368, -732955387)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bg == 1 {
		F = b + 592
		goto p
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	Fn1534(m, b+496, b+352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = b + 496
p:
	g = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
r:
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bj == 1 {
		I = l5
		goto s
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	Fn1534(m, b+480, b+336)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	I = b + 480
s:
	h = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
u:
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(K | H)
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Fn1570(m, b+2656, b+320, 157632, b+304, 1222568, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	Fn3828(m, b+2656, b+288, 157656, 1222640)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l3))) = ah
	aF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aF != 7 {
		goto f
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(bY) != 0 {
		goto f
	}
	o = float64(0)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = o
	ai = float64(0)
	if base.F64_gt(o, ai)|base.F64_lt(o, ai) != 1 {
		d = l2
		goto b
	}
	if base.I32_wrap_i64(Y) != 72 {
		goto w
	}
	aH = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(ah))+12))
	if aI == aH {
		goto x
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	Fn3828(m, b+576, b+176, 88560, 1222712)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	Fn2475(m, b+2656, b+160, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = l2
	goto b
h:
	x = base.I32_wrap_i64(S)
	y = base.I32_wrap_i64(t)
	if y&-129 != 67 {
		goto y
	}
	if x&-129 == 67 {
		goto z
	}
y:
	if y != x {
		goto c
	}
	if base.I32_trunc_sat_f64_u(u) != base.I32_trunc_sat_f64_u(ab) {
		goto c
	}
	goto d
z:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	an = Fn3809(m, b+416, b+400)
	a = m.M
	if an != 0 {
		goto d
	}
	goto c
i:
	ar = Fn3718(m, A, 72)
	a = m.M
	e = ar
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(E)
	goto l
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		G = 0
		goto A
	}
	ad = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ad)), g)
	if base.F64_lt(v, float64(0)) != 0 {
		goto B
	}
	ae = v
C:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
A:
	H = G
	goto r
B:
	ae = base.F64_add(v, ad)
	goto C
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		J = 0
		goto D
	}
	af = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), af)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto E
	}
	ag = w
F:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
D:
	K = J
	goto u
E:
	ag = base.F64_add(w, af)
	goto F
f:
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	Fn2483(m, b+464, b+272, b+256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	o = base.F64_convert_i32_u(base.B2i32(bv == 1) & base.F64_eq(bZ, float64(-1)))
	goto v
w:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	Fn3828(m, b+2656, b+240, 88560, 1678976)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b0
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	bL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	Fn2475(m, b+2656, b+224, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = l2
	goto b
x:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	O = 72
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[57]))))
	s = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	if uint32(aL) <= uint32(l) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58]))) = l + P
	aM = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(l)>>4)))) = uint8(O)
	i = l
H:
	n = L + i
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	Fn3790(m, i, Q, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn1785(m, b+2656, b+96, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = l2
	goto b
G:
	aN = Fn3718(m, P, O)
	a = m.M
	i = aN
	goto H
}
func Fn1352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, al, x, y, z, am, A, d, e, B, an int32
	var ao, j, ap, aq, ar, C, D, r, k, as, at, au, av, f, aw, E int32
	var l, F, G, ax, ay, az, H, I, J, s, n, aA, aB, aC, aD, g int32
	var aE, K, o, L, N, aF, aG, aH, aI, aJ, O, P, Q, t, p, aK int32
	var aL, aM, i, q, R, aN, aO, aP, aQ, aR, aS, aT int32
	var c, S, T, aU, aV, aW, aX, aY, U, aZ, a0, a1, a2, a3, a4, a5 int64
	var V, a6, a7, a8, a9, ba, W, bb, u, X, Y, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, v, Z, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, aa, bA, bB, bC, bD, bE, bF, bG, ab, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ac int64
	var h, ad, w, ae, bS, bT, bU, bV, bW, bX, af, bY float64
	ag = m.G0
	b = ag - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+656)) < 131073 {
		goto c
	}
	Fn1438(m, b+656)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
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
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto f
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	T = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	Fn1788(m, b+640, b+432, b+416, -1554927784)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aW == 1 {
		x = b + 640
		goto g
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	Fn1534(m, b+480, b+400)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = b + 480
g:
	h = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
i:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(z | 16384)
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	Fn1570(m, b+512, b+384, 48512, b+368, 1394648, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a3
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = 2
	Fn1522(m, b+624, A)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+624))
	e = d + base.I32_trunc_sat_f64_u(bT)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a4)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bS
	bU = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bU
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a5)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if B != 0 {
		goto j
	}
	an = Fn3796(m, 188056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(an)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	Fn2031(m, b+512, b+352, 1071872, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
k:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ba
	j = d + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))))
	bV = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	Fn3828(m, b+512, b+320, 146216, 1394720)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l3))) = X
	if base.I32_wrap_i64(u) != 7 {
		goto d
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bW) != 0 {
		goto d
	}
	Fn1346(m, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	bX = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bX
	if Y == 0 {
		goto l
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	Fn1570(m, b+608, b+64, 146216, b+48, 1394792, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bh
	C = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[57]))))
	r = C * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	if uint32(as) <= uint32(k) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58]))) = k + D
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(k)>>4)))) = uint8(au)
	f = k
n:
	aw = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	l = E + f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	F = f + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, E+F, int32(0), int32(32))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	G = 0
	Fn3790(m, f, G, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(f)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ax == G {
		goto o
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn1570(m, b+512, b+16, 186728, b, 1394864, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 2704
	return
a:
	return
p:
	Fn3716(m, 42, 85048)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3716(m, 42, 85048)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3716(m, 42, 85048)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3716(m, 42, 85048)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		y = 0
		goto q
	}
	ad = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ad)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto r
	}
	ae = w
s:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
q:
	z = y
	goto i
r:
	ae = base.F64_add(w, ad)
	goto s
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(B)
	goto k
d:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	Fn3828(m, b+512, b+304, 186728, 1394936)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(l4))) = Z
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = v
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = base.I32_wrap_i64(v)
	if H == 72 {
		goto t
	}
	if H != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto e
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	I = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[57]))))
	s = I * 12
	n = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	if uint32(aA) <= uint32(n) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58]))) = n + J
	aB = *(*int32)(unsafe.Add(a, _consts[60]))
	aC = 72
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(n)>>4)))) = uint8(aC)
	g = n
v:
	aE = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	o = K + g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	L = g + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	base.MemoryFill(m, K+L, int32(0), int32(32))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	N = 0
	Fn3790(m, g, N, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+g))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(g)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aF == N {
		goto p
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn1570(m, b+576, b+160, 186728, b+144, 1395008, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
m:
	av = Fn3718(m, D, 72)
	a = m.M
	f = av
	goto n
e:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	Fn3828(m, b+544, b+128, 88560, 1690280)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn2475(m, b+608, b+112, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
t:
	aH = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(af))+12))
	if aH == 0 {
		goto w
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	Fn3828(m, b+512, b+288, 88560, 1395080)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bY
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	bA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn2475(m, b+592, b+272, b+256, b+240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
u:
	aD = Fn3718(m, J, 72)
	a = m.M
	g = aD
	goto v
w:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	P = 72
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[57]))))
	t = O * 12
	p = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	if uint32(aK) <= uint32(p) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58]))) = p + Q
	aL = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(p)>>4)))) = uint8(P)
	i = p
y:
	q = d + i
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	Fn3790(m, i, R, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	bH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	Fn1785(m, b+592, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
x:
	aM = Fn3718(m, Q, P)
	a = m.M
	i = aM
	goto y
}
func Fn1360(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, b, az, aA, aB, p, h, aC, aD, A, aE, aF, B, aG, q, C int32
	var D, aH, E, aI, r, F, G, aJ, aK, H, aL, aM, I, aN, s, J int32
	var K, aO, L, aP, t, N, O, aQ, aR, P, Q, R, u, l, aS, aT int32
	var aU, i, j, S, aV, aW, aX, aY, aZ, a0, T, U, v, n, a1, a2 int32
	var a3, a4, k, V, a5, o, W, X int32
	var c, Y, Z, a6, a7, aa, a8, a9, ba, bb, bc, bd, be, bf, ab, ac int64
	var ad, ae, af, w, ag, ah, ai, aj, x, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, ak, al, am, an, ao, y, ap, aq, ar, as, z, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, at, au, av, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, aw, ax, d, e, f, g, bP float64
	ay = m.G0
	b = ay - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+672)) < 131073 {
		goto d
	}
	Fn1438(m, b+672)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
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
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	Fn1353(m, b+656, l1, b+336)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	h = p + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[68]))))
	bO = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	if Z != 6 {
		goto o
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	Fn1938(m, b+512, b+240)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(aa+-1) {
		goto p
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto e
	}
f:
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	bP = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bP
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	Fn3828(m, b+560, b+128, 157256, 1394216)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	Q = 72
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[57]))))
	u = P * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	if uint32(aS) <= uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58]))) = l + R
	aT = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(l)>>4)))) = uint8(Q)
	i = l
r:
	j = p + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	S = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	Fn3790(m, i, S, b+112)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	Fn3790(m, i, 1, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = -2234207627640831
	*(*int32)(unsafe.Add(a, uint32(j))) = 4
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = base.F64_convert_i32_u(i)
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	bF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn1787(m, b+592, b+80, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
s:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
t:
	Fn1345(m, b+640, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aX != 0 {
		goto u
	}
	Fn3716(m, 42, 85048)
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
o:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	Fn3828(m, b+544, b+320, 86128, 1690136)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[66]))))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	Fn3828(m, b+496, b+304, 157256, 1690208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -2190227162529792
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	g = *(*float64)(unsafe.Add(a, uint32(b)+496))
	switch H + -1 {
	case 0:
		goto v
	default:
	case 3:
		goto w
	}
x:
	y = base.I64_extend_i32_u(H)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
g:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	ap = al + -1
	if 3 < uint64(ap) {
		goto b
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto y
	}
	aq = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aq) {
		goto z
	}
	ar = aq
A:
	z = ar
h:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	Fn2524(m, b+608, b+288, b+272, b+256, 5, b+352)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
e:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bb
	Fn3828(m, b+576, b+208, 86128, 1394072)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	d = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[66]))))
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	Fn3828(m, b+496, b+192, 157256, 1394144)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -2190227162529792
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	e = *(*float64)(unsafe.Add(a, uint32(b)+496))
	switch A + -1 {
	case 0:
		goto B
	default:
	case 3:
		goto C
	}
D:
	w = base.I64_extend_i32_u(A)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
i:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	ag = ac + -1
	if 3 < uint64(ag) {
		goto c
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	ah = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ah) {
		goto F
	}
	ai = ah
G:
	x = ai
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	bg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	Fn2524(m, b+592, b+176, b+160, b+144, 5, b+440)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto s
p:
	if aa == 0 {
		goto f
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	aC = Fn3702(m, b+224)
	a = m.M
	if aC == 0 {
		goto f
	}
	goto e
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto D
	}
H:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
I:
	w = base.I64_extend_i32_u(D) | -2212217395085312
	goto i
B:
	ad = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ad) {
		goto J
	}
	ae = ad
K:
	w = ae
	goto i
J:
	ae = 9221120237041090560
	goto K
k:
	aF = 0
	B = Fn3696(m, aF, 4)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	q = B + aG
	af = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(d, float64(0))
	if uint64(af) < 4294967296 {
		goto L
	}
	C = 2
M:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	D = B
	goto I
L:
	C = 1
	goto M
c:
	x = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
E:
	if base.F64_ge(e, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
N:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
O:
	x = base.I64_extend_i32_u(G) | -2212217395085312
	goto j
F:
	ai = 9221120237041090560
	goto G
l:
	aH = 0
	E = Fn3696(m, aH, 4)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	r = E + aI
	aj = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(e, float64(0))
	if uint64(aj) < 4294967296 {
		goto P
	}
	F = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	G = E
	goto O
P:
	F = 1
	goto Q
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto x
	}
R:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
S:
	y = base.I64_extend_i32_u(K) | -2212217395085312
	goto g
v:
	am = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(am) {
		goto T
	}
	an = am
U:
	y = an
	goto g
T:
	an = 9221120237041090560
	goto U
m:
	aM = 0
	I = Fn3696(m, aM, 4)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	s = I + aN
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(f, float64(0))
	if uint64(ao) < 4294967296 {
		goto V
	}
	J = 2
W:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	K = I
	goto S
V:
	J = 1
	goto W
b:
	z = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto h
y:
	if base.F64_ge(g, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
X:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
Y:
	z = base.I64_extend_i32_u(O) | -2212217395085312
	goto h
z:
	ar = 9221120237041090560
	goto A
n:
	aO = 0
	L = Fn3696(m, aO, 4)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	t = L + aP
	as = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(g, float64(0))
	if uint64(as) < 4294967296 {
		goto Z
	}
	N = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = N
	O = L
	goto Y
Z:
	N = 1
	goto aa
q:
	aU = Fn3718(m, R, Q)
	a = m.M
	i = aU
	goto r
u:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	Fn1570(m, b+624, b+32, 148144, b+16, 1394288, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 2
	T = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[57]))))
	v = T * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	if uint32(a1) <= uint32(n) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))) = n + U
	a2 = *(*int32)(unsafe.Add(a, _consts[60]))
	a3 = 72
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(n)>>4)))) = uint8(a3)
	k = n
ac:
	V = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	o = a5 + k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	W = p + k
	X = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = -2234207627640832
	bM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn3790(m, k, X, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	m.G0 = b + 2720
	return
ab:
	a4 = Fn3718(m, U, 72)
	a = m.M
	k = a4
	goto ac
}
func Fn1400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var J, b, K, L, N, O, d, P, Q, R, S, i, j, T, U, V int32
	var k, l, W, X, Y, Z, aa, ab, ac, ad, n, o, p, ae, af, ag int32
	var ah, ai, aj, ak, al int32
	var c, q, am, an, r, f, s, ao, ap, aq, ar, t, as, at, au, av int64
	var aw, ax, ay, u, v, az, aA, aB, aC, aD, aE, aF, aG, aH, g, aI int64
	var w, aJ, aK, aL, aM, aN, aO, aP, x, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, y, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw int64
	var bx, by, bz, z, A, bA, B, C, bB, D, E, F, G, e, H, h float64
	var I float64
	J = m.G0
	b = J - 2720
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+656)) < 131073 {
		goto c
	}
	Fn1438(m, b+656)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if q != 7 {
		goto i
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		goto b
	}
i:
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	Fn3828(m, b+2704, b+512, 158616, 1637648)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = by
	r = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	d = O + l1
	bz = *(*float64)(unsafe.Add(a, uint32(d)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bz
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	ap = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	Fn2480(m, b+544, b+496, b+480, b+464, b+448)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(t+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+544))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto d
	}
b:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn418(m, l0, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
k:
	m.G0 = b + 2720
	return
a:
	return
d:
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	Fn3828(m, b+2704, b+416, 88000, 1637720)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bA
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	Fn3828(m, b+592, b+400, 88000, 1637792)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+608))
	u = *(*int64)(unsafe.Add(a, uint32(b)+600))
	C = *(*float64)(unsafe.Add(a, uint32(b)+592))
	v = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if v != 1 {
		goto l
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(B, C) != 0 {
		goto b
	}
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	Fn3828(m, b+2704, b+352, 86568, 1637864)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bB
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	Fn3828(m, b+2704, b+336, 86568, 1637936)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
	D = *(*float64)(unsafe.Add(a, uint32(b)+608))
	E = *(*float64)(unsafe.Add(a, uint32(b)+592))
	w = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if w != 1 {
		goto m
	}
	if g != 1 {
		goto b
	}
	if base.F64_ne(D, E) != 0 {
		goto b
	}
f:
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = 0
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aP
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	if base.I32_wrap_i64(x) == 0 {
		goto n
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	Fn1570(m, b+2704, b+288, 149184, b+272, 1638008, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	Fn1401(m, b+2704, l1, b+256, b+240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(y+-1) {
		goto o
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto g
	}
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	Fn3828(m, b+560, b+160, 147208, 1638152)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ah == 0 {
		goto p
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	Fn1570(m, b+2704, b+144, 147208, b+128, 1638224, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn1145(m, l0, l1, b+112, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto k
j:
	if t == 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	Q = Fn3702(m, b+432)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
l:
	i = base.I32_wrap_i64(u)
	j = base.I32_wrap_i64(v)
	if j&-129 != 67 {
		goto q
	}
	if i&-129 == 67 {
		goto r
	}
q:
	if j != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(B) != base.I32_trunc_sat_f64_u(C) {
		goto b
	}
	goto e
r:
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	T = Fn3809(m, b+384, b+368)
	a = m.M
	if T == 0 {
		goto b
	}
	goto e
m:
	k = base.I32_wrap_i64(g)
	l = base.I32_wrap_i64(w)
	if l&-129 != 67 {
		goto s
	}
	if k&-129 == 67 {
		goto t
	}
s:
	if l != k {
		goto b
	}
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(E) {
		goto b
	}
	goto f
t:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	W = Fn3809(m, b+320, b+304)
	a = m.M
	if W == 0 {
		goto b
	}
	goto f
n:
	Fn3716(m, 42, 85048)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if q != 9 {
		goto u
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	Fn2007(m, b+576, b+192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
v:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if a6 == 1 {
		n = b + 576
		goto w
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn1534(m, b+2704, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = b + 2704
w:
	e = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
y:
	if p&131072 == 0 {
		goto b
	}
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = 4607182418800017408
	goto b
o:
	if y == 0 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	aa = Fn3702(m, b+224)
	a = m.M
	if aa == 0 {
		goto h
	}
	goto g
u:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	Fn3828(m, b+576, b+208, 48512, 1638080)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto v
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		o = 0
		goto z
	}
	H = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), H)), e)
	if base.F64_lt(h, float64(0)) != 0 {
		goto A
	}
	I = h
B:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
z:
	p = o
	goto y
A:
	I = base.F64_add(h, H)
	goto B
p:
	Fn3716(m, 42, 85048)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, aY, cj, ck, cl, aZ, cm, cn, a0, a1, a2, co, cp, cq, cr, q int64
	var cs, ct, cu, cv, cw, a3, ag, a4, x, cx, cy, a5, j, a6, a7, a8 int64
	var a9, ba, cz, cA, cB, cC, cD, cE, cF, cG, bb, bc, bd, be, cH, cI int64
	var cJ, b, cK, bf, bg, ah, ai, aj, z, bh, A, B, bi, cL, bj, bk int32
	var ak, C, cM, cN, cO, cP, k, bl, bm, D, bn, bo, r, E, al, am int32
	var an, bp, bq, cQ, cR, ao, F, cS, cT, cU, cV, cW, br, bs, ap, aq int32
	var ar, G, bt, H, I, bu, cX, bv, bw, as, J, cY, cZ, c0, c1, l int32
	var bx, by, K, bz, bA, s, L, at, au, av, bB, bC, c2, c3, aw, c4 int32
	var c5, bD, bE, bF, ax, ay, az, N, bG, O, P, bH, c6, bI, bJ, aA int32
	var Q, c7, c8, c9, da, n, bK, bL, R, bM, bN, t, S, aB, aC, aD int32
	var bO, bP, db, dc, aE, bQ, bR, dd, de, df, dg, bS, bT, aF, aG, aH int32
	var T, bU, U, V, bV, dh, bW, bX, aI, W, di, dj, dk, dl, o, bY int32
	var bZ, X, b0, b1, u, Y, aJ, aK, aL, b2, b3, dm, dn, aM, do, b4 int32
	var b5, aN, aO, aP, Z, b6, aa, ab, b7, dp, b8, b9, aQ, ac, dq, dr int32
	var ds, dt, p, ca, cb, ad, cc, cd, v, ae, aR, aS, aT, ce, cf, du int32
	var dv, aU, y, aV, dw, c, cg, dx, ch, aW, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI int32
	var d, dJ, e, af, f, aX, w, g, ci, h, dK, dL, dM float64
	i = 0
	cJ = m.G0
	b = cJ - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cK == 72 {
		goto D
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto E
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	ah = base.I32_trunc_sat_f64_s(d)
F:
	ai = 0
	if 65536 < ah {
		goto G
	}
	aj = ah
H:
	if ai < aj {
		goto I
	}
	z = ai
J:
	bh = 4
	if bh < z {
		goto K
	}
	A = bh
L:
	if 16777217 <= z {
		goto M
	}
	B = A << 3
	bi = B + 16
	if uint32(bi) < 8193 {
		goto N
	}
	cL = Fn3718(m, bi, 72)
	a = m.M
	k = cL
g:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	D = bm + k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	bn = k + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	if B == bl {
		goto O
	}
	base.MemoryFill(m, bm+bn, int32(0), B)
O:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	r = base.I32_trunc_sat_f64_u(d)
P:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	al = E + k
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(am) <= uint32(r) {
		ao = E
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(an) <= uint32(r) {
		ao = E
		goto i
	}
	if uint32(am) < uint32(an) {
		goto Q
	}
	bp = an
R:
	bq = (bp - r) << 3
	if bq == 0 {
		goto S
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	base.MemoryFill(m, E+cQ+r<<3, int32(0), bq)
S:
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = cR
i:
	*(*int32)(unsafe.Add(a, uint32(ao+k))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
b:
	m.G0 = b + 432
	return
T:
	Fn3716(m, 42, 6056)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn3716(m, 45, 6008)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	y = b + 416
	aV = b + 144
	dw = m.G0
	c = dw - 48
	m.G0 = c
	cg = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if cg == 6 {
		goto V
	}
	if cg != 33 {
		goto W
	}
	dx = 0
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = *(*float64)(unsafe.Add(a, uint32(aV)))
	aW = ch + base.I32_trunc_sat_f64_u(dK)
	dy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dy == dx {
		goto X
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if dz != 0 {
		goto Y
	}
X:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a5
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	Fn1902(m, y, c)
	a = m.M
j:
	m.G0 = c + 48
	dM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(dM, float64(0)) != 0 {
		goto T
	}
	Fn1522(m, b+368, 4)
	a = m.M
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	cz = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	Fn1788(m, b+352, b+128, b+112, 132808088)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	Fn1797(m, b+416, b+96, b+80)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71]))) = 2
	*(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[72]))) = 4503668346847232
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	Fn3790(m, 1048576, 0, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72]))) = 1
	bb = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	cH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	Fn3661(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
k:
	if base.I32_trunc_sat_f64_u(ci) != 0 {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		goto U
	}
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aN = base.I32_trunc_sat_f64_s(h)
Z:
	aO = 0
	if 65536 < aN {
		goto aa
	}
	aP = aN
ab:
	if aO < aP {
		goto ac
	}
	Z = aO
ad:
	b6 = 4
	if b6 < Z {
		goto ae
	}
	aa = b6
af:
	if 16777217 <= Z {
		goto ag
	}
	ab = aa << 3
	b7 = ab + 16
	if uint32(b7) < 8193 {
		goto ah
	}
	dp = Fn3718(m, b7, 72)
	a = m.M
	p = dp
m:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = cb + p
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	cc = p + 16
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO
	if ab == ca {
		goto ai
	}
	base.MemoryFill(m, cb+cc, int32(0), ab)
ai:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_u(h)
aj:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = ae + p
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(aS) <= uint32(v) {
		aU = ae
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(aT) <= uint32(v) {
		aU = ae
		goto o
	}
	if uint32(aS) < uint32(aT) {
		goto ak
	}
	ce = aT
al:
	cf = (ce - v) << 3
	if cf == 0 {
		goto am
	}
	du = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	base.MemoryFill(m, ae+du+v<<3, int32(0), cf)
am:
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = dv
o:
	*(*int32)(unsafe.Add(a, uint32(aU+p))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	goto b
c:
	switch base.I32_wrap_i64(x) {
	case 0:
		ci = w
		goto k
	default:
		goto e
	case 6:
		goto an
	}
ao:
	Fn3716(m, 45, 6008)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn3716(m, 45, 6008)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3716(m, 45, 6008)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(dJ))+12))
	if cS != 0 {
		goto aq
	}
	Fn1891(m, b+384, 72)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn1841(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(cU)
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	cj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cW = Fn3823(m, b+240, b+224)
	a = m.M
	switch cW {
	case 0, 2:
		goto ar
	default:
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto ap
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto p
	}
	ap = base.I32_trunc_sat_f64_s(e)
as:
	aq = 0
	if 65536 < ap {
		goto at
	}
	ar = ap
au:
	if aq < ar {
		goto av
	}
	G = aq
aw:
	bt = 4
	if bt < G {
		goto ax
	}
	H = bt
ay:
	if 16777217 <= G {
		goto az
	}
	I = H << 3
	bu = I + 16
	if uint32(bu) < 8193 {
		goto aA
	}
	cX = Fn3718(m, bu, 72)
	a = m.M
	l = cX
q:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	K = by + l
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	bz = l + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(K))) = aq
	if I == bx {
		goto aB
	}
	base.MemoryFill(m, by+bz, int32(0), I)
aB:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto r
	}
	s = base.I32_trunc_sat_f64_u(e)
aC:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	at = L + l
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) <= uint32(s) {
		aw = L
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(av) <= uint32(s) {
		aw = L
		goto s
	}
	if uint32(au) < uint32(av) {
		goto aD
	}
	bB = av
aE:
	bC = (bB - s) << 3
	if bC == 0 {
		goto aF
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	base.MemoryFill(m, L+c2+s<<3, int32(0), bC)
aF:
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = c3
s:
	*(*int32)(unsafe.Add(a, uint32(aw+l))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	goto b
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aG
	}
	bf = 2147483647
aH:
	if base.F64_ne(d, d) != 0 {
		goto aI
	}
	bg = bf
aJ:
	ah = bg
	goto F
aG:
	bf = -2147483648
	goto aH
aI:
	bg = 0
	goto aJ
G:
	aj = 4
	goto H
I:
	z = aj
	goto J
K:
	A = z
	goto L
M:
	Fn3786(m, base.I64_extend_i32_u(A))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+23)>>3))+uint32(_consts[73]))))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[57]))))
	ak = bj * 12
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[59])))
	if !(uint32(cM) <= uint32(C)) {
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58]))) = C + bk
		cN = *(*int32)(unsafe.Add(a, _consts[60]))
		cO = 72
		*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(C)>>4)))) = uint8(cO)
		k = C
		goto g
	}
	cP = Fn3718(m, bk, 72)
	a = m.M
	k = cP
	goto g
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aK
	}
	bo = 0
aL:
	r = bo
	goto P
aK:
	bo = -1
	goto aL
Q:
	bp = am
	goto R
t:
	af = *(*float64)(unsafe.Add(a, uint32(b)+400))
	bD = base.I32_trunc_sat_f64_u(af)
	q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if q != 6 {
		goto u
	}
	if bD != 73696 {
		goto u
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto ao
	}
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	ax = base.I32_trunc_sat_f64_s(f)
aM:
	ay = 0
	if 65536 < ax {
		goto aN
	}
	az = ax
aO:
	if ay < az {
		goto aP
	}
	N = ay
aQ:
	bG = 4
	if bG < N {
		goto aR
	}
	O = bG
aS:
	if 16777217 <= N {
		goto aT
	}
	P = O << 3
	bH = P + 16
	if uint32(bH) < 8193 {
		goto aU
	}
	c6 = Fn3718(m, bH, 72)
	a = m.M
	n = c6
w:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bL + n
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	bM = n + 16
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	if P == bK {
		goto aV
	}
	base.MemoryFill(m, bL+bM, int32(0), P)
aV:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto x
	}
	t = base.I32_trunc_sat_f64_u(f)
aW:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = S + n
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(aC) <= uint32(t) {
		aE = S
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(aD) <= uint32(t) {
		aE = S
		goto y
	}
	if uint32(aC) < uint32(aD) {
		goto aX
	}
	bO = aD
aY:
	bP = (bO - t) << 3
	if bP == 0 {
		goto aZ
	}
	db = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	base.MemoryFill(m, S+db+t<<3, int32(0), bP)
aZ:
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dc
y:
	*(*int32)(unsafe.Add(a, uint32(aE+n))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	goto b
aq:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	Fn1770(m, b+416, b+272, b+256)
	a = m.M
	c5 = m.ExcPending
	if c5 == 0 {
		cq = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = cq
		cr = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = cr
		goto t
	}
a:
	return
ar:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	cm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	a0 = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	Fn1770(m, b+400, b+208, b+192)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto t
p:
	if base.F64_lt(e, float64(0)) != 0 {
		goto a0
	}
	br = 2147483647
a1:
	if base.F64_ne(e, e) != 0 {
		goto a2
	}
	bs = br
a3:
	ap = bs
	goto as
a0:
	br = -2147483648
	goto a1
a2:
	bs = 0
	goto a3
at:
	ar = 4
	goto au
av:
	G = ar
	goto aw
ax:
	H = G
	goto ay
az:
	Fn3786(m, base.I64_extend_i32_u(H))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+23)>>3))+uint32(_consts[73]))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[57]))))
	as = bv * 12
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	cY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	if !(uint32(cY) <= uint32(J)) {
		*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58]))) = J + bw
		cZ = *(*int32)(unsafe.Add(a, _consts[60]))
		c0 = 72
		*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(J)>>4)))) = uint8(c0)
		l = J
		goto q
	}
	c1 = Fn3718(m, bw, 72)
	a = m.M
	l = c1
	goto q
r:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a4
	}
	bA = 0
a5:
	s = bA
	goto aC
a4:
	bA = -1
	goto a5
aD:
	bB = au
	goto aE
u:
	bQ = base.I32_wrap_i64(q)
	if bQ&-129 == 67 {
		w = af
		x = q
		goto c
	}
	if bQ < 6 {
		w = af
		x = q
		goto c
	}
	bR = 0
	if base.B2i32(q != 7)|base.B2i32(bD != bR) == bR {
		w = af
		x = q
		goto c
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cv
	Fn1770(m, b+368, b+176, b+160)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = a3 & 4294967295
	if ag != 7 {
		w = aX
		x = ag
		goto c
	}
	if base.I32_trunc_sat_f64_u(aX) != 0 {
		w = aX
		x = ag
		goto c
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	ci = float64(0)
	goto k
v:
	if base.F64_lt(f, float64(0)) != 0 {
		goto a6
	}
	bE = 2147483647
a7:
	if base.F64_ne(f, f) != 0 {
		goto a8
	}
	bF = bE
a9:
	ax = bF
	goto aM
a6:
	bE = -2147483648
	goto a7
a8:
	bF = 0
	goto a9
aN:
	az = 4
	goto aO
aP:
	N = az
	goto aQ
aR:
	O = N
	goto aS
aT:
	Fn3786(m, base.I64_extend_i32_u(O))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+23)>>3))+uint32(_consts[73]))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[57]))))
	aA = bI * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[58])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	if !(uint32(c7) <= uint32(Q)) {
		*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[58]))) = Q + bJ
		c8 = *(*int32)(unsafe.Add(a, _consts[60]))
		c9 = 72
		*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(Q)>>4)))) = uint8(c9)
		n = Q
		goto w
	}
	da = Fn3718(m, bJ, 72)
	a = m.M
	n = da
	goto w
x:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ba
	}
	bN = 0
bb:
	t = bN
	goto aW
ba:
	bN = -1
	goto bb
aX:
	bO = aC
	goto aY
an:
	if base.I32_trunc_sat_f64_u(w) != 73696 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto bc
	}
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aF = base.I32_trunc_sat_f64_s(g)
bd:
	aG = 0
	if 65536 < aF {
		goto be
	}
	aH = aF
bf:
	if aG < aH {
		goto bg
	}
	T = aG
bh:
	bU = 4
	if bU < T {
		goto bi
	}
	U = bU
bj:
	if 16777217 <= T {
		goto bk
	}
	V = U << 3
	bV = V + 16
	if uint32(bV) < 8193 {
		goto bl
	}
	dh = Fn3718(m, bV, 72)
	a = m.M
	o = dh
A:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	X = bZ + o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	b0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	if V == bY {
		goto bm
	}
	base.MemoryFill(m, bZ+b0, int32(0), V)
bm:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto B
	}
	u = base.I32_trunc_sat_f64_u(g)
bn:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = Y + o
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(aK) <= uint32(u) {
		aM = Y
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(aL) <= uint32(u) {
		aM = Y
		goto C
	}
	if uint32(aK) < uint32(aL) {
		goto bo
	}
	b2 = aL
bp:
	b3 = (b2 - u) << 3
	if b3 == 0 {
		goto bq
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	base.MemoryFill(m, Y+dm+u<<3, int32(0), b3)
bq:
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = dn
C:
	*(*int32)(unsafe.Add(a, uint32(aM+o))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto b
bc:
	Fn3716(m, 45, 6008)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.F64_lt(g, float64(0)) != 0 {
		goto br
	}
	bS = 2147483647
bs:
	if base.F64_ne(g, g) != 0 {
		goto bt
	}
	bT = bS
bu:
	aF = bT
	goto bd
br:
	bS = -2147483648
	goto bs
bt:
	bT = 0
	goto bu
be:
	aH = 4
	goto bf
bg:
	T = aH
	goto bh
bi:
	U = T
	goto bj
bk:
	Fn3786(m, base.I64_extend_i32_u(U))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+23)>>3))+uint32(_consts[73]))))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[57]))))
	aI = bW * 12
	W = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[58])))
	di = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[59])))
	if !(uint32(di) <= uint32(W)) {
		*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[58]))) = W + bX
		dj = *(*int32)(unsafe.Add(a, _consts[60]))
		dk = 72
		*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(W)>>4)))) = uint8(dk)
		o = W
		goto A
	}
	dl = Fn3718(m, bX, 72)
	a = m.M
	o = dl
	goto A
B:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bv
	}
	b1 = 0
bw:
	u = b1
	goto bn
bv:
	b1 = -1
	goto bw
bo:
	b2 = aK
	goto bp
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bx
	}
	b4 = 2147483647
by:
	if base.F64_ne(h, h) != 0 {
		goto bz
	}
	b5 = b4
bA:
	aN = b5
	goto Z
bx:
	b4 = -2147483648
	goto by
bz:
	b5 = 0
	goto bA
aa:
	aP = 4
	goto ab
ac:
	Z = aP
	goto ad
ae:
	aa = Z
	goto af
ag:
	Fn3786(m, base.I64_extend_i32_u(aa))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+23)>>3))+uint32(_consts[73]))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[57]))))
	aQ = b8 * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[58])))
	dq = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[59])))
	if !(uint32(dq) <= uint32(ac)) {
		*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[58]))) = ac + b9
		dr = *(*int32)(unsafe.Add(a, _consts[60]))
		ds = 72
		*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(ac)>>4)))) = uint8(ds)
		p = ac
		goto m
	}
	dt = Fn3718(m, b9, 72)
	a = m.M
	p = dt
	goto m
n:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bB
	}
	cd = 0
bC:
	v = cd
	goto aj
bB:
	cd = -1
	goto bC
ak:
	ce = aS
	goto al
V:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	dL = *(*float64)(unsafe.Add(a, uint32(aV)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+base.I32_trunc_sat_f64_u(dL))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[70]))))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(int32(uint32(dD)>>4) & 1)
	goto j
W:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	goto j
Y:
	dA = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ch+dA)))
	if j == 0 {
		a6 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a6
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a6
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn3697(m, c+32, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
}
func Fn1832(m *base.Module) int32 {
	b := m.M
	var ah, a, l, ai, n, o, p, j, d, aj, ak, al, c, k, q, r int32
	var s, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, t int32
	var u, v, w, x, y, aE, z, A, e, f, aF, aG, B, C, g, h int64
	var aH, aI, D, E, F, G, aJ, aK, H, I, J, K, aL, aM, L, N int64
	var O, P, aN, aO, Q, R, aP, aQ, aR, aS, S, T, U, V, aT, aU int64
	var W, X, Y, Z, aV, aW, aa, i, ab, aX, aY, ac, ad, ae, aZ, a0 int64
	var a1, a2, a3, af, ag, a4, a5, a6, a7 int64
	ah = m.G0
	a = ah - 1088
	m.G0 = a
	l = *(*int32)(unsafe.Add(b, _consts[76]))
	if l != 0 {
		t = l
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, _consts[1]))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	o = 7
	p = int32(*(*uint16)(unsafe.Add(b, uint32(n<<1)+uint32(_consts[57]))))
	j = n * 12
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[58])))
	aj = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[59])))
	if uint32(aj) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[58]))) = d + p
	ak = *(*int32)(unsafe.Add(b, _consts[60]))
	*(*uint8)(unsafe.Add(b, uint32(ak+int32(uint32(d)>>4)))) = uint8(o)
	c = d
d:
	k = ai + c
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 281474977759232
	q = c + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto e
	}
	s = r
f:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(b, _consts[76])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(c)
	u = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = u
	v = 4679853540326244352
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = v
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = y
	aE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	Fn1822(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = 4678025052489252864
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	e = 4679852440814616576
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aG
	Fn1825(m, a+1072, a+560, a+544, a+528, a+512, 3)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 4678027251512508416
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	g = 4679852440814616576
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = g
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h
	aH = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aI
	Fn1825(m, a+1072, a+496, a+480, a+464, a+448, 3)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 4677890912070664192
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = E
	F = 4679852990570430464
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aK
	Fn1822(m, a+1072, a+432, a+416, a+400, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 4673038767257288704
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = I
	J = 4679850791547174912
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	aL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aM
	Fn1822(m, a+1072, a+384, a+368, a+352, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = 4678039346140413952
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	O = 4679851891058802688
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = P
	aN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aO
	Fn1822(m, a+1072, a+336, a+320, a+304, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = 4679850241791361024
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	aP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aQ
	as = 0
	aR = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aR
	aS = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aS
	Fn1822(m, a+1072, a+288, a+272, a+256, as)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 4678043744186925056
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	U = 4679851341302988800
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	aT = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aU
	Fn1822(m, a+1072, a+240, a+224, a+208, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	W = 4644900065679245312
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = X
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Z
	aV = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aW
	Fn1822(m, a+1072, a+192, a+176, a+160, 2)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aa = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aa
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	aX = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aY
	Fn1822(m, a+1072, a+144, a+128, a+112, 2)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4635329916471083008
	ax = *(*int32)(unsafe.Add(b, _consts[80]))
	if ax != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[80])) = 1
	ac = 4679802962791366656
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	Fn1778(m, a+1072, a+96)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4645322278144311296
	az = Fn1832(m)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(az)
	ae = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ae
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a3
	Fn1542(m, a+1008, a+80, a+64, a+48, 0)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = af
	ag = 4679802962791366656
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a7
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	Fn1822(m, a+1072, a+32, a+16, a, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[76]))
	t = aD
b:
	m.G0 = a + 1088
	return t
c:
	al = Fn3718(m, p, o)
	b = m.M
	c = al
	goto d
e:
	s = q
	goto f
a:
	return 0
}
func Fn1841(m *base.Module) int32 {
	b := m.M
	var ap, a, h, aq, i, j, k, g, e, ar, as, at, d, c, l, n int32
	var o, p, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, q int32
	var r, s, t, u, v, aN, w, x, y, z, aO, aP, A, B, C, f int64
	var D, aQ, aR, E, F, G, H, aS, aT, I, J, K, L, aU, aV, N int64
	var O, P, Q, aW, aX, R, S, T, U, aY, aZ, V, W, X, Y, a0 int64
	var a1, Z, aa, ab, ac, a2, a3, ad, ae, af, ag, a4, a5, ah, ai, aj int64
	var ak, a6, a7, al, am, a8, a9, an, ao, ba, bb, bc, bd int64
	_ = aJ
	ap = m.G0
	a = ap - 1072
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[81]))
	if h != 0 {
		q = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[57]))))
	g = i * 12
	e = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[58])))
	ar = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[59])))
	if uint32(ar) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[58]))) = e + k
	as = *(*int32)(unsafe.Add(b, _consts[60]))
	*(*uint8)(unsafe.Add(b, uint32(as+int32(uint32(e)>>4)))) = uint8(j)
	d = e
d:
	c = aq + d
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(l)
	n = d + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(b, _consts[81])) = d
	au = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(au)
	*(*int32)(unsafe.Add(b, uint32(c))) = 1048576
	av = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(av)
	r = 4679903568105308160
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = r
	s = 4677855727698575360
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = s
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(d)
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aN
	Fn1822(m, a+1008, a+608, a+592, a+576, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = 4677864523791597568
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = x
	y = 4679904667616935936
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aP
	Fn1822(m, a+1008, a+560, a+544, a+528, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 4658270127073001472
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = B
	C = 4679902468593680384
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = C
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f
	D = 4679903018349494272
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aR
	Fn1825(m, a+1008, a+512, a+496, a+480, a+464, 3)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 4677878817442758656
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = F
	G = 4679904117861122048
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = H
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aT
	Fn1822(m, a+1008, a+448, a+432, a+416, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	K = 4679905767128563712
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = L
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aV
	Fn1822(m, a+1008, a+400, a+384, a+368, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4677890912070664192
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = O
	P = 4679905217372749824
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = Q
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aX
	Fn1822(m, a+1008, a+352, a+336, a+320, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = S
	T = 4679906316884377600
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = U
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aZ
	Fn1822(m, a+1008, a+304, a+288, a+272, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = 4677903006698569728
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = W
	X = 4679900269570424832
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Y
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a1
	Fn1822(m, a+1008, a+256, a+240, a+224, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Z = 4677906305233453056
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aa
	ab = 4679900819326238720
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ac
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a3
	Fn1822(m, a+1008, a+208, a+192, a+176, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ad = 4677909603768336384
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ae
	af = 4679901369082052608
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	Fn1822(m, a+1008, a+160, a+144, a+128, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ah = 4677912902303219712
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ai
	aj = 4679901918837866496
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a7
	Fn1822(m, a+1008, a+112, a+96, a+80, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = al
	am = 7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = am
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a9
	Fn1797(m, a+1008, a+64, a+48)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4635329916471083008
	aI = *(*int32)(unsafe.Add(b, _consts[82]))
	if aI != 0 {
		goto g
	}
	aJ = Fn1840(m)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = an
	ao = 4679805161814622208
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ao
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bd
	*(*int64)(unsafe.Add(b, uint32(a))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	Fn1822(m, a+1008, a+32, a+16, a, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, _consts[81]))
	q = aM
b:
	m.G0 = a + 1072
	return q
c:
	at = Fn3718(m, k, j)
	b = m.M
	d = at
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bs, b, H, bt, bu, t, I, ag, g, u, J, ah, ai, aj, ak, K int32
	var al, L, k, am, an, ao, ap, v, N, l, aq, ar, as, O, P, at int32
	var au, av, aw, ax, w, bv, ay, Q, bw, bx, by, R, x, az, aA, bz int32
	var aB, y, S, bA, aC, T, aD, aE, n, aF, aG, e, aH, c, h, z int32
	var bB, U, o, aI, aJ, aK, aL, A, aM, bC, bD, aN, aO, p, V, bE int32
	var aP, bF, aQ, aR, bG, aS, B, bH, W, X, C, aT, aU, bI, D, Y int32
	var E, bJ, aV, q, aW, aX, bK, aY, aZ, bL, a0, Z, bM, bN, a1, aa int32
	var a2, a3, r, a4, bO, bP, ab, ac, ad, bQ, a5, bR, i, bS, a6, bT int32
	var bU, F, a7, bV, bW, a8, a9, ba, bb, bc, G, bX, ae, af, bY, bd int32
	var be, bZ, bf, bg, b0, bh, bi, b1, bj, bk, bl, b2 int32
	var bm, b3, b4, b5, b6, f, b7, b8, b9, bn, ca, cb, cc, cd, bo, bp int64
	var ce, cf, bq, cg, ch, ci, cj, ck, cl int64
	var cm, d, br, cn, co, s, j float64
	bs = m.G0
	b = bs - 256
	m.G0 = b
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = base.I32_wrap_i64(bm)
	if H == 7 {
		goto n
	}
	if H == 72 {
		goto o
	}
	if H != 33 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	Fn1575(m, b+192, b+48, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bu != 0 {
		goto p
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
f:
	m.G0 = b + 256
	return
a:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn1889(m, l0, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
	goto f
g:
	aH = base.I32_trunc_sat_f64_u(br)
	if aH == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = c + aH
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if z != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = br
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	U = bB * 20
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = U + o
	if t != 5 {
		goto r
	}
	if U < 1 {
		goto a
	}
	aJ = base.I32_trunc_sat_f64_u(d)
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto s
	}
	aL = aK
t:
	A = o
u:
	aM = c + A
	bC = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if bC != aL {
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aM+18))))
	if bD&255 == 5 {
		i = A
		goto b
	}
v:
	aN = A + 20
	if aN < aI {
		A = aN
		goto u
	}
	goto a
c:
	aF = (int32(uint32(n)>>15) ^ n) * -2048144777
	aG = (int32(uint32(aF)>>13) ^ aF) * -1028477379
	e = int32(uint32(aG)>>16) ^ aG
	goto g
w:
	R = J + g
	if J < 4 {
		y = g
		S = 374761393
		goto x
	}
	x = g
	az = 374761393
y:
	aA = x + 4
	bz = *(*int32)(unsafe.Add(a, uint32(u+4+x)))
	aB = base.I32_rotl(bz*-1028477379+az, int32(17)) * 668265263
	if x+8 <= R {
		x = aA
		az = aB
		goto y
	}
	y = aA
	S = aB
x:
	if R == y {
		T = S
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u+y)+4))
	aC = -1
	T = base.I32_rotl(bA&int32(int64(aC<<(uint((R-y)<<3)%32))^int64(aC))*-1028477379+S, int32(17)) * 668265263
z:
	aD = (int32(uint32(T)>>15) ^ T) * -2048144777
	aE = (int32(uint32(aD)>>13) ^ aD) * -1028477379
	e = int32(uint32(aE)>>16) ^ aE
	goto g
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	w = Fn1687(m, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	if w == -1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = ay + base.I32_trunc_sat_f64_u(cn)
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bw) <= uint32(w) {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(bx) <= uint32(w) {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b9 = *(*int64)(unsafe.Add(a, uint32(ay+by+w<<3)))
	if b9 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
n:
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_wrap_i64(f)
	if t == 5 {
		e = 0
		goto g
	}
	I = base.I32_trunc_sat_f64_u(d)
	ag = 2147483647
	if uint32(I) < uint32(ag) {
		goto A
	}
	g = ag
B:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(u+I)))
	if t != 67 {
		goto w
	}
	ah = 1
	ai = J << (uint(ah) % 32)
	if ah <= ai {
		goto C
	}
	n = 374761393
	goto c
e:
	return
A:
	g = I
	goto B
C:
	aj = ai + g
	ak = 0
	K = ak
	al = ak
	L = 374761393
	k = g + 2
D:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u+k+2))))
	an = int32(int64(am&255<<(uint(K)%32)) | int64(al))
	ao = K + 8
	if ao != 32 {
		v = ao
		N = an
		l = L
		goto E
	}
	ap = 0
	v = ap
	N = ap
	l = base.I32_rotl(an*-1028477379+L, int32(17)) * 668265263
E:
	aq = int32(uint32(am) >> 8)
	if aq == 0 {
		O = v
		P = N
		goto F
	}
	ar = int32(int64(aq<<(uint(v)%32)) | int64(N))
	as = v + 8
	if as == 32 {
		goto G
	}
	O = as
	P = ar
F:
	if aj <= k {
		goto H
	}
	av = O
	aw = P
	ax = l
I:
	K = av
	al = aw
	L = ax
	k = k + 2
	goto D
H:
	if O == 0 {
		n = l
		goto c
	}
	n = base.I32_rotl(P*-1028477379+l, int32(17)) * 668265263
	goto c
G:
	at = base.I32_rotl(ar*-1028477379+l, int32(17)) * 668265263
	au = 0
	if k < aj {
		av = au
		aw = au
		ax = at
		goto I
	}
	n = at
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
h:
	if bl == 0 {
		goto a
	}
	goto d
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto J
	}
	bj = 2147483647
K:
	if base.F64_ne(j, j) != 0 {
		goto L
	}
	bk = bj
M:
	bl = bk
	goto h
q:
	if t != 5 {
		goto N
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if a6 == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[83]))
	bU = *(*int32)(unsafe.Add(a, uint32(c+bT+z*24)+8))
	F = bU + c + 17
	a7 = a6
O:
	bV = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if bV != base.I32_trunc_sat_f64_u(d) {
		goto P
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bW&255 == 5 {
		goto d
	}
P:
	a8 = a7 + -1
	if a8 == 0 {
		goto a
	}
	F = F + 12
	a7 = a8
	goto O
b:
	if i == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-bS), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto i
	}
	bl = base.I32_trunc_sat_f64_s(j)
	goto h
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aO&8 != 0 {
		goto Q
	}
	if U < 1 {
		goto a
	}
	p = o
R:
	V = c + p
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if bE != e {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aP == base.I32_trunc_sat_f64_u(d) {
		i = p
		goto b
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(V+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	ca = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	bF = Fn3809(m, b+80, b+64)
	a = m.M
	if bF != 0 {
		i = p
		goto b
	}
S:
	aQ = p + 20
	if aQ < aI {
		p = aQ
		goto R
	}
	goto a
s:
	aL = aJ
	goto t
Q:
	if aO&32 == 0 {
		goto T
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	aR = b + 240
	bG = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*float64)(unsafe.Add(a, uint32(b+128)))
	B = aS + base.I32_trunc_sat_f64_u(co)
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	W = aS + bH
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+19)))
	C = X & 31
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	aU = int32(1) << (uint(X) % 32)
	if aU < 16 {
		D = bG
		goto j
	}
	if 15 < uint32(C) {
		goto U
	}
	s = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
V:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto k
	}
	D = base.I32_trunc_sat_f64_s(s)
j:
	Y = int32(int64(W) + int64(int32(20)<<(uint(X)%32)))
	if D == 0 {
		goto W
	}
	base.MemoryFill(m, Y, int32(0), D)
W:
	if aT < 1 {
		goto X
	}
	E = 0
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(W+E*20)))
	aV = bJ
Z:
	q = aV & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aU < 32769 {
		goto aa
	}
	aW = 2
	aX = Y + int32(uint32(q)>>(uint(aW)%32))*20 + q<<(uint(aW)%32)&12
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bK != 0 {
		goto l
	}
	aY = E + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	Z = aY
ab:
	if Z != aT {
		E = Z
		goto Y
	}
X:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = bo
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = bo
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bN = bM & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bN)
T:
	a1 = c + o
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+19)))
	a2 = int32(int64(a1) + int64(int32(20)<<(uint(aa)%32)))
	a3 = e
ac:
	r = a3 & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aa)%32) < 32769 {
		goto ad
	}
	a4 = 2
	bO = *(*int32)(unsafe.Add(a, uint32(a2+int32(uint32(r)>>(uint(a4)%32))*20+r<<(uint(a4)%32)&12)))
	ab = bO
ae:
	if ab == 0 {
		goto a
	}
	ac = o + -20 + ab*20
	ad = c + ac
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bQ != e {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a5 == base.I32_trunc_sat_f64_u(d) {
		i = ac
		goto b
	}
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	ce = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	bR = Fn3809(m, b+112, b+96)
	a = m.M
	if bR != 0 {
		i = ac
		goto b
	}
af:
	a3 = r + 1
	goto ac
k:
	bI = Fn3705(m, s)
	a = m.M
	D = bI
	goto j
U:
	s = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto V
ag:
	a0 = E + 1
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(a0)
	Z = a0
	goto ab
l:
	aV = q + 1
	goto Z
aa:
	aZ = Y + q>>3*20 + q<<1&14
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if bL == 0 {
		goto ag
	}
	goto l
ad:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(a2+r>>3*20+r<<1&14))))
	ab = bP
	goto ae
N:
	if z == 1 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[83]))
	ba = z * 24
	bb = a9 + ba
	bc = c + bb
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+6)))
	if 11 < uint32(G) {
		goto ah
	}
	if G == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ae = c + bX + 8
	af = 0
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bY == e {
		goto aj
	}
	bd = af + 1
	if G != bd {
		ae = ae + 12
		af = bd
		goto ai
	}
	goto a
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(c+bg+ba)+8))
	bh = c + b0 + bf*12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(bh+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(bi)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	cg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	b1 = Fn3809(m, b+160, b+144)
	a = m.M
	if b1 == 0 {
		goto a
	}
	goto d
aj:
	bf = af + 1
	bg = a9
	goto m
ah:
	be = Fn2061(m, bb, G, e)
	a = m.M
	if be == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[83]))
	bf = be
	bg = bZ
	goto m
J:
	bj = -2147483648
	goto K
L:
	bk = 0
	goto M
}
func Fn1921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, an, g, z, A, d, h, ao, ap, B, C, aq, ar, D, as, at float64
	var au, av, aw, ax, E, F, G, ay float64
	var i, az, aA, aB, aC, j, aD, aE, u, H, I, aF, aG, J, aH, aI int64
	var K, L, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, N int64
	var aW, aX, O, P, aY, aZ, Q, R, a0, a1, S, a2, a3, a4, a5, a6 int64
	var a7, a8, T, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, U, bk int64
	var bl, V, W, bm, bn, bo, bp, bq, br int64
	var bs, b, k, bt, bu, X, l, bv, bw, bx, by, bz, v, Y, bA, f int32
	var bB, bC, Z, aa, bD, ab, w, ac, bE, ad, c, e, ae, bF, n, af int32
	var bG, o, ag, bH, p, ah, bI, q, ai, bJ, r, aj, bK, s, ak, bL int32
	var x, bM, bN, bO, bP, bQ, bR, bS, al, bT, bU, bV, bW, y, am, bX int32
	t = float64(0)
	i = 0
	bs = m.G0
	b = bs - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k&-129 == 67 {
		d = t
		goto c
	}
	if k < 6 {
		d = t
		goto c
	}
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(an) == 0) != 0 {
		d = t
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	Fn1813(m, b+528, b+368, b+352)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(j) != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	if 1 < uint64(j+-1) {
		goto q
	}
	z = float64(0)
	d = base.F64_convert_i32_s(base.F64_gt(g, z) | base.F64_lt(g, z))
c:
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if u == 0 {
		goto r
	}
	f = base.F64_ne(d, float64(0))
d:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB != 9 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = bC + base.I32_trunc_sat_f64_u(ar)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto t
	}
	D = float64(0)
	N = 195
u:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = D
	bD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bD != 0 {
		goto e
	}
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	ab = b + 448
	w = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	ad = Fn3696(m, bE, 195)
	a = m.M
	c = ac + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	at = *(*float64)(unsafe.Add(a, uint32(b+224)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(at))+4)))
	if e&64 == w {
		n = w
		goto v
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	bF = 100
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bF)
	n = ae
v:
	if e&1 != 0 {
		goto w
	}
	o = n
x:
	if e&2 != 0 {
		goto y
	}
	p = o
z:
	if e&4 != 0 {
		goto A
	}
	q = p
B:
	if e&8 != 0 {
		goto C
	}
	r = q
D:
	if e&16 != 0 {
		goto E
	}
	s = r
F:
	if e&128 != 0 {
		goto G
	}
	x = s
H:
	if e&32 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	bM = 121
	*(*uint8)(unsafe.Add(a, uint32(c+x)+4)) = uint8(bM)
I:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_u(ad)
e:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(b)+472)))
	if S != 0 {
		goto i
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(av) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 0
j:
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if T != 0 {
		goto k
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
l:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn1812(m, b+528, b+176, b+160)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+528))
	al = base.I32_trunc_sat_f64_u(ax)
	if u != 0 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto g
	}
m:
	E = base.F64_convert_i32_u(al)
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(U+-1) {
		goto K
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
L:
	m.G0 = b + 544
	return
a:
	return
p:
	if k == 9 {
		goto M
	}
	A = float64(0)
N:
	d = A
	goto c
q:
	if base.B2i32(j == 0) != 0 {
		d = base.F64_convert_i32_s(int32(0))
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	bu = Fn3702(m, b+336)
	a = m.M
	d = base.F64_convert_i32_s(bu)
	goto c
M:
	A = float64(1)
	goto N
r:
	X = base.F64_ne(d, float64(0))
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = X
		goto d
	}
	if base.F64_eq(d, float64(0)) != 0 {
		f = X
		goto d
	}
	l = 1
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bv != 0 {
		f = l
		goto d
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		f = l
		goto d
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	I = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	Fn1813(m, b+432, b+320, b+304)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if bx != 6 {
		f = l
		goto d
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(ap) != 73800 {
		f = l
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(J+-1) {
		goto O
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto n
	}
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto L
n:
	K = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn1788(m, b+528, b+48, b+32, 132808088)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if v&-129 == 67 {
		goto f
	}
	if v < 6 {
		goto f
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Y = 0
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aq) != Y) == Y {
		goto f
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn1797(m, b+496, b+16, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto f
O:
	if J == 0 {
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	by = Fn3702(m, b+64)
	a = m.M
	if by == 0 {
		goto f
	}
	goto n
s:
	if f == 0 {
		goto e
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = 4676898053070782464
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	Fn1813(m, b+464, b+288, b+272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bO != 0 {
		goto e
	}
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto e
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	Fn1813(m, b+448, b+256, b+240)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto e
t:
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+22)))
	D = base.F64_convert_i32_s(aa)
	N = aV
	goto u
w:
	af = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	bG = 103
	*(*uint8)(unsafe.Add(a, uint32(c+n)+4)) = uint8(bG)
	o = af
	goto x
y:
	ag = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	bH = 105
	*(*uint8)(unsafe.Add(a, uint32(c+o)+4)) = uint8(bH)
	p = ag
	goto z
A:
	ah = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	bI = 109
	*(*uint8)(unsafe.Add(a, uint32(c+p)+4)) = uint8(bI)
	q = ah
	goto B
C:
	ai = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	bJ = 115
	*(*uint8)(unsafe.Add(a, uint32(c+q)+4)) = uint8(bJ)
	r = ai
	goto D
E:
	aj = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	bK = 117
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(bK)
	s = aj
	goto F
G:
	ak = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	bL = 118
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(bL)
	x = ak
	goto H
i:
	if S&4294967167 == 67 {
		goto j
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if a2&4294967167 != 67 {
		goto P
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
Q:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	goto j
P:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	Fn1517(m, b+528, b+208)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto Q
k:
	if T&4294967167 == 67 {
		goto l
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if a9&4294967167 != 67 {
		goto R
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
S:
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	goto l
R:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn1517(m, b+528, b+192)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto S
g:
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(bT+al)+23)) = uint8(bU)
	goto m
J:
	if u != 6 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(h) == 73800 {
		goto m
	}
	goto g
h:
	if base.I32_trunc_sat_f64_u(h) == 73800 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 9
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = E
	V = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn1788(m, b+528, b+128, b+112, 132808088)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if y&-129 == 67 {
		goto b
	}
	if y < 6 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+528))
	am = 0
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ay) != am) == am {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn1797(m, b+496, b+96, b+80)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
K:
	if U == 0 {
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bV = Fn3702(m, b+144)
	a = m.M
	if bV == 0 {
		goto b
	}
	goto h
	goto h
}
func Fn1930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, r, n, j, J, K, L, N, O, P, s, t, u, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, v, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, f, w, an, ao, ap, x, aq, ar, as, k, at int64
	var y, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var z, aJ, aK, A, aL, aM, aN, aO, aP, aQ, aR, aS, aT, B int64
	var aU, b, aV, o, aW, aX, aY, C, aZ, a0, a1, a2, a3, a4, D, a5 int32
	var p, g, d, a6, a7, a8, E, h, a9, ba, bb, F, bc, bd, be, bf int32
	var bg, bh, bi, G, q int32
	var bj, l, i, bk, H, bl, e, bm, bn, I float64
	c = 0
	aU = m.G0
	b = aU - 736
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
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV != 0 {
		goto k
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = r
k:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto f
	}
	if n != 7 {
		goto l
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto f
	}
l:
	o = base.I32_wrap_i64(n)
	if uint32(o+-1) < 2 {
		goto g
	}
	if o == 195 {
		goto g
	}
	if o != 67 {
		goto m
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	Fn1920(m, b+560, b+480, b+464, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
n:
	s = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	Fn1771(m, b+720, b+432)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY != 6 {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+720))
	C = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if C == 72 {
		goto p
	}
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	i = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = i
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	S = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	Fn1772(m, b+720, b+416, b+400)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = i
	if base.B2i32(C|128 == 195) == 0 {
		goto s
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	Fn1690(m, b+592, b+384, b+368)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
t:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn3655(m, b+640, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
r:
	H = base.F64_add(i, float64(1))
	if base.F64_lt(H, l) != 0 {
		i = H
		goto q
	}
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 736
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	bl = *(*float64)(unsafe.Add(a, uint32(b)+688))
	D = base.I32_trunc_sat_f64_u(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(D)
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	a5 = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	g = p + D
	d = a5
	e = float64(0)
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a6) <= uint32(d) {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a7) <= uint32(d) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int64)(unsafe.Add(a, uint32(p+a8+d<<3)))
	if am == 0 {
		goto c
	}
	if -1 < d {
		h = d
		goto v
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto w
	}
	E = 0
x:
	h = E
v:
	if 2147483646 < uint32(h) {
		goto h
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a9) <= uint32(h) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ba) <= uint32(h) {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+bb+h<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aK
z:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn3655(m, b+656, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
i:
	G = d + 1
	if G < d {
		goto A
	}
	q = G
B:
	I = base.F64_convert_i32_s(q)
	if base.F64_gt(l, I) != 0 {
		d = q
		e = I
		goto u
	}
	goto b
o:
	Fn3716(m, 42, 50552)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3716(m, 42, 4816)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	goto n
a:
	return
s:
	X = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	Fn1770(m, b+720, b+352, b+336)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	goto t
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	Fn1772(m, b+720, b+128, b+112)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(bm, float64(0)) != 0 {
		goto i
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = at
	if k == 0 {
		goto j
	}
	if k != 7 {
		goto C
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto j
	}
C:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn1770(m, b+720, b+96, b+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = e
	if base.I32_wrap_i64(k) != 6 {
		goto D
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn3655(m, b+592, b+64, b+48, b+32, b+16, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto i
w:
	E = -1
	goto x
h:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = e
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn1770(m, b+624, b+240, b+224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto z
y:
	if f&4398046511104 != 0 {
		F = b + 720
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
D:
	Fn3716(m, 42, 50584)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3716(m, 42, 50656)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	q = 2147483647
	goto B
}
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, s, n, j, R, S, T, U, V, W, t, u, v, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, w, ak, al, am, an, ao int64
	var ap, aq, ar, as, x, at, au, av, e, y, aw, ax, ay, z, az, aA int64
	var aB, A, aC, aD, aE, B, aF, aG, aH, aI, C, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, o, aS, aT, aU int64
	var aV, b, aW, p, aX, aY, aZ, D, a0, a1, a2, a3, a4, a5, a6, E int32
	var a7, q, g, d, a8, a9, ba, F, h, bb, bc, bd, G, be, bf, bg int32
	var bh, bi, H, r int32
	var bj, k, I, i, bk, J, K, L, bl, N, f, bm, O, P, Q, l float64
	c = 0
	aV = m.G0
	b = aV - 688
	m.G0 = b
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
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW != 0 {
		goto m
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l3))) = s
m:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto i
	}
	if n != 7 {
		goto n
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto i
	}
n:
	p = base.I32_wrap_i64(n)
	if uint32(p+-1) < 2 {
		goto j
	}
	if p == 195 {
		goto j
	}
	if p != 67 {
		goto o
	}
j:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	Fn1920(m, b+512, b+432, b+416, b+400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	t = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	Fn1771(m, b+672, b+384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ != 6 {
		goto q
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+672))
	D = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if D == 72 {
		goto r
	}
	I = float64(0)
	if base.F64_gt(k, I) == 0 {
		l = I
		goto d
	}
	i = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = i
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	X = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	Fn1772(m, b+672, b+368, b+352)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	if base.B2i32(D|128 == 195) == 0 {
		goto t
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	Fn1690(m, b+544, b+336, b+320)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
u:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = i
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	ar = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn3655(m, b+576, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(x+-1) {
		goto v
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+576))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
e:
	l = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 688
	return
k:
	l = float64(0)
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	bl = *(*float64)(unsafe.Add(a, uint32(b)+640))
	E = base.I32_trunc_sat_f64_u(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(E)
	N = float64(0)
	if base.F64_gt(k, N) == 0 {
		l = N
		goto d
	}
	a7 = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	g = q + E
	d = a7
	f = float64(0)
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a8) <= uint32(d) {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a9) <= uint32(d) {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int64)(unsafe.Add(a, uint32(q+ba+d<<3)))
	if av == 0 {
		goto f
	}
	if -1 < d {
		h = d
		goto x
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto y
	}
	F = 0
z:
	h = F
x:
	if 2147483646 < uint32(h) {
		goto l
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bb) <= uint32(h) {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bc) <= uint32(h) {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+bd+h<<3)))
	if e == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(e) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
h:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aG
B:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aI
C:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = f
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	Fn3655(m, b+672, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	aS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aS
	if 1 < uint64(o+-1) {
		goto D
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+592))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
	goto e
i:
	Fn3716(m, 42, 4816)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	goto p
a:
	return
q:
	Fn3716(m, 42, 25784)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = base.F64_add(i, float64(1))
	if base.F64_lt(L, k) != 0 {
		i = L
		goto s
	}
	goto k
t:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	Fn1770(m, b+672, b+304, b+288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	goto u
v:
	if x == 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	a4 = Fn3702(m, b+192)
	a = m.M
	if a4 != 0 {
		goto e
	}
	goto b
c:
	H = d + 1
	if H < d {
		goto E
	}
	r = H
F:
	Q = base.F64_convert_i32_s(r)
	if base.F64_gt(k, Q) == 0 {
		goto k
	}
	d = r
	f = Q
	goto w
g:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	goto h
f:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = f
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn1772(m, b+672, b+144, b+128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bm, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	aC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	Fn1770(m, b+608, b+112, b+96)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto C
y:
	F = -1
	goto z
l:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = f
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	Fn1770(m, b+592, b+176, b+160)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto B
A:
	if e&4398046511104 != 0 {
		G = b + 672
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto h
D:
	if o == 0 {
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	bi = Fn3702(m, b)
	a = m.M
	if bi != 0 {
		goto e
	}
	goto c
E:
	r = 2147483647
	goto F
}
func Fn2007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, h, be, K, w, L, bf, N, d, f, O, bg, i, P, bh int32
	var j, Q, bi, k, R, bj, l, S, bk, n, T, bl, o, U, bm, x int32
	var bn, V, bo, y, W, bp, X, e, g, Y, bq, p, Z, br, q, aa int32
	var bs, r, ab, bt, s, ac, bu, t, ad, bv, u, ae, bw, z, bx, by int32
	var af, ag, ah, ai, A, v, bz, bA, bB, B, c, bC, bD, C, bE, aj int32
	var ak, bF, bG, D, bH, al, am, bI, bJ, E, bK, an, ao, bL, bM, F int32
	var bN, ap, aq, bO, bP, G, bQ, ar, as, bR, bS, H, bT, at, au, bU int32
	var bV, I, bW, av, aw, bX, bY, J, bZ, ax, ay int32
	var b0, b1, b2, b3, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK float64
	var aL, aM, aN, aO float64
	var b4, b5, b6, b7, b8, b9, aP, aQ, ca, cb, aR, cc, cd, aS, aT, ce int64
	var cf, aU, cg, ch, aV, aW, ci, cj, aX, ck, cl, aY, aZ, cm, cn, a0 int64
	var co, cp, a1, a2, cq, cr, a3, cs, ct, a4, a5, cu, cv, a6, cw, cx int64
	var a7, a8, cy, cz, a9, cA, cB, ba, bb, cC, cD, bc, cE, cF int64
	bd = m.G0
	b = bd - 704
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&-129 == 67 {
		goto b
	}
	if h < 6 {
		goto b
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b0) == 0) != 0 {
		goto b
	}
	if h == 9 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	af = be
u:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	ah = 195
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[57]))))
	A = ag * 12
	v = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	if uint32(bz) <= uint32(v) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58]))) = v + ai
	bA = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(v)>>4)))) = uint8(ah)
	B = v
w:
	c = af + B
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aP
	aQ = 4677391733791653888
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aQ
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	Fn1813(m, b+672, b+400, b+384)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aR+-1) {
		goto x
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto k
	}
c:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	aT = 4677393932814909440
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	Fn1813(m, b+640, b+352, b+336)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(aU+-1) {
		goto y
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto l
	}
d:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	aW = 4677396131838164992
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	Fn1813(m, b+608, b+304, b+288)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aX+-1) {
		goto z
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto m
	}
e:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	aZ = 4677398330861420544
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	Fn1813(m, b+576, b+256, b+240)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(a0+-1) {
		goto A
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto n
	}
f:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = 4677400529884676096
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	Fn1813(m, b+544, b+208, b+192)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(a3+-1) {
		goto B
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto o
	}
g:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	a5 = 4677402728907931648
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	Fn1813(m, b+512, b+160, b+144)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(a6+-1) {
		goto C
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto p
	}
h:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = 4677404927931187200
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn1813(m, b+480, b+112, b+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(a9+-1) {
		goto D
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto q
	}
i:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	bb = 4677407126954442752
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn1813(m, b+448, b+64, b+48)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(bc+-1) {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto r
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(B)
s:
	m.G0 = b + 704
	return
b:
	Fn3716(m, 42, 52032)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b5
	Fn1938(m, b+688, b+416)
	a = m.M
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	K = base.I32_trunc_sat_f64_u(b1)
	if K != 0 {
		goto F
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	w = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	N = Fn3696(m, bf, 195)
	a = m.M
	d = L + N
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	b2 = *(*float64)(unsafe.Add(a, uint32(b)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(b2))+4)))
	if f&64 == w {
		i = w
		goto G
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	bg = 100
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bg)
	i = O
G:
	if f&1 != 0 {
		goto H
	}
	j = i
I:
	if f&2 != 0 {
		goto J
	}
	k = j
K:
	if f&4 != 0 {
		goto L
	}
	l = k
M:
	if f&8 != 0 {
		goto N
	}
	n = l
O:
	if f&16 != 0 {
		goto P
	}
	o = n
Q:
	if f&128 != 0 {
		goto R
	}
	x = o
S:
	if f&32 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	bn = 121
	*(*uint8)(unsafe.Add(a, uint32(d+x)+4)) = uint8(bn)
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	goto s
F:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(V+K))))
	if bo != 0 {
		af = V
		goto u
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	y = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	X = Fn3696(m, bp, 195)
	a = m.M
	e = W + X
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	b3 = *(*float64)(unsafe.Add(a, uint32(b+16)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(b3))+4)))
	if g&64 == y {
		p = y
		goto U
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	bq = 100
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bq)
	p = Y
U:
	if g&1 != 0 {
		goto V
	}
	q = p
W:
	if g&2 != 0 {
		goto X
	}
	r = q
Y:
	if g&4 != 0 {
		goto Z
	}
	s = r
aa:
	if g&8 != 0 {
		goto ab
	}
	t = s
ac:
	if g&16 != 0 {
		goto ad
	}
	u = t
ae:
	if g&128 != 0 {
		goto af
	}
	z = u
ag:
	if g&32 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	bx = 121
	*(*uint8)(unsafe.Add(a, uint32(e+z)+4)) = uint8(bx)
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	goto s
H:
	P = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	bh = 103
	*(*uint8)(unsafe.Add(a, uint32(d+i)+4)) = uint8(bh)
	j = P
	goto I
J:
	Q = j + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	bi = 105
	*(*uint8)(unsafe.Add(a, uint32(d+j)+4)) = uint8(bi)
	k = Q
	goto K
L:
	R = k + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	bj = 109
	*(*uint8)(unsafe.Add(a, uint32(d+k)+4)) = uint8(bj)
	l = R
	goto M
N:
	S = l + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	bk = 115
	*(*uint8)(unsafe.Add(a, uint32(d+l)+4)) = uint8(bk)
	n = S
	goto O
P:
	T = n + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	bl = 117
	*(*uint8)(unsafe.Add(a, uint32(d+n)+4)) = uint8(bl)
	o = T
	goto Q
R:
	U = o + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	bm = 118
	*(*uint8)(unsafe.Add(a, uint32(d+o)+4)) = uint8(bm)
	x = U
	goto S
V:
	Z = p + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	br = 103
	*(*uint8)(unsafe.Add(a, uint32(e+p)+4)) = uint8(br)
	q = Z
	goto W
X:
	aa = q + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	bs = 105
	*(*uint8)(unsafe.Add(a, uint32(e+q)+4)) = uint8(bs)
	r = aa
	goto Y
Z:
	ab = r + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	bt = 109
	*(*uint8)(unsafe.Add(a, uint32(e+r)+4)) = uint8(bt)
	s = ab
	goto aa
ab:
	ac = s + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	bu = 115
	*(*uint8)(unsafe.Add(a, uint32(e+s)+4)) = uint8(bu)
	t = ac
	goto ac
ad:
	ad = t + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	bv = 117
	*(*uint8)(unsafe.Add(a, uint32(e+t)+4)) = uint8(bv)
	u = ad
	goto ae
af:
	ae = u + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	bw = 118
	*(*uint8)(unsafe.Add(a, uint32(e+u)+4)) = uint8(bw)
	z = ae
	goto ag
a:
	return
v:
	bB = Fn3718(m, ai, ah)
	a = m.M
	B = bB
	goto w
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = 100
	*(*uint8)(unsafe.Add(a, uint32(c+C)+4)) = uint8(bE)
	aj = -1
	if aj < C {
		goto ai
	}
	ak = aj
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	goto c
x:
	if aR == 0 {
		goto c
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
	bD = Fn3702(m, b+368)
	a = m.M
	if bD == 0 {
		goto c
	}
	goto k
ai:
	ak = C
	goto aj
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = 103
	*(*uint8)(unsafe.Add(a, uint32(c+D)+4)) = uint8(bH)
	al = -1
	if al < D {
		goto ak
	}
	am = al
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	goto d
y:
	if aU == 0 {
		goto d
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	bG = Fn3702(m, b+320)
	a = m.M
	if bG == 0 {
		goto d
	}
	goto l
ak:
	am = D
	goto al
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 105
	*(*uint8)(unsafe.Add(a, uint32(c+E)+4)) = uint8(bK)
	an = -1
	if an < E {
		goto am
	}
	ao = an
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
	goto e
z:
	if aX == 0 {
		goto e
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	bJ = Fn3702(m, b+272)
	a = m.M
	if bJ == 0 {
		goto e
	}
	goto m
am:
	ao = E
	goto an
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = 109
	*(*uint8)(unsafe.Add(a, uint32(c+F)+4)) = uint8(bN)
	ap = -1
	if ap < F {
		goto ao
	}
	aq = ap
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
	goto f
A:
	if a0 == 0 {
		goto f
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	bM = Fn3702(m, b+224)
	a = m.M
	if bM == 0 {
		goto f
	}
	goto n
ao:
	aq = F
	goto ap
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = 115
	*(*uint8)(unsafe.Add(a, uint32(c+G)+4)) = uint8(bQ)
	ar = -1
	if ar < G {
		goto aq
	}
	as = ar
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
	goto g
B:
	if a3 == 0 {
		goto g
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	bP = Fn3702(m, b+176)
	a = m.M
	if bP == 0 {
		goto g
	}
	goto o
aq:
	as = G
	goto ar
p:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = 117
	*(*uint8)(unsafe.Add(a, uint32(c+H)+4)) = uint8(bT)
	at = -1
	if at < H {
		goto as
	}
	au = at
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	goto h
C:
	if a6 == 0 {
		goto h
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	bS = Fn3702(m, b+128)
	a = m.M
	if bS == 0 {
		goto h
	}
	goto p
as:
	au = H
	goto at
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = 118
	*(*uint8)(unsafe.Add(a, uint32(c+I)+4)) = uint8(bW)
	av = -1
	if av < I {
		goto au
	}
	aw = av
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	goto i
D:
	if a9 == 0 {
		goto i
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	bV = Fn3702(m, b+80)
	a = m.M
	if bV == 0 {
		goto i
	}
	goto q
au:
	aw = I
	goto av
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = 121
	*(*uint8)(unsafe.Add(a, uint32(c+J)+4)) = uint8(bZ)
	ax = -1
	if ax < J {
		goto aw
	}
	ay = ax
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	goto j
E:
	if bc == 0 {
		goto j
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	bY = Fn3702(m, b+32)
	a = m.M
	if bY == 0 {
		goto j
	}
	goto r
aw:
	ay = J
	goto ax
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, bu, b, c, e, bv, n, af, ag, i, bw, bx, by, ah, bz, ai int32
	var C, aj, j, D, ak, al, am, an, E, o, ao, F, ap, aq, ar, as int32
	var u, G, p, at, au, av, H, I, aw, ax, ay, az, aA, J, aB, v int32
	var aC, bA, aD, K, w, bB, aE, L, aF, aG, q, aH, aI, N, O, bC int32
	var aJ, P, bD, Q, d, aK, bE, k, bF, bG, bH, aL, aM, R, aN, l int32
	var S, aO, aP, aQ, aR, T, r, aS, U, aT, aU, aV, aW, x, V, s int32
	var aX, aY, aZ, W, X, a0, a1, a2, a3, a4, Y, a5, y, a6, bI, a7 int32
	var Z, z, bJ, a8, aa, a9, ba, t, bb, bc, ab, A, bd, be, bf, bK int32
	var bg, bL, bh, bi, bM, bj, bk, bN, bO, bP, bl, bQ, bR, ac, bS, bT int32
	var bU, ad, bV, bW, bm, bX, bY, bZ int32
	var bn, f, bo, b0, b1, b2, bp, b3, b4, b5, b6, b7, b8, g, bq, ae int64
	var b9, ca, cb, br int64
	var cc, B, cd, bs, ce, cf, h float64
	bt = 0
	bn = 0
	bu = m.G0
	b = bu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = c + base.I32_trunc_sat_f64_u(cc)
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv != 0 {
		goto o
	}
	Q = 1
p:
	*(*int32)(unsafe.Add(a, uint32(c+l2))) = Q
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ce))+6)) = uint16(Q)
a:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 112
	return
q:
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(cf)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d))))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	bE = Fn1564(m, b)
	a = m.M
	if aK == 0 {
		goto r
	}
	k = 0
s:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bF) <= uint32(k) {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bG) <= uint32(k) {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+bH+k<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
d:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aM = base.I32_wrap_i64(ae)
	if aM == 5 {
		ab = 0
		goto i
	}
	R = base.I32_trunc_sat_f64_u(h)
	aN = 2147483647
	if uint32(R) < uint32(aN) {
		goto u
	}
	l = aN
v:
	S = *(*int32)(unsafe.Add(a, uint32(c+R)))
	if aM != 67 {
		goto w
	}
	aO = 1
	aP = S << (uint(aO) % 32)
	if aO <= aP {
		goto x
	}
	t = 374761393
e:
	bb = (int32(uint32(t)>>15) ^ t) * -2048144777
	bc = (int32(uint32(bb)>>13) ^ bb) * -1028477379
	ab = int32(uint32(bc)>>16) ^ bc
i:
	A = c + bE + k*20
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	bf = base.I32_trunc_sat_f64_s(h)
y:
	*(*uint8)(unsafe.Add(a, uint32(A)+18)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bf
	bK = 14
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(bK)
	bg = k + 1
	if bg != aK {
		k = bg
		goto s
	}
r:
	if d == 0 {
		goto a
	}
	bL = 0
	bh = *(*int32)(unsafe.Add(a, _consts[87]))
	if bh == bL {
		goto a
	}
	bi = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bh) {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, _consts[88]))
	bj = int32(uint32(d) >> 5)
	bk = bM + bj&134217472 + bj&224
	ca = *(*int64)(unsafe.Add(a, uint32(bk)))
	cb = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ca&(int64(1)<<(uint(base.I64_extend_i32_u(bi))%64))&(cb^-1) == 0 {
		goto A
	}
z:
	bN = *(*int32)(unsafe.Add(a, _consts[89]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
A:
	bP = *(*int32)(unsafe.Add(a, _consts[60]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bi))))
	if bl == 7 {
		goto a
	}
	if bl == 246 {
		goto a
	}
	bQ = 7
	bR = *(*int32)(unsafe.Add(a, _consts[90]))
	ac = int32(uint32(d) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+ac))))
	switch bS + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
b:
	goto a
o:
	n = bt
	af = 1
	B = float64(0)
D:
	if -1 < n {
		i = n
		goto E
	}
	if base.F64_gt(B, float64(0)) != 0 {
		goto F
	}
	ag = 0
G:
	i = ag
E:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(B, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bw) <= uint32(i) {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bx) <= uint32(i) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+by+i<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 5 {
		N = 0
		goto l
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+96))
	C = base.I32_trunc_sat_f64_u(cd)
	aj = 2147483647
	if uint32(C) < uint32(aj) {
		goto J
	}
	j = aj
K:
	D = *(*int32)(unsafe.Add(a, uint32(c+C)))
	if ai != 67 {
		goto L
	}
	ak = 1
	al = D << (uint(ak) % 32)
	if ak <= al {
		goto M
	}
	q = 374761393
h:
	aH = (int32(uint32(q)>>15) ^ q) * -2048144777
	aI = (int32(uint32(aH)>>13) ^ aH) * -1028477379
	N = int32(uint32(aI)>>16) ^ aI
l:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	O = Fn1800(m, af, b+16, N, 14)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto m
	}
	if O == 0 {
		goto q
	}
	aJ = n + 1
	if aJ < n {
		goto N
	}
	P = aJ
O:
	bs = base.F64_convert_i32_s(P)
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(bs, base.F64_convert_i32_u(bD)) != 0 {
		n = P
		af = O
		B = bs
		goto D
	}
	Q = O
	goto p
F:
	ag = -1
	goto G
f:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	goto g
k:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = B
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn1770(m, b+96, b+48, b+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto m
	}
	goto I
H:
	if f&4398046511104 != 0 {
		ah = b + 80
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
m:
	return
J:
	j = C
	goto K
L:
	J = j + D
	if D < 4 {
		K = 374761393
		w = j
		goto P
	}
	aB = 374761393
	v = j
Q:
	aC = v + 4
	bA = *(*int32)(unsafe.Add(a, uint32(c+4+v)))
	aD = base.I32_rotl(bA*-1028477379+aB, int32(17)) * 668265263
	if v+8 <= J {
		aB = aD
		v = aC
		goto Q
	}
	K = aD
	w = aC
P:
	if J == w {
		L = K
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+w)+4))
	aE = -1
	L = base.I32_rotl(bB&int32(int64(aE<<(uint((J-w)<<3)%32))^int64(aE))*-1028477379+K, int32(17)) * 668265263
R:
	aF = (int32(uint32(L)>>15) ^ L) * -2048144777
	aG = (int32(uint32(aF)>>13) ^ aF) * -1028477379
	N = int32(uint32(aG)>>16) ^ aG
	goto l
M:
	am = j + al
	an = 0
	E = an
	o = j + 2
	ao = an
	F = 374761393
S:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+o+2))))
	aq = int32(int64(ap&255<<(uint(E)%32)) | int64(ao))
	ar = E + 8
	if ar != 32 {
		u = ar
		G = aq
		p = F
		goto T
	}
	as = 0
	u = as
	G = as
	p = base.I32_rotl(aq*-1028477379+F, int32(17)) * 668265263
T:
	at = int32(uint32(ap) >> 8)
	if at == 0 {
		H = u
		I = G
		goto U
	}
	au = int32(int64(at<<(uint(u)%32)) | int64(G))
	av = u + 8
	if av == 32 {
		goto V
	}
	H = av
	I = au
U:
	if am <= o {
		goto W
	}
	ay = H
	az = I
	aA = p
X:
	E = ay
	o = o + 2
	ao = az
	F = aA
	goto S
W:
	if H == 0 {
		q = p
		goto h
	}
	q = base.I32_rotl(I*-1028477379+p, int32(17)) * 668265263
	goto h
V:
	aw = base.I32_rotl(au*-1028477379+p, int32(17)) * 668265263
	ax = 0
	if o < am {
		ay = ax
		az = ax
		aA = aw
		goto X
	}
	q = aw
	goto h
N:
	P = 2147483647
	goto O
c:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	goto d
t:
	if g&4398046511104 != 0 {
		aL = b + 80
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
u:
	l = R
	goto v
w:
	Y = S + l
	if S < 4 {
		Z = 374761393
		z = l
		goto Y
	}
	a5 = 374761393
	y = l
Z:
	a6 = y + 4
	bI = *(*int32)(unsafe.Add(a, uint32(c+4+y)))
	a7 = base.I32_rotl(bI*-1028477379+a5, int32(17)) * 668265263
	if y+8 <= Y {
		a5 = a7
		y = a6
		goto Z
	}
	Z = a7
	z = a6
Y:
	if Y == z {
		aa = Z
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+z)+4))
	a8 = -1
	aa = base.I32_rotl(bJ&int32(int64(a8<<(uint((Y-z)<<3)%32))^int64(a8))*-1028477379+Z, int32(17)) * 668265263
aa:
	a9 = (int32(uint32(aa)>>15) ^ aa) * -2048144777
	ba = (int32(uint32(a9)>>13) ^ a9) * -1028477379
	ab = int32(uint32(ba)>>16) ^ ba
	goto i
x:
	aQ = aP + l
	aR = 0
	T = aR
	r = l + 2
	aS = aR
	U = 374761393
ab:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+r+2))))
	aU = int32(int64(aT&255<<(uint(T)%32)) | int64(aS))
	aV = T + 8
	if aV != 32 {
		x = aV
		V = aU
		s = U
		goto ac
	}
	aW = 0
	x = aW
	V = aW
	s = base.I32_rotl(aU*-1028477379+U, int32(17)) * 668265263
ac:
	aX = int32(uint32(aT) >> 8)
	if aX == 0 {
		W = x
		X = V
		goto ad
	}
	aY = int32(int64(aX<<(uint(x)%32)) | int64(V))
	aZ = x + 8
	if aZ == 32 {
		goto ae
	}
	W = aZ
	X = aY
ad:
	if aQ <= r {
		goto af
	}
	a2 = W
	a3 = X
	a4 = s
ag:
	T = a2
	r = r + 2
	aS = a3
	U = a4
	goto ab
af:
	if W == 0 {
		t = s
		goto e
	}
	t = base.I32_rotl(X*-1028477379+s, int32(17)) * 668265263
	goto e
ae:
	a0 = base.I32_rotl(aY*-1028477379+s, int32(17)) * 668265263
	a1 = 0
	if r < aQ {
		a2 = a1
		a3 = a1
		a4 = a0
		goto ag
	}
	t = a0
	goto e
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ah
	}
	bd = 2147483647
ai:
	if base.F64_ne(h, h) != 0 {
		goto aj
	}
	be = bd
ak:
	bf = be
	goto y
ah:
	bd = -2147483648
	goto ai
aj:
	be = 0
	goto ak
n:
	bZ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
C:
	if d&8191 != 0 {
		goto b
	}
	goto n
B:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[91]))
	ad = bU + ac*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if bV&8 == bT {
		bm = ac
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bm = bW
al:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bY = base.I32_rem_u_s(d-bm<<13, bX)
	if bY == 0 {
		goto n
	}
	goto b
	goto b
}
func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, ad, ae, af, ag, w, e, x, y, z, ah, ai, aj, ak, al, A int64
	var am, an, ao, f, B, C, ap, aq, ar, as, D, at, au, av, aw, ax int64
	var E, ay, az, aA, aB, aC, aD, aE, F, aF, aG, aH, aI, g, G, aJ int64
	var aK, aL, aM, H, aN, aO, aP, aQ, aR, I, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0 int64
	var a1, b, a2, a3, J, a4, c, K, a5, a6, a7, n, a8, a9, ba, L int32
	var bb, i, bc, N, o, p, q, bd, be, bf, j, r, O, P, bg, s int32
	var t, Q, R, bh, S, bi, bj, T, bk, U, bl, bm, bn, V, W, u int32
	var k, bo, bp, bq, br, h, bs, X, l, Y, bt, v, bu, bv, bw, Z int32
	var aa, bx, by, ab, bz, ac, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO float64
	d = 0
	a1 = m.G0
	b = a1 - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a2 != 11 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	Fn1582(m, b+576, b+416)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	bF = *(*float64)(unsafe.Add(a, uint32(b)+576))
	J = base.I32_trunc_sat_f64_u(bF)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(J)
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	Fn2185(m, b+576, b+400)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	bG = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bG))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = c + base.I32_trunc_sat_f64_u(bH)
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c+a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_sub(base.F64_convert_i32_u(a6), base.F64_convert_i32_s(a7))
	n = c + J
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(a8) < 2 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 < uint32(a9) {
		goto k
	}
j:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
b:
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	bb = Fn3821(m, b+384, b+368)
	a = m.M
	if 0 < bb {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	bI = *(*float64)(unsafe.Add(a, uint32(l0)))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = c + base.I32_trunc_sat_f64_u(bJ)
	bc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	o = N
	p = bc
	q = N
m:
	if o != q {
		goto n
	}
	j = p
	r = o
o:
	O = c + r
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P <= j {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = c + (bg + j<<3)
	t = j
p:
	f = *(*int64)(unsafe.Add(a, uint32(s)))
	if f != -1 {
		goto q
	}
	Q = t + 1
	if P != Q {
		s = s + 8
		t = Q
		goto p
	}
d:
	m.G0 = b + 592
	return
i:
	Fn3716(m, 42, 58632)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(c+ba)+8))
	if e == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		L = b + 576
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
r:
	Fn3716(m, 42, 52216)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3716(m, 42, 52216)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	Fn1581(m, b+576, b+352)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	bL = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bL))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[57]))))
	u = V * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	if uint32(bo) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58]))) = k + W
	bp = *(*int32)(unsafe.Add(a, _consts[60]))
	bq = 72
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(k)>>4)))) = uint8(bq)
	h = k
u:
	bs = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	l = X + h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	Y = h + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, X+Y, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(h)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	Fn1583(m, b+576, b+336, b+320)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto d
	}
	v = c + h
	bN = *(*float64)(unsafe.Add(a, uint32(l0)))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
v:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if bu == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bv == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+bw)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	if aI != 11 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bN))+8))
	if aa == 0 {
		goto g
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	bx = Fn2112(m, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(bx)
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	ab = Fn2113(m, b+288, b+272, b+256)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ab == -1 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+aa+ab<<2)))
	if ac == 0 {
		goto g
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(ac + -1)
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn2132(m, b+560, b+240, b+224, b+208)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
g:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn1583(m, b+576, b+192, b+176)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.F64_ne(bO, float64(0)) != 0 {
		goto v
	}
	goto d
n:
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(q)
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	bd = Fn2134(m, b+160, b+144, p)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	j = bd
	r = bf
	goto o
q:
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	Fn2186(m, b+576, b+128, b+112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.F64_eq(bK, float64(0)) != 0 {
		goto c
	}
	if al != 11 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bI))+8))
	if S == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	bi = Fn2112(m, b+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(bi)
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	T = Fn2113(m, b+80, b+64, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if T == -1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+S+T<<2)))
	if U == 0 {
		goto c
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(U + -1)
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn2132(m, b+560, b+32, b+16, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	o = bm
	p = t + 1
	q = r
	goto m
x:
	if f&4398046511104 != 0 {
		R = b + 576
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
t:
	br = Fn3718(m, W, 72)
	a = m.M
	h = br
	goto u
e:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	goto f
w:
	if g&4398046511104 != 0 {
		Z = b + 576
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
}
func Fn2391(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var x, a, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, g, O, P, Q, R, S, T, U, e, V, W, X, Y, Z, aa int32
	var ab, d int32
	var c, ac, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, i, j, aA, aB, aC, aD int64
	var aE, aF, k, aG, l, aH, aI, n, aJ, aK, o, aL, aM, p, aN, aO int64
	var h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, q, r, ba, bb, bc, bd, s, t, be, bf int64
	var u, bg, v, w, bh, bi, bj, bk, bl float64
	_, _ = A, B
	x = m.G0
	a = x - 2912
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(y-(a+864)) < 131073 {
		goto e
	}
	Fn1438(m, a+864)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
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
	A = 8
	ac = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ac
	B = 0
	ad = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	ae = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ae
	af = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	ag = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ah
	Fn2475(m, a+848, a+528, a+512, a+496)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	ai = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ai
	aj = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aj
	Fn2486(m, a+816, a+480, a+464)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = al
	Fn3828(m, a+832, a+448, 370960, 1717352)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = an
	F = Fn3808(m, a+432, 451880, 2)
	b = m.M
	if F == 0 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ap
	Fn3828(m, a+784, a+416, 370960, 1717424)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ar
	Fn3828(m, a+752, a+400, 371064, 1717496)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = at
	Fn3828(m, a+720, a+384, 370984, 1717568)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = az
	Fn2299(m, a+800, a+368, a+352, a+336)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = i
	j = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	aA = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aB
	Fn2482(m, a+656, a+320, a+304)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aD
	L = Fn3808(m, a+288, 451888, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 195
	if L != 0 {
		goto i
	}
	u = float64(451880)
j:
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = u
	d = a + 784
b:
	be = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bf
	m.G0 = a + 2912
	return
a:
	return
h:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aF
	Fn3828(m, a+624, a+272, 370960, 1717640)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = k
	aG = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aG
	g = base.I32_wrap_i64(k)
	if g < 6 {
		goto c
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bg) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = l
	aH = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aI
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	Fn1776(m, a+784, a+256, a+240)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = o
	aL = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aM
	p = 4690120642467463168
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	Fn1721(m, a+768, a+224, a+208)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aO
	Fn3828(m, a+752, a+192, 370984, 1717712)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = h
	aP = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aP
	if 1 < uint64(h+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+752))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto d
	}
f:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aT
	Fn2382(m, a+720, a+160)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if aU != 1 {
		goto g
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if aV != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 1
	bh = *(*float64)(unsafe.Add(b, uint32(a)+768))
	bi = *(*float64)(unsafe.Add(b, uint32(a)+720))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_add(bh, bi)
m:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a3
	Fn2482(m, a+576, a+112, a+96)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = a + 704
	V = *(*int32)(unsafe.Add(b, uint32(a)+584))
	if V != 0 {
		d = e
		goto b
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.I32_trunc_sat_f64_u(bj) != 0 {
		d = e
		goto b
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a5
	a6 = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a6
	a7 = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a7
	Fn2482(m, a+560, a+80, a+64)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(a)+568))
	if X != 0 {
		d = e
		goto b
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.I32_trunc_sat_f64_u(bk) != 0 {
		d = e
		goto b
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a9
	Fn3828(m, a+624, a+48, 370960, 1717784)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = r
	ba = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	Fn2482(m, a+544, a+32, a+16)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if aa != 0 {
		goto n
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto o
	}
n:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a))) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bd
	Fn3828(m, a+624, a, 370960, 1717856)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = s
	d = a + 784
	goto b
i:
	u = float64(451896)
	goto j
c:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aK
	goto k
d:
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 0
	goto f
l:
	if h == 0 {
		goto d
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aR
	R = Fn3702(m, a+176)
	b = m.M
	if R != 0 {
		goto f
	}
	goto d
g:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aZ
	Fn1985(m, a+704, a+144, a+128)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
o:
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = 4690664488406351872
	d = a + 784
	goto b
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fk, b, aF, fl, fm, bL, bM, aG, fn, fo, aH, bN, J, aI, aJ, bO int32
	var bP, aK, as, aL, fp, fq, bQ, bR, aM, fr, fs, aN, bS, K, aO, aP int32
	var bT, bU, bV, L, aQ, ft, fu, bW, bX, aR, fv, fw, aS, bY, N, aT int32
	var aU, bZ, b0, b1, aV, fx, fy, b2, b3, aW, fz, fA, aX, b4, O, aY int32
	var aZ, b5, b6, a0, a1, fB, fC, b7, b8, a2, fD, fE, a3, b9, P, a4 int32
	var a5, ca, cb, a6, cc, cd, ce, cf, a7, a8, a9, q, h, B, at, x int32
	var cg, ch, ci, z, cj, fF, Q, ck, cl, cm, cn, ba, fG, R, co, fH int32
	var cp, S, T, U, bb, bc, bd, be, bf, fI, fJ, cq, cr, bg, fK, fL int32
	var bh, cs, V, bi, bj, ct, cu, bk, fM, fN, fO, cv, fP, W, cw, cx int32
	var cy, cz, C, fQ, fR, fS, fT, cA, fU, X, cB, cC, fV, Y, cD, cE int32
	var cF, cG, cH, cI, fW, cJ, Z, cK, cL, cM, cN, cO, D, au, cP, fX int32
	var fY, cQ, aa, cR, cS, bl, cT, cU, cV, av, cW, fZ, ab, cX, cY, cZ int32
	var c0, c1, i, c2, c3, c4, c5, ac, f0, ad, c6, c7, f1, ae, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, E, di, bm, bn, f2, af, dj, dk int32
	var f3, dl, ag, dm, f4, dn, ah, do, f5, dp, ai, dq, dr, ds, dt, du int32
	var F, dv, dw, j, f6, c, dx, dy, dz, dA, aj, dB, f7, ak, dC, dD int32
	var dE, dF int32
	var f8, bo, dG, dH, dI, dJ, f9, bp, dK, dL, dM, dN, ga, bq, dO, dP int64
	var dQ, dR, gb, br, dS, dT, dU, dV, dW, gc, bs, dX, dY, dZ, d0, d1 int64
	var bt, aw, ax, r, l, n, s, d, d2, d3, gd, d4, ge, d5, d6, gf int64
	var gg, d7, d8, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, al int64
	var am, an, ao, bu, bv, bw, bx, by, bz, gu, bA, d9, ea, eb, ec, gv int64
	var ed, t, ee, gw, gx, ay, az, gy, gz, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, gA, ep, eq, gB, bB, er, u, es, gC, gD, aA, aB, gE int64
	var gF, et, aC, eu, ev, gG, ew, gH, ex, ey, gI, gJ, ez, eA, gK, gL int64
	var gM, gN, o, g, eB, gO, gP, G, A, bC, eC, eD, gQ, eE, gR, eF int64
	var gS, gT, eG, eH, eI, y, p, bD, eJ, eK, eL, gU, eM, gV, eN, eO int64
	var eP, gW, gX, eQ, v, eR, gY, gZ, aD, aE, eS, eT, g0, eU, g1, eV int64
	var eW, g2, eX, g3, g4, bE, bF, bG, bH, e, bI, eY, eZ, e0, g5, g6 int64
	var e1, e2, g7, g8, g9, ha, hb, hc, e3, e4, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, w, k, f, bJ, e5, e6, e7, e8, hn, ho, e9, fa int64
	var hp, hq, ap, aq, hr, hs, ht, hu, fb, fc, hv, fd, hw, fe, ff, hx int64
	var hy, fg, fh, hz, hA, hB, hC, H, I int64
	var bK, fi, fj, ar float64
	fk = m.G0
	b = fk - 416
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aF == fl {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF + 1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aK = fm
D:
	as = 0
	switch aK + -46 {
	case 0:
		b1 = as
		goto l
	default:
		a7 = aK
		a8 = as
		a9 = as
		bt = 0
	case 2:
		goto E
	}
m:
	aw = 0
	q = a7
	h = as
	B = a8
	at = a9
	ax = bt
	r = 4611404543450677248
	l = aw
	n = aw
	s = aw
	x = 0
	d = aw
n:
	cg = q + -48
	if uint32(cg) < 10 {
		ci = q
		goto o
	}
	ch = q | 32
	if q == 46 {
		goto F
	}
	if 5 < uint32(ch+-97) {
		goto p
	}
F:
	if q != 46 {
		ci = ch
		goto o
	}
	if B != 0 {
		goto p
	}
	bb = h
	bc = 1
	bd = at
	bu = d
	bv = r
	bw = l
	bx = n
	by = s
	be = x
	bz = d
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if bf == fI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	q = fJ
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
C:
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bo = f8 + base.I64_extend_i32_s(bL-bM)
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dG == 0 {
		goto I
	}
	if dG <= bo {
		aH = bL
		bN = bM
		goto J
	}
I:
	aG = Fn2449(m, l1)
	a = m.M
	if -1 < aG {
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aH = fn
	bN = fo
J:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aH
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bo + base.I64_extend_i32_s(bN-aH)
	bP = -1
L:
	aK = bP
	goto D
K:
	dH = bo + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dI == 0 {
		aJ = aI
		goto q
	}
	dJ = dI - dH
	if base.I64_extend_i32_s(aI-J) <= dJ {
		aJ = aI
		goto q
	}
	aJ = J + base.I32_wrap_i64(dJ)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aJ
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dH + base.I64_extend_i32_s(bO-J)
	if uint32(bO) < uint32(J) {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(J+-1))) = uint8(aG)
M:
	bP = aG
	goto L
r:
	a7 = cd
	a8 = ce
	a9 = cf
	bt = 0
	goto m
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aV == fx {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV + 1
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	a0 = fy
O:
	if a0 == 48 {
		goto P
	}
	cd = a0
	ce = 1
	cf = b1
	goto r
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aL == fp {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bV = fq
R:
	L = bV
s:
	if L == 48 {
		goto S
	}
	if L != 46 {
		goto T
	}
	b1 = 1
	goto l
Q:
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bp = f9 + base.I64_extend_i32_s(bQ-bR)
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dK == 0 {
		goto U
	}
	if dK <= bp {
		aN = bQ
		bS = bR
		goto V
	}
U:
	aM = Fn2449(m, l1)
	a = m.M
	if -1 < aM {
		goto W
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aN = fr
	bS = fs
V:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aN
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bp + base.I64_extend_i32_s(bS-aN)
	bU = -1
X:
	bV = bU
	goto R
W:
	dL = bp + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dM == 0 {
		aP = aO
		goto t
	}
	dN = dM - dL
	if base.I64_extend_i32_s(aO-K) <= dN {
		aP = aO
		goto t
	}
	aP = K + base.I32_wrap_i64(dN)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aP
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dL + base.I64_extend_i32_s(bT-K)
	if uint32(bT) < uint32(K) {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(K+-1))) = uint8(aM)
Y:
	bU = aM
	goto X
T:
	cd = L
	ce = 0
	cf = 1
	goto r
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aQ != ft {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ + 1
		fu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
		L = fu
		goto s
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bq = ga + base.I64_extend_i32_s(bW-bX)
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dO == 0 {
		goto Z
	}
	if dO <= bq {
		aS = bW
		bY = bX
		goto aa
	}
Z:
	aR = Fn2449(m, l1)
	a = m.M
	if -1 < aR {
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aS = fv
	bY = fw
aa:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aS
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bq + base.I64_extend_i32_s(bY-aS)
	b0 = -1
ac:
	L = b0
	goto s
ab:
	dP = bq + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dQ == 0 {
		aU = aT
		goto u
	}
	dR = dQ - dP
	if base.I64_extend_i32_s(aT-N) <= dR {
		aU = aT
		goto u
	}
	aU = N + base.I32_wrap_i64(dR)
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aU
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dP + base.I64_extend_i32_s(bZ-N)
	if uint32(bZ) < uint32(N) {
		goto ad
	}
	*(*uint8)(unsafe.Add(a, uint32(N+-1))) = uint8(aR)
ad:
	b0 = aR
	goto ac
N:
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	br = gb + base.I64_extend_i32_s(b2-b3)
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dS == 0 {
		goto ae
	}
	if dS <= br {
		aX = b2
		b4 = b3
		goto af
	}
ae:
	aW = Fn2449(m, l1)
	a = m.M
	if -1 < aW {
		goto ag
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = fz
	b4 = fA
af:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = br + base.I64_extend_i32_s(b4-aX)
	b6 = -1
ah:
	a0 = b6
	goto O
ag:
	dT = br + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dU == 0 {
		aZ = aY
		goto v
	}
	dV = dU - dT
	if base.I64_extend_i32_s(aY-O) <= dV {
		aZ = aY
		goto v
	}
	aZ = O + base.I32_wrap_i64(dV)
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aZ
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dT + base.I64_extend_i32_s(b5-O)
	if uint32(b5) < uint32(O) {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(O+-1))) = uint8(aW)
ai:
	b6 = aW
	goto ah
P:
	dW = 0
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if a1 == fB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1 + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a6 = fC
al:
	d1 = dW + -1
	if a6 == 48 {
		dW = d1
		goto aj
	}
	cc = 1
	a7 = a6
	a8 = cc
	a9 = cc
	bt = d1
	goto m
ak:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bs = gc + base.I64_extend_i32_s(b7-b8)
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dX == 0 {
		goto am
	}
	if dX <= bs {
		a3 = b7
		b9 = b8
		goto an
	}
am:
	a2 = Fn2449(m, l1)
	a = m.M
	if -1 < a2 {
		goto ao
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a3 = fD
	b9 = fE
an:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a3
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bs + base.I64_extend_i32_s(b9-a3)
	cb = -1
ap:
	a6 = cb
	goto al
ao:
	dY = bs + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dZ == 0 {
		a5 = a4
		goto w
	}
	d0 = dZ - dY
	if base.I64_extend_i32_s(a4-P) <= d0 {
		a5 = a4
		goto w
	}
	a5 = P + base.I32_wrap_i64(d0)
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a5
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dY + base.I64_extend_i32_s(ca-P)
	if uint32(ca) < uint32(P) {
		goto aq
	}
	*(*uint8)(unsafe.Add(a, uint32(P+-1))) = uint8(a2)
aq:
	cb = a2
	goto ap
p:
	if at != 0 {
		goto ar
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gv < 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -1
	if l5 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -2
	if B == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -3
h:
	cv = b + 96
	fP = m.G0
	W = fP - 16
	m.G0 = W
	ed = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	t = ed & 9223372036854775807
	if 9214364837600034815 < uint64(t+-4503599627370496) {
		goto at
	}
	ay = int64(uint64(t)>>4) + 4323455642275676160
	az = t << 60
i:
	*(*int64)(unsafe.Add(a, uint32(cv))) = az
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = ay | ed&int64(-9223372036854775807-1)
	m.G0 = W + 16
	gy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	H = gz
	I = gy
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	m.G0 = b + 416
	return
o:
	if 57 < q {
		goto au
	}
	z = cg
av:
	if 7 < d {
		goto aw
	}
	T = z + h<<4
	al = r
	am = l
	an = n
	ao = s
	U = x
e:
	bb = T
	bc = B
	bd = 1
	bu = ax
	bv = al
	bw = am
	bx = an
	by = ao
	be = U
	bz = d + 1
	goto G
au:
	z = ci + -87
	goto av
aw:
	if 29 < uint64(d) {
		goto ax
	}
	cj = b + 48
	fF = m.G0
	Q = fF - 16
	m.G0 = Q
	if z != 0 {
		goto ay
	}
	d2 = 0
	d5 = d2
	d6 = d2
az:
	*(*int64)(unsafe.Add(a, uint32(cj))) = d5
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = d6
	m.G0 = Q + 16
	Fn3870(m, b+32, s, r, 0, 4610278643543834624)
	a = m.M
	ba = 16
	gf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn3870(m, b+ba, gf, gg, d7, d8)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fG = m.G0
	R = fG - ba
	m.G0 = R
	Fn3872(m, R, gh, gi, l, n)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(R)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gj
	m.G0 = R + ba
	gl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gm = *(*int64)(unsafe.Add(a, uint32(b)))
	T = h
	al = d8
	am = gm
	an = gl
	ao = d7
	U = x
	goto e
ax:
	if z == 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	if x != 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	Fn3870(m, b+80, s, r, 0, 4611123068473966592)
	a = m.M
	co = b + 64
	gn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fH = m.G0
	cp = 16
	S = fH - cp
	m.G0 = S
	Fn3872(m, S, gn, gp, l, n)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(S)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(co))) = gr
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = gq
	m.G0 = S + cp
	gs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	T = h
	al = r
	am = gt
	an = gs
	ao = s
	U = 1
	goto e
ay:
	ck = 31
	cl = z >> (uint(ck) % 32)
	cm = z ^ cl - cl
	d3 = 0
	cn = base.I32_clz(cm) ^ ck
	Fn3887(m, Q, base.I64_extend_i32_u(cm), d3, 112-cn)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if z < 0 {
		goto aA
	}
	d4 = d3
aB:
	ge = *(*int64)(unsafe.Add(a, uint32(Q)))
	d5 = ge
	d6 = base.I64_extend_i32_u(cn)<<48 + (gd ^ 281474976710656) + 4611404543450677248 | d4
	goto az
aA:
	d4 = int64(-9223372036854775807 - 1)
	goto aB
H:
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bA = gu + base.I64_extend_i32_s(cq-cr)
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if d9 == 0 {
		goto aC
	}
	if d9 <= bA {
		bh = cq
		cs = cr
		goto aD
	}
aC:
	bg = Fn2449(m, l1)
	a = m.M
	if -1 < bg {
		goto aE
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bh = fK
	cs = fL
aD:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bh
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bA + base.I64_extend_i32_s(cs-bh)
	cu = -1
aF:
	q = cu
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
aE:
	ea = bA + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if eb == 0 {
		bj = bi
		goto y
	}
	ec = eb - ea
	if base.I64_extend_i32_s(bi-V) <= ec {
		bj = bi
		goto y
	}
	bj = V + base.I32_wrap_i64(ec)
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bj
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = ea + base.I64_extend_i32_s(ct-V)
	if uint32(ct) < uint32(V) {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(V+-1))) = uint8(bg)
aG:
	cu = bg
	goto aF
ar:
	if 7 < d {
		C = h
		goto z
	}
	ef = 0
	eg = (ef - d) & 7
	if base.B2i32(eg == ef) == 0 {
		goto aH
	}
	cz = h
	el = d
aI:
	if uint64(d+-1) < 7 {
		C = cz
		goto z
	}
	em = el + -8
aJ:
	en = em + 8
	if en != 0 {
		em = en
		goto aJ
	}
	C = 0
z:
	if q&-33 != 80 {
		goto aK
	}
	eo = Fn2456(m, l1, l5)
	a = m.M
	if eo != int64(-9223372036854775807-1) {
		bB = eo
		goto A
	}
	if l5 == 0 {
		goto aL
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if -1 < gA {
		goto B
	}
aM:
	bB = 0
A:
	if C != 0 {
		goto aN
	}
	cA = b + 112
	fU = m.G0
	X = fU - 16
	m.G0 = X
	er = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	u = er & 9223372036854775807
	if 9214364837600034815 < uint64(u+-4503599627370496) {
		goto aO
	}
	aA = int64(uint64(u)>>4) + 4323455642275676160
	aB = u << 60
j:
	*(*int64)(unsafe.Add(a, uint32(cA))) = aB
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = aA | er&int64(-9223372036854775807-1)
	m.G0 = X + 16
	gE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	H = gF
	I = gE
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fM - fN)
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fO
	goto h
as:
	if l5 != 0 {
		goto h
	}
	goto x
at:
	if !(uint64(t) < 9218868437227405312) {
		ay = int64(uint64(t)>>4) | 9223090561878065152
		az = t << 60
		goto i
	}
	if base.B2i32(t == 0) != 0 {
		ee = 0
		ay = ee
		az = ee
		goto i
	}
	cw = base.I32_wrap_i64(base.I64_clz(t))
	Fn3887(m, W, t, 0, cw+49)
	a = m.M
	gw = *(*int64)(unsafe.Add(a, uint32(W)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(W)))
	ay = base.I64_extend_i32_u(15361-(cw+117)&127)<<48 | (gw ^ 281474976710656)
	az = gx
	goto i
aH:
	cx = h
	eh = d
	ei = eg
aP:
	ej = eh + 1
	cy = cx << 4
	ek = ei + -1
	if ek != 0 {
		cx = cy
		eh = ej
		ei = ek
		goto aP
	}
	cz = cy
	el = ej
	goto aI
B:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fT + -1
	goto aM
aK:
	eq = 0
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gB < eq {
		bB = eq
		goto A
	}
	goto B
aL:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = ep
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fQ - fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fS
	H = ep
	I = 0
	goto a
aN:
	if B != 0 {
		goto aQ
	}
	et = d
aR:
	aC = et<<2 + bB + -32
	if aC <= base.I64_extend_i32_u(0-l3) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 68
	cC = b + 160
	fV = m.G0
	Y = fV - 16
	m.G0 = Y
	if l4 != 0 {
		goto aT
	}
	eu = 0
	ex = eu
	ey = eu
aU:
	*(*int64)(unsafe.Add(a, uint32(cC))) = ex
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = ey
	m.G0 = Y + 16
	gI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ez = -1
	eA = 9223090561878065151
	Fn3870(m, b+144, gI, gJ, ez, eA)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn3870(m, b+128, gK, gL, ez, eA)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	H = gN
	I = gM
	goto a
aO:
	if !(uint64(u) < 9218868437227405312) {
		aA = int64(uint64(u)>>4) | 9223090561878065152
		aB = u << 60
		goto j
	}
	if base.B2i32(u == 0) != 0 {
		es = 0
		aA = es
		aB = es
		goto j
	}
	cB = base.I32_wrap_i64(base.I64_clz(u))
	Fn3887(m, X, u, 0, cB+49)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(X)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(X)))
	aA = base.I64_extend_i32_u(15361-(cB+117)&127)<<48 | (gC ^ 281474976710656)
	aB = gD
	goto j
aS:
	if aC < base.I64_extend_i32_s(l3+-226) {
		goto aV
	}
	if C < 0 {
		bl = C
		y = l
		p = n
		bD = aC
		goto aW
	}
	cH = C
	o = l
	g = n
	eB = aC
aX:
	cI = b + 400
	fW = m.G0
	cJ = 16
	Z = fW - cJ
	m.G0 = Z
	Fn3872(m, Z, o, g, 0, -4611967493404098560)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = gP
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = gO
	m.G0 = Z + cJ
	G = 0
	A = 4611123068473966592
	bC = g & 9223372036854775807
	eC = 9223090561878065152
	if bC == eC {
		goto aY
	}
	cK = base.B2i32(uint64(eC) < uint64(bC))
aZ:
	if cK != 0 {
		D = 34165344
		goto b
	}
	if base.B2i32(G|o|(4611123068473966592|bC) == 0) == 0 {
		goto a0
	}
	D = 34165352
b:
	eD = *(*int64)(unsafe.Add(a, uint32(D)))
	if eD&4294967296 == 0 {
		goto a1
	}
	au = base.I32_wrap_i64(eD)
a2:
	cP = b + 384
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	fX = base.B2i32(-1 < au)
	if -1 < au {
		goto a3
	}
	eE = o
a4:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if -1 < au {
		goto a5
	}
	eF = g
a6:
	fY = m.G0
	cQ = 16
	aa = fY - cQ
	m.G0 = aa
	Fn3872(m, aa, o, g, eE, eF)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	gT = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = gT
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gS
	m.G0 = aa + cQ
	cR = cH << 1
	cS = cR | fX
	eG = eB + -1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if -1 < cR {
		cH = cS
		o = eI
		g = eH
		eB = eG
		goto aX
	}
	bl = cS
	y = eI
	p = eH
	bD = eG
aW:
	eJ = bD + base.I64_extend_i32_u(32-l3)
	cT = base.I32_wrap_i64(eJ)
	cU = 0
	if cU < cT {
		goto a7
	}
	cV = cU
a8:
	if eJ < base.I64_extend_i32_u(l2) {
		goto a9
	}
	av = l2
ba:
	if uint32(av) < 113 {
		goto bb
	}
	cW = b + 368
	fZ = m.G0
	ab = fZ - 16
	m.G0 = ab
	if l4 != 0 {
		goto bc
	}
	eK = 0
	eN = eK
	eO = eK
bd:
	*(*int64)(unsafe.Add(a, uint32(cW))) = eN
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = eO
	m.G0 = ab + 16
	eP = 0
	gW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	gX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	bE = eP
	bF = gW
	bG = gX
	bH = eP
be:
	dc = b + 320
	e = 0
	bI = p & 9223372036854775807
	eY = 9223090561878065152
	if bI == eY {
		goto bf
	}
	dd = base.B2i32(uint64(eY) < uint64(bI))
bg:
	if dd != 0 {
		E = 34165344
		goto c
	}
	if base.B2i32(e|y|(0|bI) == 0) == 0 {
		goto bh
	}
	E = 34165352
c:
	eZ = *(*int64)(unsafe.Add(a, uint32(E)))
	if eZ&4294967296 == 0 {
		goto bi
	}
	di = base.I32_wrap_i64(eZ)
bj:
	bm = base.B2i32(bl&1 == 0) & (base.B2i32(uint32(av) < 32) & base.B2i32(di != 0))
	bn = bl | bm
	f2 = m.G0
	af = f2 - 16
	m.G0 = af
	if bn != 0 {
		goto bk
	}
	e0 = 0
	e1 = e0
	e2 = e0
bl:
	*(*int64)(unsafe.Add(a, uint32(dc))) = e1
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = e2
	m.G0 = af + 16
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	Fn3870(m, b+304, bG, bF, g7, g8)
	a = m.M
	dk = b + 272
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f3 = m.G0
	dl = 16
	ag = f3 - dl
	m.G0 = ag
	Fn3872(m, ag, g9, ha, bE, bH)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = hc
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = hb
	m.G0 = ag + dl
	if bm != 0 {
		goto bm
	}
	e3 = y
bn:
	if bm != 0 {
		goto bo
	}
	e4 = p
bp:
	Fn3870(m, b+288, bG, bF, e3, e4)
	a = m.M
	dm = b + 256
	hd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	he = *(*int64)(unsafe.Add(a, uint32(b)+296))
	hf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	hg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	f4 = m.G0
	dn = 16
	ah = f4 - dn
	m.G0 = ah
	Fn3872(m, ah, hd, he, hf, hg)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	hi = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = hi
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = hh
	m.G0 = ah + dn
	do = b + 240
	hj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f5 = m.G0
	dp = 16
	ai = f5 - dp
	m.G0 = ai
	Fn3872(m, ai, hj, hk, bE, bH^int64(-9223372036854775807-1))
	a = m.M
	hl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	hm = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(do))) = hm
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = hl
	m.G0 = ai + dp
	w = *(*int64)(unsafe.Add(a, uint32(b)+240))
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	f = 0
	bJ = k & 9223372036854775807
	e5 = 9223090561878065152
	if bJ == e5 {
		goto bq
	}
	dq = base.B2i32(uint64(e5) < uint64(bJ))
br:
	if dq != 0 {
		F = 34165344
		goto d
	}
	if base.B2i32(f|w|(0|bJ) == 0) == 0 {
		goto bs
	}
	F = 34165352
d:
	e6 = *(*int64)(unsafe.Add(a, uint32(F)))
	if e6&4294967296 == 0 {
		goto bt
	}
	dv = base.I32_wrap_i64(e6)
bu:
	if dv != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 68
bv:
	dw = b + 224
	j = base.I32_wrap_i64(bD)
	f6 = m.G0
	c = f6 - 80
	m.G0 = c
	if j < 16384 {
		goto bw
	}
	Fn3870(m, c+32, w, k, 0, 9222809086901354496)
	a = m.M
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 32767 <= uint32(j) {
		goto bx
	}
	ap = e8
	aq = e7
	aj = j + -16383
f:
	Fn3870(m, c, ap, aq, 0, base.I64_extend_i32_u(aj+16383)<<48)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = hs
	m.G0 = c + 80
	ht = *(*int64)(unsafe.Add(a, uint32(b)+232))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+224))
	H = hu
	I = ht
	goto a
aQ:
	et = ax
	goto aR
aT:
	cD = 31
	cE = l4 >> (uint(cD) % 32)
	cF = l4 ^ cE - cE
	ev = 0
	cG = base.I32_clz(cF) ^ cD
	Fn3887(m, Y, base.I64_extend_i32_u(cF), ev, 112-cG)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if l4 < 0 {
		goto by
	}
	ew = ev
bz:
	gH = *(*int64)(unsafe.Add(a, uint32(Y)))
	ex = gH
	ey = base.I64_extend_i32_u(cG)<<48 + (gG ^ 281474976710656) + 4611404543450677248 | ew
	goto aU
by:
	ew = int64(-9223372036854775807 - 1)
	goto bz
aV:
	*(*int32)(unsafe.Add(a, _consts[98])) = 68
	dB = b + 208
	f7 = m.G0
	ak = f7 - 16
	m.G0 = ak
	if l4 != 0 {
		goto bA
	}
	fb = 0
	fe = fb
	ff = fb
bB:
	*(*int64)(unsafe.Add(a, uint32(dB))) = fe
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = ff
	m.G0 = ak + 16
	hx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	hy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	fg = 0
	fh = 281474976710656
	Fn3870(m, b+192, hx, hy, fg, fh)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn3870(m, b+176, hz, hA, fg, fh)
	a = m.M
	hB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	H = hC
	I = hB
	goto a
aY:
	cK = base.B2i32(o != G)
	goto aZ
a0:
	if A&g < 0 {
		goto bC
	}
	if g == A {
		goto bD
	}
	cL = base.B2i32(g < A)
bE:
	if cL == 0 {
		goto bF
	}
	D = 34165360
	goto b
bG:
	if o^G|(g^A) == 0 {
		goto bH
	}
	cO = 34165368
bI:
	D = cO
	goto b
bF:
	if o^G|(g^A) == 0 {
		goto bJ
	}
	cN = 34165368
bK:
	D = cN
	goto b
bC:
	if g == A {
		goto bL
	}
	cM = base.B2i32(A < g)
bM:
	if cM == 0 {
		goto bG
	}
	D = 34165360
	goto b
bD:
	cL = base.B2i32(uint64(o) < uint64(G))
	goto bE
bL:
	cM = base.B2i32(uint64(G) < uint64(o))
	goto bM
bJ:
	cN = 34165352
	goto bK
bH:
	cO = 34165352
	goto bI
a1:
	au = -1
	goto a2
a3:
	eE = gQ
	goto a4
a5:
	eF = gR
	goto a6
bb:
	c1 = b + 352
	bK = float64(1)
	i = 144 - av
	if i < 1024 {
		goto bN
	}
	fi = base.F64_mul(bK, float64(8.98846567431158e+307))
	if 2047 <= uint32(i) {
		goto bO
	}
	ar = fi
	ac = i + -1023
g:
	f0 = m.G0
	ad = f0 - 16
	m.G0 = ad
	eQ = base.I64_reinterpret_f64(base.F64_mul(ar, base.F64_reinterpret_i64(base.I64_extend_i32_u(ac+1023)<<52)))
	v = eQ & 9223372036854775807
	if 9214364837600034815 < uint64(v+-4503599627370496) {
		goto bP
	}
	aD = int64(uint64(v)>>4) + 4323455642275676160
	aE = v << 60
k:
	*(*int64)(unsafe.Add(a, uint32(c1))) = aE
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = aD | eQ&int64(-9223372036854775807-1)
	m.G0 = ad + 16
	c7 = b + 336
	f1 = m.G0
	ae = f1 - 16
	m.G0 = ae
	if l4 != 0 {
		goto bQ
	}
	eS = 0
	eV = eS
	eW = eS
bR:
	*(*int64)(unsafe.Add(a, uint32(c7))) = eV
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = eW
	m.G0 = ae + 16
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	bE = g4
	bF = eX
	bG = g3
	bH = g2&9223372036854775807 | eX&int64(-9223372036854775807-1)
	goto be
a7:
	cV = cT
	goto a8
a9:
	av = cV
	goto ba
bc:
	cX = 31
	cY = l4 >> (uint(cX) % 32)
	cZ = l4 ^ cY - cY
	eL = 0
	c0 = base.I32_clz(cZ) ^ cX
	Fn3887(m, ab, base.I64_extend_i32_u(cZ), eL, 112-c0)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if l4 < 0 {
		goto bS
	}
	eM = eL
bT:
	gV = *(*int64)(unsafe.Add(a, uint32(ab)))
	eN = gV
	eO = base.I64_extend_i32_u(c0)<<48 + (gU ^ 281474976710656) + 4611404543450677248 | eM
	goto bd
bS:
	eM = int64(-9223372036854775807 - 1)
	goto bT
bN:
	if -1023 < i {
		ar = bK
		ac = i
		goto g
	}
	fj = base.F64_mul(bK, float64(2.004168360008973e-292))
	if uint32(i) <= 4294965304 {
		goto bU
	}
	ar = fj
	ac = i + 969
	goto g
bO:
	c2 = 3069
	if uint32(i) < uint32(c2) {
		goto bV
	}
	c3 = c2
bW:
	ar = base.F64_mul(fi, float64(8.98846567431158e+307))
	ac = c3 + -2046
	goto g
bV:
	c3 = i
	goto bW
bU:
	c4 = -2960
	if uint32(c4) < uint32(i) {
		goto bX
	}
	c5 = c4
bY:
	ar = base.F64_mul(fj, float64(2.004168360008973e-292))
	ac = c5 + 1938
	goto g
bX:
	c5 = i
	goto bY
bP:
	if !(uint64(v) < 9218868437227405312) {
		aD = int64(uint64(v)>>4) | 9223090561878065152
		aE = v << 60
		goto k
	}
	if base.B2i32(v == 0) != 0 {
		eR = 0
		aD = eR
		aE = eR
		goto k
	}
	c6 = base.I32_wrap_i64(base.I64_clz(v))
	Fn3887(m, ad, v, 0, c6+49)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(ad)))
	aD = base.I64_extend_i32_u(15361-(c6+117)&127)<<48 | (gY ^ 281474976710656)
	aE = gZ
	goto k
bQ:
	c8 = 31
	c9 = l4 >> (uint(c8) % 32)
	da = l4 ^ c9 - c9
	eT = 0
	db = base.I32_clz(da) ^ c8
	Fn3887(m, ae, base.I64_extend_i32_u(da), eT, 112-db)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if l4 < 0 {
		goto bZ
	}
	eU = eT
b0:
	g1 = *(*int64)(unsafe.Add(a, uint32(ae)))
	eV = g1
	eW = base.I64_extend_i32_u(db)<<48 + (g0 ^ 281474976710656) + 4611404543450677248 | eU
	goto bR
bZ:
	eU = int64(-9223372036854775807 - 1)
	goto b0
bf:
	dd = base.B2i32(y != e)
	goto bg
bh:
	if e&p < 0 {
		goto b1
	}
	if p == e {
		goto b2
	}
	de = base.B2i32(p < e)
b3:
	if de == 0 {
		goto b4
	}
	E = 34165360
	goto c
b5:
	if y^e|(p^e) == 0 {
		goto b6
	}
	dh = 34165368
b7:
	E = dh
	goto c
b4:
	if y^e|(p^e) == 0 {
		goto b8
	}
	dg = 34165368
b9:
	E = dg
	goto c
b1:
	if p == e {
		goto ca
	}
	df = base.B2i32(e < p)
cb:
	if df == 0 {
		goto b5
	}
	E = 34165360
	goto c
b2:
	de = base.B2i32(uint64(y) < uint64(e))
	goto b3
ca:
	df = base.B2i32(uint64(e) < uint64(y))
	goto cb
b8:
	dg = 34165352
	goto b9
b6:
	dh = 34165352
	goto b7
bi:
	di = 1
	goto bj
bk:
	dj = base.I32_clz(bn) ^ 31
	Fn3887(m, af, base.I64_extend_i32_u(bn), 0, 112-dj)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(af)))
	e1 = g6
	e2 = base.I64_extend_i32_u(dj)<<48 + (g5 ^ 281474976710656) + 4611404543450677248
	goto bl
bm:
	e3 = 0
	goto bn
bo:
	e4 = 0
	goto bp
bq:
	dq = base.B2i32(w != f)
	goto br
bs:
	if f&k < 0 {
		goto cc
	}
	if k == f {
		goto cd
	}
	dr = base.B2i32(k < f)
ce:
	if dr == 0 {
		goto cf
	}
	F = 34165360
	goto d
cg:
	if w^f|(k^f) == 0 {
		goto ch
	}
	du = 34165368
ci:
	F = du
	goto d
cf:
	if w^f|(k^f) == 0 {
		goto cj
	}
	dt = 34165368
ck:
	F = dt
	goto d
cc:
	if k == f {
		goto cl
	}
	ds = base.B2i32(f < k)
cm:
	if ds == 0 {
		goto cg
	}
	F = 34165360
	goto d
cd:
	dr = base.B2i32(uint64(w) < uint64(f))
	goto ce
cl:
	ds = base.B2i32(uint64(f) < uint64(w))
	goto cm
cj:
	dt = 34165352
	goto ck
ch:
	du = 34165352
	goto ci
bt:
	dv = 1
	goto bu
bw:
	if -16383 < j {
		ap = w
		aq = k
		aj = j
		goto f
	}
	Fn3870(m, c+64, w, k, 0, 32088147345014784)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	fa = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint32(j) <= 4294934644 {
		goto cn
	}
	ap = fa
	aq = e9
	aj = j + 16269
	goto f
bx:
	Fn3870(m, c+16, e8, e7, 0, 9222809086901354496)
	a = m.M
	dx = 49149
	if uint32(j) < uint32(dx) {
		goto co
	}
	dy = dx
cp:
	hn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ap = ho
	aq = hn
	aj = dy + -32766
	goto f
co:
	dy = j
	goto cp
cn:
	Fn3870(m, c+48, fa, e9, 0, 32088147345014784)
	a = m.M
	dz = -48920
	if uint32(dz) < uint32(j) {
		goto cq
	}
	dA = dz
cr:
	hp = *(*int64)(unsafe.Add(a, uint32(c)+56))
	hq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ap = hq
	aq = hp
	aj = dA + 32538
	goto f
cq:
	dA = j
	goto cr
bA:
	dC = 31
	dD = l4 >> (uint(dC) % 32)
	dE = l4 ^ dD - dD
	fc = 0
	dF = base.I32_clz(dE) ^ dC
	Fn3887(m, ak, base.I64_extend_i32_u(dE), fc, 112-dF)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if l4 < 0 {
		goto cs
	}
	fd = fc
ct:
	hw = *(*int64)(unsafe.Add(a, uint32(ak)))
	fe = hw
	ff = base.I64_extend_i32_u(dF)<<48 + (hv ^ 281474976710656) + 4611404543450677248 | fd
	goto bB
cs:
	fd = int64(-9223372036854775807 - 1)
	goto ct
}
