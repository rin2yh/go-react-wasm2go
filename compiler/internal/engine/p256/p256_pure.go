package p256

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p255"
	"unsafe"
)

func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, t, c, e, V, f, k, W, u, v, w, X, Y int32
	var Z, x, g, aa, h, l, ab, y, z, A, ac, ad, ae, af, ag, ah int32
	var n, ai, aj, ak, al, B, o, am, an, C, i, ao, j, p, ap, D int32
	var E, F, aq, ar int32
	var d, as, at, au, av, G, H, aw, ax, I, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, J, K, aI, aJ, L, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, q, a0, N, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, r, s, bf, bg, bh, bi int64
	var bj, bk int64
	var bl, bm, O, P, bn, bo, bp, bq, Q, R, br, bs float64
	S = m.G0
	b = S - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+512)) < 131073 {
		goto e
	}
	Fn8678(m, b+512)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto l
	}
	e = t
m:
	if e == 0 {
		f = t
		goto n
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = V
n:
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(k)>>16) != f {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + W
	v = k & 65535
	w = v << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	bm = *(*float64)(unsafe.Add(a, uint32(u+w+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bm
o:
	G = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	Fn9900(m, b+496, b+352, b+336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(I+-1) {
		goto p
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+496))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
q:
	x = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto r
	}
	g = x
s:
	if g == 0 {
		h = x
		goto t
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aa
t:
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(l)>>16) != h {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + ab
	z = l & 65535
	A = z << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	bo = *(*float64)(unsafe.Add(a, uint32(y+A+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bo
u:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	ad = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ad != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	bp = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ae = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bp))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ae)
	n = b + 448
h:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	bq = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(bq, float64(-1))
w:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	Fn9878(m, b+416, b+224, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn9878(m, b+464, b+192, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	Fn10157(m, b+480, b+160, 128040, 3989184)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn10157(m, b+400, b+144, 128040, 3989256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	Q = *(*float64)(unsafe.Add(a, uint32(b)+480))
	R = *(*float64)(unsafe.Add(a, uint32(b)+432))
	N = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if N != 1 {
		goto x
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(Q, R) != 0 {
		goto b
	}
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	C = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto y
	}
	i = C
z:
	if i == 0 {
		j = C
		goto A
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
A:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + ap
	E = p & 65535
	F = E << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bs = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bs
j:
	r = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
k:
	m.G0 = b + 2560
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(bl)
	goto m
f:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	Fn9162(m, b+400, b+368, 450064, 3989040)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto o
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto k
p:
	if I == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	Z = Fn10003(m, b+320)
	a = m.M
	if Z != 0 {
		goto q
	}
	goto c
r:
	g = base.I32_trunc_sat_f64_u(bn)
	goto s
g:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	Fn9162(m, b+400, b+304, 448304, 3989112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto u
v:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	Fn9872(m, b+448, b+288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(J) != 4 {
		goto B
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn9070(m, b+432, 1, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto w
B:
	if J == 1 {
		n = b + 448
		goto h
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	Fn9067(m, b+400, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = b + 400
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto k
x:
	B = base.I32_wrap_i64(q)
	o = base.I32_wrap_i64(N)
	if o&-129 != 67 {
		goto C
	}
	if B&-129 == 67 {
		goto D
	}
C:
	if o != B {
		goto b
	}
	if o != 4 {
		goto E
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	am = Fn10146(m, b+128, b+112)
	a = m.M
	if am != 0 {
		goto b
	}
	goto d
E:
	if base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(R) {
		goto b
	}
	goto d
D:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	an = Fn10130(m, b+96, b+80)
	a = m.M
	if an != 0 {
		goto d
	}
	goto b
y:
	i = base.I32_trunc_sat_f64_u(br)
	goto z
i:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	Fn9162(m, b+400, b+64, 445432, 3989328)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, b, I, J, f, g, d, K, n, L, N, o, h, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, p, aa, ab, ac, ad int32
	var c, q, r, i, s, ae, af, ag, t, ah, ai, aj, ak, al, am, an int64
	var ao, j, ap, aq, ar, as, at, au, u, v, w, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, x, y, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM int64
	var aN, l, z, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, A, e int64
	var B, C, D, E, aZ, a0 int64
	var a1, a2, a3, F, G, a4, a5, a6 float64
	H = m.G0
	b = H - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+960)) < 131073 {
		goto b
	}
	Fn8678(m, b+960)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 2)
	a = m.M
	d = f + g
	a1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a1
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto e
	}
	Fn10056(m, g)
	a = m.M
e:
	a2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a2
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	n = f + K
	a3 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a3
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	ae = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	Fn9870(m, b+752, b+528, b+512, b+496)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(t+-1) {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+752))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
d:
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	C = 4694609192529428480
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	E = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9118(m, b+720, b+64, b+48, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn10015(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = f + o
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	a4 = *(*float64)(unsafe.Add(a, uint32(h)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a4
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ak
	a5 = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = a5
	Fn9120(m, b+880, 2)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	Fn10157(m, b+864, b+464, 721928, 5516808)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	Fn10157(m, b+848, b+448, 722080, 5516880)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	ap = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	Fn9876(m, b+832, b+432, b+416, b+400, b+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9120(m, b+816, 2)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = Fn10113(m, R+5939, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(S)
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	v = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	Fn9217(m, b+592, b+368, b+352, b+336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	Fn10157(m, b+800, b+320, 721928, 5517168)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	Fn10157(m, b+784, b+304, 722080, 5517240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	Fn10157(m, b+768, b+288, 248688, 5517312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	y = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	Fn9432(m, b+592, b+272, b+256, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	aI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	Fn9876(m, b+928, b+224, b+208, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	p = f + Z
	a6 = *(*float64)(unsafe.Add(a, uint32(p)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a6
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	z = int64(*(*uint8)(unsafe.Add(a, uint32(p)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Fn9876(m, b+912, b+160, b+144, b+128, b+112)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn10004(m, l0, b+96, b+80)
	a = m.M
i:
	m.G0 = b + 3008
	return
g:
	if t == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	N = Fn10003(m, b+480)
	a = m.M
	if N == 0 {
		goto d
	}
	goto c
h:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto i
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682225186907357184
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 191408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2177808, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 108976, 2816088)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 163968, 2816160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674190720
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 163984, 2816232)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674190704
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681849153930657792
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 188152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2174640, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 103504, 2803416)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111736, 2803488)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 161104, 2803560)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674193584
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681691374012071936
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 182104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2168376, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 101208, 2778144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111736, 2778216)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127168, 2778288)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227520
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681693023279513600
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 182240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2168520, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 101232, 2778648)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111736, 2778720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127168, 2778792)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227520
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681619905756266496
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 181912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2168160, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 100168, 2777424)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111736, 2777496)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127048, 2777568)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681503357523722240
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 181616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2167800, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 98472, 2776560)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 97168, 2776632)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674257520
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127048, 2776704)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681468173151633408
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 178944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2164920, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 97960, 2764104)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 127160, 2764176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674227528
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 131176, 2764248)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681988791907385344
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 185744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2172120, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 105536, 2793408)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 132312, 2793480)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674222376
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127048, 2793552)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681484116070236160
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 179192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2165208, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 98192, 2765184)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111656, 2765256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674243032
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 129200, 2765328)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674225488
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682163064500387840
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 193768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2179824, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 108072, 2824296)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 151544, 2824368)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674203144
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 128816, 2824440)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674225872
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn1954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, t, aa, ab, ac, e, ad, h, i, o, ae, j int32
	var af, k, p, ag, u, v, w, ah, ai, aj, q, ak, x, l, al, am int32
	var an, y, n, z, A, r, ao, ap, g, B, C, aq, ar, as, D, E int32
	var F, G, H, at, I, J, au, av, aw int32
	var d, ax, ay, az, aA, K, L, N, O, P, aB, aC, aD, aE, aF, Q int64
	var R, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, S, T int64
	var a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, c, bi, bj, bk, bl, f, bm, bn, U, s, V float64
	W = m.G0
	b = W - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(bf))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aa)
	e = t
i:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	h = Fn10049(m, ad, 72)
	a = m.M
	i = e + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	Fn10109(m, h, o, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	K = 4680766134977298432
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(h)
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn8862(m, b+432, b+256, b+240, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aC == 7 {
		goto j
	}
	j = 0
k:
	if j == 0 {
		k = o
		goto l
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = af
l:
	if k == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(p)>>16) != k {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	u = e + ag
	v = p & 65535
	w = v << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	bh = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bh
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	c = float64(0)
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ai != 7 {
		goto o
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto p
	}
o:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	Fn10157(m, b+368, b+192, 3152, 4361352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if q == 72 {
		goto q
	}
	if q == 81 {
		goto r
	}
	if q != 0 {
		goto s
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn9872(m, b+416, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ac
	goto i
j:
	j = base.I32_trunc_sat_f64_u(bg)
	goto k
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	Fn9162(m, b+304, b+208, 151160, 4361280)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto m
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw == 0 {
		goto t
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10004(m, l0, b+16, b)
	a = m.M
u:
	m.G0 = b + 2496
	return
b:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn10157(m, b+304, b+32, 487968, 4361424)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	c = base.F64_add(c, float64(1))
	goto n
s:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn9292(m, b+304, b+80, b+64, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if aS != 1 {
		goto v
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = bk
w:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto e
	}
	n = base.I32_trunc_sat_f64_u(c)
x:
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto b
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+416))
	z = e + base.I32_trunc_sat_f64_u(bm)
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != -1 {
		H = A
		goto y
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	r = b + 160
	ao = 0
	ap = m.G0
	g = ap - 16
	m.G0 = g
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(r)))
	C = B + base.I32_trunc_sat_f64_u(bn)
	aq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+8))
	as = *(*int32)(unsafe.Add(a, uint32(aq-ar+B)))
	if as&2147483647 == 2147483646 {
		G = ao
		goto z
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g))) = a0
	D = Fn9061(m, g)
	a = m.M
	E = 0
	if E < D {
		goto A
	}
	F = E
B:
	G = F
z:
	m.G0 = g + 16
	H = G
y:
	if uint32(H) <= uint32(n) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
D:
	*(*uint8)(unsafe.Add(a, uint32(e+at+n)+4)) = uint8(J)
	goto b
q:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f64_u(c)
E:
	if 2147483646 < uint32(l) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	Fn10112(m, base.I32_trunc_sat_f64_u(bj), l, b+96)
	a = m.M
	goto b
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	x = 0
G:
	l = x
	goto E
F:
	x = -1
	goto G
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9292(m, b+304, b+144, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
v:
	am = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if am != 1 {
		goto H
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
I:
	bl = *(*float64)(unsafe.Add(a, uint32(b)+304))
	f = bl
	goto w
H:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	Fn9062(m, b+304, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto I
e:
	if base.F64_gt(c, float64(0)) != 0 {
		goto J
	}
	y = 0
K:
	n = y
	goto x
J:
	y = -1
	goto K
A:
	F = D
	goto B
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		I = 0
		goto L
	}
	U = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), U)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto M
	}
	V = s
N:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
L:
	J = I
	goto D
M:
	V = base.F64_add(s, U)
	goto N
t:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto u
}
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681773837384155136
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 185952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2172336, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 102408, 2794488)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111672, 2794560)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674243016
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 111688, 2794632)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674243000
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681725458872532992
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 182760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2169096, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 101704, 2780592)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 147544, 2780664)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674207144
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 136600, 2780736)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674218088
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681533044337672192
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 179552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2165640, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 98904, 2766480)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 129200, 2766552)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674225488
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 124488, 2766624)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674230200
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn2643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681512153616744448
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 188904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2175576, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 98600, 2806584)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 142088, 2806656)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674212600
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 142104, 2806728)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674212584
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn2749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, f, i, ad, c, r, ae, af, ag, ah, ai int32
	var j, s, t, n, aj, ak, al, u, am, v, o, an, ao, ap, aq, ar int32
	var as, at, w, k, g, au, l, p, av, x, y, z, A, aw, ax, ay int32
	var az, aA int32
	var d, B, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, C, aL, aM, D int64
	var E, F, G, aN, q, aO, aP, aQ, aR, aS, aT, aU, aV, H, I, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, J, K, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, L, N, e int64
	var O, bo, bp, bq, P, br, bs, bt, bu int64
	var Q, R, bv, S, T, h, bw, U, V, W, X, bx, by float64
	Y = m.G0
	b = Y - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+560)) < 131073 {
		goto g
	}
	Fn8678(m, b+560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto o
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 267296)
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
h:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	Fn8752(m, b+544, b+376)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	f = b + 496
	i = b + 360
	ad = m.G0
	c = ad - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto p
	}
	if r != 33 {
		goto q
	}
	aH = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aI
	Fn8721(m, c+32, c+16)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aK
	Fn8779(m, f, c)
	a = m.M
j:
	m.G0 = c + 48
	C = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(C+-1) {
		goto r
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+496))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243880)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if B == 0 {
		goto i
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	ab = Fn10003(m, b+392)
	a = m.M
	if ab == 0 {
		goto i
	}
	goto h
p:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(bv))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[24]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ag)>>4) & 1)
	goto j
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto j
k:
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto e
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto s
	}
	F = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(F) {
		goto t
	}
	G = F
u:
	q = G
m:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	Fn9895(m, b+528, b+328, b+312, b+296, 1, b+488)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	j = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+528))
	s = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bw) != s) == s {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*float64)(unsafe.Add(a, uint32(b)+528))
	I = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if I != 1 {
		goto v
	}
	if H != 1 {
		goto c
	}
	if base.F64_ne(V, U) != 0 {
		goto c
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == 0 {
		goto w
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	L = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn9121(m, b+2608, b+72, b+56, b+40)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	at = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if at == 0 {
		goto x
	}
	w = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bq == 7 {
		goto y
	}
	g = w
z:
	if g == 0 {
		l = w
		goto A
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(k+g)+6)))
	l = au
A:
	if l == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(k+l<<2&28)+uint32(_consts[25])))
	if int32(uint32(p)>>16) != l {
		goto n
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+536))
	av = *(*int32)(unsafe.Add(a, uint32(k+g)+12))
	x = k + av
	y = p & 65535
	z = 3
	A = y << (uint(z) % 32)
	by = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(x+A+p&65528)+8)) = by
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < uint32(z) {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	m.G0 = b + 2624
	return
r:
	if C == 0 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	ah = Fn10003(m, b+344)
	a = m.M
	if ah == 0 {
		goto l
	}
	goto k
e:
	q = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto m
s:
	if base.F64_ge(h, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
B:
	aN = Fn9997(m, h)
	a = m.M
	q = aN
	goto m
t:
	G = 9221120237041090560
	goto u
c:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn10157(m, b+512, b+216, 376, 3074928)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = j + -6
	if 27 < uint32(u) {
		goto d
	}
	if int32(1)<<(uint(u)%32)&134217731 == 0 {
		goto d
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	Fn8763(m, b+472, b+200)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+472))
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	X = *(*float64)(unsafe.Add(a, uint32(b)+512))
	K = *(*int64)(unsafe.Add(a, uint32(b)+480))
	if K != 1 {
		goto C
	}
	if J != 1 {
		goto b
	}
	if base.F64_eq(W, X) != 0 {
		goto d
	}
	goto b
v:
	t = base.I32_wrap_i64(H)
	n = base.I32_wrap_i64(I)
	if n&-129 != 67 {
		goto D
	}
	if t&-129 == 67 {
		goto E
	}
D:
	if n != t {
		goto c
	}
	if n != 4 {
		goto F
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	aj = Fn10146(m, b+280, b+264)
	a = m.M
	if aj != 0 {
		goto c
	}
	goto b
E:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	ak = Fn10130(m, b+248, b+232)
	a = m.M
	if ak != 0 {
		goto b
	}
	goto c
F:
	if base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(U) {
		goto c
	}
	goto b
d:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	Fn8763(m, b+456, b+120)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	Fn9299(m, b+2608, b+104, b+88)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
C:
	v = base.I32_wrap_i64(J)
	o = base.I32_wrap_i64(K)
	if o&-129 != 67 {
		goto G
	}
	if v&-129 == 67 {
		goto H
	}
G:
	if o != v {
		goto b
	}
	if o != 4 {
		goto I
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	an = Fn10146(m, b+184, b+168)
	a = m.M
	if an == 0 {
		goto d
	}
	goto b
H:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	ao = Fn10130(m, b+152, b+136)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto d
I:
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(X) {
		goto d
	}
	goto b
x:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 43, 262008)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	g = base.I32_trunc_sat_f64_u(bx)
	goto z
n:
	br = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	Fn9166(m, b+2608, b+24, 267184, b+8, 3075000, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681754595930669056
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 193520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2179608, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 102128, 2823648)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 133880, 2823720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127912, 2823792)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681752946663227392
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 189624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2176440, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 102104, 2809032)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 133880, 2809104)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127912, 2809176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681804623709732864
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 184088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2170536, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 102856, 2787000)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 163968, 2787072)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674190720
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 163984, 2787144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674190704
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681758444221366272
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 195432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2181408, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 102184, 2830704)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 133880, 2830776)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127912, 2830848)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var Z, b, aa, ab, q, o, h, r, s, ac, ad, ae, af, ag, ah, t int32
	var u, p, i, ai, aj, ak, al, c, v, am, j, w, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var d, x, aC, y, aD, aE, k, aF, aG, aH, aI, z, e, A, B, C int64
	var D, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, E, F, l int64
	var G, H, I, aV, aW, aX, aY, aZ, J, f, K, L, a0, a1, n, N int64
	var O, a2, a3, P, a4, a5, Q, a6, a7, R, g, S, T, U, V, a8 int64
	var a9, ba, bb, W int64
	var bc, bd, X, Y, be float64
	Z = m.G0
	b = Z - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+944)) < 131073 {
		goto c
	}
	Fn8678(m, b+944)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn10114(m, l1, 2)
	a = m.M
	h = q + o
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(r)
	s = q + r
	bc = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bc
	x = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	aC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	ac = Fn10129(m, b+528, 482792, 10)
	a = m.M
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ad != 0 {
		goto d
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto f
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(y+-1) {
		goto g
	}
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto b
	}
h:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto i
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
j:
	m.G0 = b + 2992
	return
a:
	return
k:
	Fn10017(m, 42, 96824)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 97192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = R
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	T = 4693157837180764160
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	V = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9118(m, b+832, b+64, b+48, b+32, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	Fn10015(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	af = Fn10154(m, b+496, b+480)
	a = m.M
	if af == 0 {
		goto l
	}
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	B = 4693158249497624576
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	D = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	Fn9118(m, b+912, b+464, b+448, b+432, b+416)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
m:
	au = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if au == 0 {
		goto k
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn9166(m, b+928, b+112, 571888, b+96, 4492896, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn10015(m, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if y == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	ae = Fn10003(m, b+512)
	a = m.M
	if ae != 0 {
		goto h
	}
	goto b
l:
	ah = 6
	t = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[31]))))
	p = t * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	if uint32(ai) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32]))) = i + u
	aj = *(*int32)(unsafe.Add(a, _consts[34]))
	ak = 72
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(i)>>4)))) = uint8(ak)
	c = i
o:
	v = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	j = am + c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	Fn10109(m, c, 0, b+400)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	w = 1
	Fn10109(m, c, w, b+384)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn10109(m, c, 2, b+368)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	Fn10109(m, c, 3, b+352)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	Fn10109(m, c, 4, b+336)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	Fn10109(m, c, 5, b+320)
	a = m.M
	an = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = base.F64_convert_i32_u(c)
	Fn10056(m, o)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(w)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if F == E {
		goto e
	}
	if F != 7 {
		goto p
	}
	be = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto e
	}
p:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	G = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	H = 4693159417728729088
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	Fn9329(m, b+896, b+304, b+288)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = Fn10113(m, ap+4978, o)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(aq)
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	Fn9898(m, b+864, b+272, b+256, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	L = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	Fn9118(m, b+912, b+224, b+208, b+192, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	N = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	O = 4693159486448205824
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	Fn9183(m, b+560, b+160, b+144, b+128, -2059810993)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto m
n:
	al = Fn10019(m, u, 72)
	a = m.M
	c = al
	goto o
i:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto j
}
func Fn6200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681776036407410688
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 189024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2175720, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 102440, 2806944)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 150880, 2807016)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674203808
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 150888, 2807088)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674203800
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn6238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681932167058554880
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 184024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2170464, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 104712, 2786712)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 147544, 2786784)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674207144
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 136616, 2786856)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674218072
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681496760453955584
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 196248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2182416, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 98376, 2834088)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 97168, 2834160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674257520
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127048, 2834232)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, h, c, E, F, G, l, f, H, I, n, J, K int32
	var L, N, O, P, Q, o, g, R, p, S, T, U, V, W, q, d int32
	var X, r, Y, Z, aa, ab int32
	var e, ac, ad, ae, af, ag, ah, ai, aj, s, ak, al, am, an, t, u int64
	var ao, ap, v, aq, ar, w, as, at, au, av, aw, ax, ay, j, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, x, aI, aJ, aK, y, z, aL, aM, aN int64
	var aO, aP, k, aQ, aR, aS, aT, aU, aV, aW, aX, aY, A, aZ, a0, a1 int64
	var i, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg float64
	B = m.G0
	b = B - 2688
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a2
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	Fn10157(m, b+2672, b+352, 621792, 4642224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn2987(m, b+2656, l1, b+336, b+320)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	l = 5
	Fn9120(m, b+464, l)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	f = h + base.I32_trunc_sat_f64_u(a5)
	H = 49922
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(H)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	if n != 0 {
		goto c
	}
	J = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(J)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	Fn9394(m, b+2640, b+304, 2378112, b+288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	t = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	if base.I32_wrap_i64(t) == 0 {
		goto e
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	v = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	Fn9166(m, b+560, b+272, 593144, b+256, 4831728, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	Fn10157(m, b+2672, b+240, 183536, 4831800)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	as = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = as
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a6
	if base.I32_wrap_i64(w) == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn9166(m, b+512, b+224, 97528, b+208, 4831872, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a7
	Fn9120(m, b+528, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	Fn9876(m, b+2672, b+192, b+176, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	o = 3
	Fn9120(m, b+480, o)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	g = h + base.I32_trunc_sat_f64_u(a9)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693365232561553408
	ba = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ba
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = a8
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if p != 0 {
		goto g
	}
	S = Fn10115(m, 641760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(S)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	Fn9394(m, b+2672, b+128, 2394960, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn3492(m, b+2672, l1, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = i
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aO
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1616)))
	bb = *(*float64)(unsafe.Add(a, uint32(c)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	Fn9120(m, b+496, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn9876(m, b+2672, b+80, b+64, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	bd = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	q = 5
	Fn9120(m, l0, q)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = h + base.I32_trunc_sat_f64_u(be)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bf
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aX)
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aW)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(X)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bg
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bc
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if r != 0 {
		goto i
	}
	Y = Fn10115(m, 641800)
	a = m.M
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(Y)
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9394(m, b+2672, b+16, 2395032, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(n)
	goto d
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto j
}
func Fn6930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, e, c, R, n, o, p, h, S, q, T, U, V int32
	var W, X, r, Y, s, i, Z, t, aa, ab, ac, u, ad, ae, v, af int32
	var w, f, ag, ah, x, ai, aj, ak, al, am, an, ao, ap, y, aq, z int32
	var g, ar, A, as, at int32
	var d, au, B, av, aw, ax, ay, az, aA, aB, aC, aD, C, D, j, E int64
	var aE, aF, aG, aH, F, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, aR int64
	var aS, aT, G, aU, aV, aW, aX, aY, aZ, a0, H, a1, I, J, a2, a3 int64
	var a4, a5, K, a6, a7, a8 int64
	var l, a9, L, ba, bb, bc, bd, N, be, bf, bg, bh, bi, bj, bk, bl float64
	var bm, bn float64
	O = m.G0
	b = O - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = l
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	n = e + R
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))))
	L = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(o) & 255
	p = 3
	Fn9120(m, b+560, p)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+560))
	h = e + base.I32_trunc_sat_f64_u(ba)
	S = 195
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(S)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693366194634227712
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = L
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if q != 0 {
		goto c
	}
	T = Fn10115(m, 685512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(T)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn9394(m, b+448, b+336, 2443344, b+320)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	Fn6919(m, b+624, V, b+304, b+288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = l
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	r = e + X
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1616)))
	bc = *(*float64)(unsafe.Add(a, uint32(r)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	Fn9120(m, b+448, 2)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	bd = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bd
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn9876(m, l0, b+272, b+256, b+240, b+224)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = 2
	Fn9120(m, b+528, s)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+528))
	i = e + base.I32_trunc_sat_f64_u(N)
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693357261102252032
	be = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = be
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(aH)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	if t != 0 {
		goto e
	}
	aa = Fn10115(m, 685552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aa)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn9394(m, b+448, b+208, 2443416, b+192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	u = e + ac
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	bf = *(*float64)(unsafe.Add(a, uint32(u)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bf
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	Fn9120(m, b+496, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	Fn9876(m, b+448, b+176, b+160, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	v = e + ae
	bh = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[39]))))
	w = 5
	Fn9120(m, b+480, w)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = e + base.I32_trunc_sat_f64_u(bi)
	ag = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ag)
	ah = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bg
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = bh
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	if x != 0 {
		goto g
	}
	ai = Fn10115(m, 685584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ai)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	Fn9394(m, b+448, b+112, 2443488, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn6919(m, b+448, ak, b+80, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bj
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	Fn10157(m, b+592, b+48, 111736, 5236080)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+592))
	Fn3492(m, b+576, an, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	y = e + ap
	bl = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[39]))))
	z = 5
	Fn9120(m, b+448, z)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	bm = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = e + base.I32_trunc_sat_f64_u(bm)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bk
	ar = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ar)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(a2)
	bn = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = bn
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = bl
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if A != 0 {
		goto i
	}
	as = Fn10115(m, 685640)
	a = m.M
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(as)
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9394(m, b+448, b+16, 2443560, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
j:
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(A)
	goto j
}
func Fn7003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var E, a, F, G, H, e, d, f, I, J, K, g, L, N, O, h int32
	var P, Q, R, i, S, T, U, V, W, j, X, Y, Z, aa, k, ab int32
	var ac, ad, ae, af int32
	var c, ag, ah, l, ai, aj, ak, n, al, o, p, am, an, q, ao, r int64
	var s, t, ap, aq, ar, u, as, at, au, av, aw, v, ax, ay, w, az int64
	var aA, aB, x, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, y, z, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var A, B, a3, a4, a5, a6, a7, C, D, a8, a9 float64
	E = m.G0
	a = E - 2912
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(F-(a+864)) < 131073 {
		goto c
	}
	Fn8678(m, a+864)
	b = m.M
	G = m.ExcPending
	if G != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	H = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	A = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = base.I64_extend_i32_u(f)
	if f == H {
		goto d
	}
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto d
	}
f:
	B = base.F64_convert_i32_u(l1)
	ag = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ah
	Fn10157(m, a+496, a+464, 471856, 4268688)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+496))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = a3
	l = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = l
	ai = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ak
	Fn9886(m, a+816, a+448, a+432)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	g = e + K
	a4 = *(*float64)(unsafe.Add(b, uint32(g)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = a4
	n = int64(*(*uint8)(unsafe.Add(b, uint32(g)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = n
	al = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = al
	Fn10157(m, a+784, a+416, 128816, 4268760)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = o
	Fn10157(m, a+752, a+400, 178848, 4268832)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)))
	h = e + O
	a5 = *(*float64)(unsafe.Add(b, uint32(h)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = a5
	am = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = an
	q = int64(*(*uint8)(unsafe.Add(b, uint32(h)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = q
	ao = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ao
	Fn10157(m, a+704, a+384, 128816, 4268904)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	Fn10157(m, a+672, a+368, 185856, 4268976)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)))
	i = e + R
	a6 = *(*float64)(unsafe.Add(b, uint32(i)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = a6
	t = int64(*(*uint8)(unsafe.Add(b, uint32(i)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	ap = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ap
	Fn10157(m, a+640, a+352, 128816, 4269048)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ar
	Fn10157(m, a+624, a+336, 183536, 4269120)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = a7
	u = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = u
	as = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = u
	aw = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aw
	Fn9870(m, a+592, a+320, a+304, a+288)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(v+-1) {
		goto g
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+816))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
e:
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 37
	aa = *(*int32)(unsafe.Add(b, uint32(d)))
	k = e + aa
	a9 = *(*float64)(unsafe.Add(b, uint32(k)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = a9
	x = int64(*(*uint8)(unsafe.Add(b, uint32(k)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	aC = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aC
	Fn10157(m, a+528, a+224, 128816, 4269336)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aE
	Fn10157(m, a+512, a+208, 183536, 4269408)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aK
	Fn9870(m, a+576, a+192, a+176, a+160)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aU
	Fn9933(m, a+560, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	z = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	aV = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a2
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = a + 2912
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96968)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 37
	W = *(*int32)(unsafe.Add(b, uint32(d)))
	j = e + W
	a8 = *(*float64)(unsafe.Add(b, uint32(j)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = a8
	w = int64(*(*uint8)(unsafe.Add(b, uint32(j)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = w
	az = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = az
	Fn10157(m, a+528, a+256, 128816, 4269192)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aB
	Fn10157(m, a+512, a+240, 188632, 4269264)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
g:
	if v == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ay
	V = Fn10003(m, a+272)
	b = m.M
	if V == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, r, c, f, ac, g, l, ad, s, t, u, ae, af int32
	var ag, ah, v, w, x, y, h, ai, i, n, aj, z, A, B, ak, al int32
	var C, j, am, k, o, an, D, E, F, ao, ap, aq, ar, G, as, at int32
	var au, av int32
	var d, aw, ax, ay, az, H, I, aA, aB, J, K, L, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, N, O, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, P, Q, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, R, bc, bd, be, S, T, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, U int64
	var bt, bu, bv, e, V, p, W, X, q, Y, bw, bx, by, bz, bA float64
	Z = m.G0
	b = Z - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto g
	}
	f = r
h:
	if f == 0 {
		g = r
		goto i
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ac
i:
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[49])))
	if int32(uint32(l)>>16) != g {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + ad
	t = l & 65535
	u = t << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	bu = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bu
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	Fn9881(m, b+624, b+464, b+448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(J) != 4 {
		goto k
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	L = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	Fn9070(m, b+608, 6, b+416, b+400)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+608))
	q = bv
l:
	Y = float64(0)
	if base.F64_gt(q, Y)|base.F64_lt(q, Y) != 1 {
		goto m
	}
	y = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aG == 7 {
		goto n
	}
	h = y
o:
	if h == 0 {
		i = y
		goto p
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ai
p:
	if i == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[50])))
	if int32(uint32(n)>>16) != i {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + aj
	A = n & 65535
	B = A << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	bx = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bx
q:
	N = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	Fn9924(m, b+544, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	C = 0
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto r
	}
	j = C
s:
	if j == 0 {
		k = C
		goto t
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
t:
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[51])))
	if int32(uint32(o)>>16) != k {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + an
	E = o & 65535
	F = E << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	bz = *(*float64)(unsafe.Add(a, uint32(D+F+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bz
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn9876(m, b+544, b+256, b+240, b+224, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	Fn10157(m, b+592, b+192, 262064, 2987952)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	Fn9887(m, b+544, b+176, b+160)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2688
	return
a:
	return
g:
	f = base.I32_trunc_sat_f64_u(bt)
	goto h
c:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	Fn9162(m, b+544, b+480, 261408, 2987736)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
k:
	if J == 1 {
		v = l4
		goto v
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	Fn9067(m, b+544, b+432)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = b + 544
v:
	e = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	X = base.F64_convert_i32_u(x & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = X
	q = X
	goto l
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto y
	}
	V = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), V)), e)
	if base.F64_lt(p, float64(0)) != 0 {
		goto z
	}
	W = p
A:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
y:
	x = w
	goto x
z:
	W = base.F64_add(p, V)
	goto A
m:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	G = c + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(G)+544)))
	bA = *(*float64)(unsafe.Add(a, uint32(G)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	Fn10157(m, b+576, b+144, 376, 2988024)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	Fn8763(m, b+512, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	T = 4688234017953153024
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	Fn9218(m, b+560, b+112, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn9933(m, b+544, b+64, b+48, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto u
n:
	h = base.I32_trunc_sat_f64_u(bw)
	goto o
d:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	Fn9162(m, b+544, b+384, 261776, 2987808)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
r:
	j = base.I32_trunc_sat_f64_u(by)
	goto s
e:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn9162(m, b+544, b+272, 261808, 2987880)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, d, g, e, K, n, o, L, N, O, p, P, Q int32
	var q, R, S, T, U, r, h, V, s, W, X, Y, t, f, u, Z int32
	var aa, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var c, w, am, an, ao, x, ap, aq, ar, as, i, at, au, av, aw, j int64
	var ax, ay, az, aA, y, aB, z, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var k, aL, aM, aN, aO, aP, aQ, A, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, l, ba, bb, bc, bd int64
	var be, B int64
	var bf, C, bg, bh, bi, bj, bk, D, E, F, bl, bm, G float64
	H = m.G0
	b = H - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+752)) < 131073 {
		goto e
	}
	Fn8678(m, b+752)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bf
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + K
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if o == 6 {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(n)+8))
	if o != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	Fn10157(m, b+640, b+352, 511240, 4423776)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l0))) = bg
g:
	m.G0 = b + 2800
	return
a:
	return
f:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = C
	y = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	aB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	Fn8719(m, b+640, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_ne(bj, float64(0)) != 0 {
		goto k
	}
	r = 0
	h = Fn10106(m, r, 2)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + V
	bk = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bk
	z = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	Fn10109(m, h, r, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+h))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(h)
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = Fn10113(m, W+4552, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(X)
	v = h
l:
	ab = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	if ab == 0 {
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Fn10157(m, b+656, b+160, 266656, 4424064)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9870(m, b+688, b+144, b+128, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+688))
	B = be
	G = bm
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	goto g
j:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(d+N)))
	p = d + O
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	bh = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	Fn10157(m, b+672, b+480, 485432, 4423848)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	q = d + Q
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aq
	bi = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bi
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	Fn10157(m, b+624, b+464, 511240, 4423920)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	at = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	Fn9870(m, b+608, b+448, b+432, b+416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	Fn9870(m, l0, b+400, b+384, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Fn9629(m, b+688, b+208, b+192, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
h:
	Fn10017(m, 42, 97192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	Fn10157(m, b+592, b+48, 266656, 6250056)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn9870(m, b+640, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+640))
	B = a9
	G = bl
	goto n
p:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	Fn8778(m, b+512, b+304)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(A+-1) {
		goto q
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+512))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
	goto c
k:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	t = d + Y
	D = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	f = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(f)
	if f == 0 {
		goto h
	}
	u = base.I32_trunc_sat_f64_u(D)
	if f != 7 {
		goto r
	}
	if u == 0 {
		goto h
	}
r:
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = Fn10113(m, Z+4552, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aa)
	if f == 81 {
		goto p
	}
	if f != 72 {
		goto o
	}
	v = u
	goto l
m:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	aL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn9195(m, b+688, b+96, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	Fn10157(m, b+656, b+272, 266656, 4424136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	Fn9870(m, b+688, b+256, b+240, b+224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
q:
	if A == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	af = Fn10003(m, b+288)
	a = m.M
	if af == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn9811(m *base.Module, l0 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, i, k, ae, af, ag, ah, ai, v, g, w int32
	var p, aj, ak, al, x, am, an, ao, ap, aq, q, ar, y, l, as, z int32
	var n, A, B, r, at, au, j, C, D, av, aw, ax, E, F, G, H int32
	var I, ay, J, K, az int32
	var e, L, aA, aB, o, N, O, aC, aD, aE, s, aF, aG, aH, aI, aJ int64
	var h, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, P, Q, a0, R, a1, a2, a3, S, a4, a5, T, a6, a7, U, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, V, bh, bi, bj, bk, bl int64
	var c, bm, bn, t, W, bo, f, d, bp, X, u, Y float64
	_ = ae
	Z = m.G0
	b = Z - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+608)) < 131073 {
		goto f
	}
	Fn8678(m, b+608)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	aA = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	Fn9870(m, l0, b+384, b+368, b+352)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	N = 4697495994667892736
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	O = 4697889585470898176
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	Fn9644(m, b+576, b+336, b+320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(b)+584))
	ae = base.B2i32(k != 72)
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c
	if k != 72 {
		goto m
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+576))
	af = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(bm))))
	t = base.F64_convert_i32_u(af)
	s = 1
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = s
	if s != 1 {
		goto o
	}
	if base.F64_lt(c, t) != 0 {
		goto g
	}
p:
	m.G0 = b + 2672
	return
a:
	return
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	Fn9872(m, b+2656, b+304)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	t = bn
	s = aE
	goto n
g:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	if k != 72 {
		goto q
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	g = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(g) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto i
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+576))
	w = base.I32_trunc_sat_f64_u(bo)
	p = i + w
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aj) <= uint32(g) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ak) <= uint32(g) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(i+al+g<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	if base.I32_wrap_i64(Q) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(w)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn9424(m, b+528, b+160, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
t:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
e:
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	T = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	f = Fn9549(m, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	d = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = d
	q = base.I32_wrap_i64(aJ)
	if q == 72 {
		goto u
	}
	if q == 81 {
		goto v
	}
	if q != 0 {
		goto w
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	ah = Fn10149(m, b+288, b+272)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto p
	}
	goto g
c:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = P
	goto d
q:
	if k&-129 != 67 {
		goto x
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	Fn9060(m, b+2656, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aT
	goto e
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto y
	}
	v = 0
z:
	g = v
	goto r
y:
	v = -1
	goto z
i:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	Fn9878(m, b+544, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
s:
	if h&4398046511104 != 0 {
		x = b + 2656
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
x:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	Fn9878(m, b+2656, b+256, b+240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aZ
	goto e
w:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = f
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l0)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	bk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	Fn9292(m, b+2656, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = d
	goto b
v:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto j
	}
	n = base.I32_trunc_sat_f64_u(f)
A:
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		c = d
		goto b
	}
	A = i + base.I32_trunc_sat_f64_u(W)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != -1 {
		I = B
		goto B
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	r = b + 112
	at = 0
	au = m.G0
	j = au - 16
	m.G0 = j
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*float64)(unsafe.Add(a, uint32(r)))
	D = C + base.I32_trunc_sat_f64_u(bp)
	av = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(av-aw+C)))
	if ax&2147483647 == 2147483646 {
		H = at
		goto C
	}
	bf = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bg
	E = Fn9061(m, j)
	a = m.M
	F = 0
	if F < E {
		goto D
	}
	G = F
E:
	H = G
C:
	m.G0 = j + 16
	I = H
B:
	if uint32(I) <= uint32(n) {
		c = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
G:
	*(*uint8)(unsafe.Add(a, uint32(i+ay+n)+4)) = uint8(K)
	c = d
	goto b
u:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto k
	}
	l = base.I32_trunc_sat_f64_u(f)
H:
	if 2147483646 < uint32(l) {
		goto l
	}
	if base.F64_ne(f, base.F64_convert_i32_u(l)) != 0 {
		goto l
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	Fn10112(m, base.I32_trunc_sat_f64_u(W), l, b+48)
	a = m.M
	c = d
	goto b
k:
	if base.F64_gt(f, float64(0)) != 0 {
		goto I
	}
	y = 0
J:
	l = y
	goto H
I:
	y = -1
	goto J
l:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = f
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn9292(m, b+2656, b+96, b+80, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = d
	goto b
j:
	if base.F64_gt(f, float64(0)) != 0 {
		goto K
	}
	z = 0
L:
	n = z
	goto A
K:
	z = -1
	goto L
D:
	G = E
	goto E
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		J = 0
		goto M
	}
	X = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), X)), d)
	if base.F64_lt(u, float64(0)) != 0 {
		goto N
	}
	Y = u
O:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
M:
	K = J
	goto G
N:
	Y = base.F64_add(u, X)
	goto O
}
