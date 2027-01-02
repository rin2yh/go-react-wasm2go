package p283

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p282"
	"unsafe"
)

func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, o, c, e, N, f, k, O, p, q, r, P, Q int32
	var R, s, g, S, h, l, T, t, u, v, U, V, w, i, W, j int32
	var n, X, x, y, z, Y, Z, aa, ab int32
	var d, ac, ad, ae, af, A, B, ag, ah, ai, aj, ak, al, am, an, C int64
	var D, E, F, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, G int64
	var H, aA, aB, aC, aD, aE, aF, aG, aH, I int64
	var aI, aJ, aK, aL, aM, aN, aO float64
	J = m.G0
	b = J - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto f
	}
	e = o
g:
	if e == 0 {
		f = o
		goto h
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = N
h:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + O
	q = k & 65535
	r = q << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	aJ = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aJ
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn9870(m, b+336, b+208, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if R != 0 {
		goto j
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto k
	}
j:
	s = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 7 {
		goto l
	}
	g = s
m:
	if g == 0 {
		h = s
		goto n
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
n:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + T
	u = l & 65535
	v = u << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	aM = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aM
o:
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn9876(m, b+272, b+144, b+128, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto q
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
r:
	m.G0 = b + 2400
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aI)
	goto g
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	Fn9162(m, b+272, b+224, 447672, 3978456)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
k:
	w = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto s
	}
	i = w
t:
	if i == 0 {
		j = w
		goto u
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = W
u:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + X
	y = n & 65535
	z = y << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	aO = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aO
v:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	Fn10157(m, b+288, b+64, 3152, 3978672)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn9876(m, b+272, b+48, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
l:
	g = base.I32_trunc_sat_f64_u(aL)
	goto m
d:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn9162(m, b+272, b+160, 241168, 3978528)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto o
s:
	i = base.I32_trunc_sat_f64_u(aN)
	goto t
e:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn9162(m, b+272, b+80, 241168, 3978600)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto v
q:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto r
}
func Fn40(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var p, b, q, r, s, t, d, u, v, w, x, y, z, A, B, C int32
	var D, E int32
	var c, j, F, G, H, I, J, K, e, L, k, N, f, O, P, Q int64
	var R, g, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, l int64
	var af, h, ag, ah, ai, aj, i, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, n int64
	var o, au, av, aw float64
	p = m.G0
	b = p - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if s != 6 {
		goto e
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
f:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	o = *(*float64)(unsafe.Add(a, uint32(d)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if u != 0 {
		goto d
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	L = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn10157(m, b+496, b+160, 509640, 4470864)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	av = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	Fn10157(m, b+448, b+144, 483120, 4470936)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	O = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	Fn9870(m, b+432, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn9876(m, b+416, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2624
	return
a:
	return
e:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	Fn10157(m, b+512, b+320, 509640, 4471008)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aw
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	Fn10157(m, b+464, b+304, 483128, 4471080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn9870(m, b+448, b+288, b+272, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	Fn9933(m, b+336, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto b
g:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
}
func Fn458(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, o, c, d, V, e, k, W, p, q, r, X, Y int32
	var Z, s, f, aa, g, l, ab, t, u, v, ac, ad, ae, w, h, af int32
	var i, n, ag, x, y, z, ah, ai int32
	var j, aj, ak, al, am, A, B, C, D, an, ao, E, ap, aq, ar, as int64
	var at, au, F, G, av, aw, H, ax, ay, az, aA, aB, aC, I, J, K int64
	var L, aD, aE, N int64
	var aF, aG, O, P, aH, aI, Q, R, aJ, aK float64
	S = m.G0
	b = S - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+336)) < 131073 {
		goto e
	}
	Fn8678(m, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto j
	}
	d = o
k:
	if d == 0 {
		e = o
		goto l
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = V
l:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[5])))
	if int32(uint32(k)>>16) != e {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + W
	q = k & 65535
	r = q << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	aG = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aG
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9870(m, b+256, b+176, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(E+-1) {
		goto n
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+256))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2384
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(aF)
	goto k
f:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn9162(m, b+272, b+192, 264544, 3499512)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto m
c:
	s = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto o
	}
	f = s
p:
	if f == 0 {
		g = s
		goto q
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aa
q:
	if g == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[6])))
	if int32(uint32(l)>>16) != g {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	t = c + ab
	u = l & 65535
	v = u << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	aI = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aI
r:
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Fn9881(m, b+224, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(H+-1) {
		goto s
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+224))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto d
	}
	goto b
n:
	if E == 0 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	Z = Fn10003(m, b+128)
	a = m.M
	if Z != 0 {
		goto b
	}
	goto c
o:
	f = base.I32_trunc_sat_f64_u(aH)
	goto p
g:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn9162(m, b+272, b+112, 268040, 3499584)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
d:
	w = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto t
	}
	h = w
u:
	if h == 0 {
		i = w
		goto v
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = af
v:
	if i == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[7])))
	if int32(uint32(n)>>16) != i {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + ag
	y = n & 65535
	z = y << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	aK = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aK
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	K = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	if H == 0 {
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	ae = Fn10003(m, b+64)
	a = m.M
	if ae != 0 {
		goto b
	}
	goto d
t:
	h = base.I32_trunc_sat_f64_u(aJ)
	goto u
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9162(m, b+272, b+48, 268080, 3499656)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, d, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I int32
	var c, J, K, e, f, L, N, O, P, g, h, Q, R, S, T, U int64
	var V, i, W, X, Y, Z, j, k, aa, ab, ac, ad, ae, af, l, n int64
	var ag, ah, ai, aj, o, p, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax int64
	var ay, q, r float64
	s = m.G0
	b = s - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d == 81 {
		goto g
	}
	if d != 72 {
		goto h
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(ay))+12))
	if x == v {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	Fn10157(m, b+464, b+192, 97264, 4226568)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	f = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	L = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn9870(m, b+480, b+176, b+160, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn9918(m, b+336, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto k
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2560
	return
a:
	return
e:
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	goto d
b:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	p = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	Fn9179(m, b+480, b+224, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
h:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn10157(m, b+448, b+96, 97264, 6239112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	n = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn9870(m, b+496, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
g:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	Fn8778(m, b+400, b+320)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(i+-1) {
		goto m
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+400))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto f
	}
	goto b
i:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	h = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn9192(m, b+480, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	Fn10157(m, b+464, b+288, 97264, 4226640)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	k = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	Fn9870(m, b+480, b+272, b+256, b+240)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
m:
	if i == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	B = Fn10003(m, b+304)
	a = m.M
	if B == 0 {
		goto b
	}
	goto f
k:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto l
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, o, l, f, h, N, d, p, O, P, Q, R, S int32
	var T, U, V, W, q, g, i, X, e, r, Y, Z, aa, ab, ac, ad int32
	var j, ae, af, ag, ah, ai int32
	var c, s, aj, ak, al, am, an, t, ao, ap, aq, ar, as, at, au, av int64
	var u, v, aw, ax, ay, az, aA, aB, w, aC, aD, aE, aF, aG, x, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, y, z, A, B, aR, n, C int64
	var D, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, E, F, a4, a5, G, H, k, a6, I float64
	J = m.G0
	b = J - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	l = o + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	f = b + 400
	h = b + 336
	N = m.G0
	d = N - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto l
	}
	if p != 33 {
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al
	Fn8721(m, d+32, d+16)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = an
	Fn8779(m, f, d)
	a = m.M
c:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(t+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(a3))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
d:
	Fn9120(m, b+496, 4)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	Fn10157(m, b+480, b+304, 376, 5476632)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9306(m, b+464, b+288, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	u = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn9895(m, b+528, b+256, b+240, b+224, 0, b+392)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn10157(m, b+512, b+208, 639584, 5476704)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	q = o + W
	a4 = *(*float64)(unsafe.Add(a, uint32(q)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a4
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	g = b + 376
	i = b + 192
	X = m.G0
	e = X - 48
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto o
	}
	if r != 33 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aE
	Fn8721(m, e+32, e+16)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aG
	Fn8779(m, g, e)
	a = m.M
f:
	m.G0 = e + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if 1 < uint64(x+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+376))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if t == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	R = Fn10003(m, b+320)
	a = m.M
	if R == 0 {
		goto e
	}
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(a5))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aa)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto f
g:
	Fn9120(m, b+448, 2)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn10157(m, b+432, b+160, 376, 5476776)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn9306(m, b+360, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	j = b + 112
	y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto i
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto r
	}
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	if 18444492273895866367 < uint64(A) {
		goto s
	}
	B = A
t:
	n = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn9895(m, b+416, b+96, b+80, b+64, 1, b+352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	Fn9870(m, b+360, b+48, b+32, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn10015(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if x == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	ab = Fn10003(m, b+176)
	a = m.M
	if ab == 0 {
		goto h
	}
	goto g
k:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto j
i:
	a6 = *(*float64)(unsafe.Add(a, uint32(j)))
	I = a6
	goto k
r:
	k = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_ge(k, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		I = k
		goto k
	}
u:
	aR = Fn9997(m, k)
	a = m.M
	n = aR
	goto j
s:
	B = 9221120237041090560
	goto t
}
func Fn1515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, d, j, z, A, e, B, k, C, D, E, f, F int32
	var l, G, H, I, g, h, n, o, J, K, i, L, p, N, O, P int32
	var c, q, Q, R, S, r, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var s, ad, ae, af, ag, ah, t, ai, aj, ak, al, am, an, ao, ap, aq int64
	var u, ar, as, at, au, av, aw, ax, ay, az int64
	var v, aA, aB, aC, aD, aE, aF, aG float64
	w = m.G0
	b = w - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = d + l1
	v = *(*float64)(unsafe.Add(a, uint32(j)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = v
	if q != 72 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(v))+12))
	if z == 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+384, b+160, 111680, 3739200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+368, 2)
	a = m.M
	aB = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = d + base.I32_trunc_sat_f64_u(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aA
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if k != 0 {
		goto e
	}
	C = Fn10115(m, 435184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(C)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn9394(m, b+320, b+144, 2255784, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn9870(m, b+400, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
h:
	m.G0 = b + 2480
	return
a:
	return
c:
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn10157(m, b+320, b+256, 111680, 6214920)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aE = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+352, 2)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = d + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aF
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(L)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if p != 0 {
		goto i
	}
	N = Fn10115(m, 904680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(N)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn9394(m, b+320, b+240, 3739272, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	Fn9870(m, l0, b+208, b+192, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
d:
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+384, 2)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = d + base.I32_trunc_sat_f64_u(aD)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aC
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if l != 0 {
		goto k
	}
	G = Fn10115(m, 435208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(G)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn9394(m, b+320, b+64, 2255856, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	g = Fn10049(m, I, 72)
	a = m.M
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn10109(m, g, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(g)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn9301(m, b+400, b+n, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto f
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto l
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto j
}
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, c, q, f, d, r, g, V, h, n, W, s, t int32
	var u, X, Y, Z, v, i, aa, j, o, ab, w, x, y, ac, ad, z int32
	var k, ae, l, p, af, A, B, C, ag, D, ah, ai, aj int32
	var e, E, F, ak, al, am, an, G, H, ao, ap, I, aq, ar, J, as int64
	var at, au, av, K, L, N, aw, ax, ay, az, aA, O, P, aB, aC, aD int64
	var aE, aF int64
	var aG, aH, aI, aJ, Q, R, aK, aL, aM, aN, aO float64
	S = m.G0
	b = S - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 3
	f = Fn10114(m, l1, q)
	a = m.M
	d = c + f
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aG
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < uint32(q) {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	aH = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aH
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	r = 0
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 7 {
		goto j
	}
	g = r
k:
	if g == 0 {
		h = r
		goto l
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = V
l:
	if h == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[13])))
	if int32(uint32(n)>>16) != h {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + W
	t = n & 65535
	u = t << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	aJ = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aJ
m:
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn9881(m, b+160, b+128, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(I+-1) {
		goto n
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+160))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto d
	}
e:
	v = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto o
	}
	i = v
p:
	if i == 0 {
		j = v
		goto q
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aa
q:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[14])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	w = c + ab
	x = o & 65535
	y = x << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	aL = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aL
r:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn10157(m, b+176, b+64, 97528, 3547824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+176))
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aM
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto s
	}
	Fn10056(m, f)
	a = m.M
s:
	z = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto t
	}
	k = z
u:
	if k == 0 {
		l = z
		goto v
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ae
v:
	if l == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[15])))
	if int32(uint32(p)>>16) != l {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	A = c + af
	B = p & 65535
	C = B << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	D = A + C + p&65528 + 8
	O = ax
w:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	aO = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aO
	ah = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = Fn10113(m, ah+2326, f)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ai)
	aC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	aF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
x:
	m.G0 = b + 2288
	return
a:
	return
j:
	g = base.I32_trunc_sat_f64_u(aI)
	goto k
c:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn9162(m, b+176, b+144, 268040, 3547680)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto m
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto x
n:
	if I == 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Z = Fn10003(m, b+96)
	a = m.M
	if Z == 0 {
		goto e
	}
	goto d
o:
	i = base.I32_trunc_sat_f64_u(aK)
	goto p
f:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn9162(m, b+176, b+80, 245536, 3547752)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
t:
	k = base.I32_trunc_sat_f64_u(aN)
	goto u
g:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn9162(m, b+176, b+48, 308296, 3547896)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	D = b + 176
	O = aA
	goto w
}
func Fn2022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, t, c, e, g, X, h, n, Y, u, v, w, Z int32
	var aa, x, i, ab, j, o, ac, y, z, A, ad, ae, af int32
	var B, C, ag, ah, ai, aj, ak, D, al, E, F, am, an, ao, G, H int64
	var I, J, ap, aq, k, l, K, L, N, O, ar, p, P, Q, R, as int64
	var q, r, at, au, av, aw, ax, ay int64
	var S, az, aA, f, T, aB, s, d float64
	U = m.G0
	b = U - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	S = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = S
	if C == 7 {
		goto j
	}
	g = t
k:
	if g == 0 {
		h = t
		goto l
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = X
l:
	if h == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(n)>>16) != h {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + Y
	v = n & 65535
	w = v << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	az = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = az
m:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	aA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aA
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn10157(m, b+224, b+112, 162888, 3852888)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	T = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = T
	x = 0
	if F == 7 {
		goto n
	}
	i = x
o:
	if i == 0 {
		j = x
		goto p
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ab
p:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + ac
	z = o & 65535
	A = z << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	aB = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aB
q:
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	I = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	Fn9870(m, b+224, b+80, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if k == 0 {
		goto r
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if k != 7 {
		l = k
		d = s
		goto g
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		l = k
		d = s
		goto g
	}
r:
	l = 2
	d = float64(1)
g:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = E + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	N = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(N) {
		goto t
	}
	O = N
u:
	p = O
h:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	P = l + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	Q = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(Q) {
		goto w
	}
	R = Q
x:
	q = R
i:
	r = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9895(m, l0, b+32, b+16, b, 6, b+144)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = b + 2368
		return
	}
a:
	return
j:
	g = base.I32_trunc_sat_f64_u(S)
	goto k
e:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	Fn9162(m, b+272, b+128, 444120, 3852816)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
n:
	i = base.I32_trunc_sat_f64_u(T)
	goto o
f:
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn9162(m, b+224, b+96, 444136, 3852960)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto q
b:
	p = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
s:
	if base.F64_ge(f, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	ar = Fn9997(m, f)
	a = m.M
	p = ar
	goto h
t:
	O = 9221120237041090560
	goto u
c:
	q = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
z:
	as = Fn9997(m, d)
	a = m.M
	q = as
	goto i
w:
	R = 9221120237041090560
	goto x
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, n, c, d, I, e, j, J, o, p, q, K, L int32
	var N, r, f, O, g, k, P, s, t, u, Q, R, S, v, h, T int32
	var i, l, U, w, x, y, V, W, X, Y int32
	var z, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, A, B, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, C, D, aH, aI, aJ, aK, aL, aM, E int64
	var aN, aO, aP, aQ, aR, aS float64
	F = m.G0
	b = F - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + J
	p = j & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	aO = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aO
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	Fn10157(m, b+256, b+208, 150880, 3796368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn9870(m, b+240, b+192, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if an == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = O
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + P
	t = k & 65535
	u = t << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	aQ = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aQ
m:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn10157(m, b+240, b+128, 127936, 3796512)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = T
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[21])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + U
	x = l & 65535
	y = x << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	aS = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aS
q:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn10157(m, b+240, b+48, 150888, 3796656)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto r
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aN)
	goto g
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn9162(m, b+240, b+224, 443768, 3796296)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aP)
	goto k
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	Fn9162(m, b+240, b+144, 443768, 3796440)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aR)
	goto o
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	Fn9162(m, b+240, b+64, 443768, 3796584)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
r:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto s
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4658498825491578880
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 724232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2479776, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5491536)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694452031086133248
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 722344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2477040, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5486496)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683253230279327744
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 727440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2485320, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5502336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn2411(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, e, d, A, j, B, C, D, E, F, G, H, k int32
	var f, I, g, i, J, l, n, o, p, K, L int32
	var c, q, r, N, O, P, Q, R, S, T, U, V, s, W, X, Y int64
	var Z, aa, ab, ac, ad, t, ae, af, ag, ah, ai, aj, u, v, h, ak int64
	var al, am, an, ao, w, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay float64
	x = m.G0
	b = x - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = e + A
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	at = *(*float64)(unsafe.Add(a, uint32(j)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	au = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	Fn9870(m, b+400, b+144, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if P&4294967167 != 67 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = R
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	av = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = av
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn10157(m, b+352, b+80, 222232, 2958792)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if X&4294967167 != 67 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Z
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	aw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aw
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn10157(m, b+304, b+48, 222240, 2958864)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if af&4294967167 != 67 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ah
j:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4687606746569506816
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4662254757212061696
	Fn10143(m, l0, 7, b+160)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto k
	}
	k = 0
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto l
	}
	f = k
m:
	if f == 0 {
		g = k
		goto n
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = I
n:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[27])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	l = e + J
	n = i & 65535
	o = 3
	p = n << (uint(o) % 32)
	ay = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l+p+i&65528)+8)) = ay
	*(*uint8)(unsafe.Add(a, uint32(l+n+p&524224))) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < uint32(o) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	m.G0 = b + 2512
	return
a:
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn9072(m, b+2496, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn9072(m, b+2496, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn9072(m, b+2496, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = base.I32_trunc_sat_f64_u(ax)
	goto m
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9166(m, b+2496, b+16, 392, b, 2958936, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, h, c, d, K, e, g, L int32
	var i, j, k, N, O, P, Q, R, l, S, T, U, V, W int32
	var f, X, Y, Z, aa, ab, ac, n, o, ad, ae, p, af, ag, ah, ai int64
	var aj, ak, al, am, q, r, an, ao, ap, aq, ar, as, s, at, t, u int64
	var v, w, au, av, aw, ax, x, y, ay, az, aA, aB, aC, aD, z int64
	var A, B, aE, aF, aG float64
	C = m.G0
	b = C - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Fn10157(m, b+448, b+304, 139696, 3214824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	G = Fn10129(m, b+288, 3120, 3)
	a = m.M
	if G != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	H = Fn10129(m, b+272, 3128, 3)
	a = m.M
	if H != 0 {
		goto b
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	o = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	Fn9906(m, b+384, b+256, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(p+-1) {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+384))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto d
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	l = R + l1
	aG = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aG
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn10157(m, b+352, b+128, 376, 3215040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn8763(m, b+336, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	w = 4688568269487996928
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9218(m, b+352, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Fn9876(m, b+352, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
		*(*int64)(unsafe.Add(a, uint32(l0))) = z
		m.G0 = b + 2512
		return
	}
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto i
	}
	d = h
j:
	if d == 0 {
		e = h
		goto k
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
k:
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[28])))
	if int32(uint32(g)>>16) != e {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + L
	j = g & 65535
	k = j << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	aF = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aF
f:
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn9881(m, b+416, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if P == 0 {
		goto h
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	Fn9166(m, b+400, b+160, 127936, b+144, 3214968, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	if p == 0 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	J = Fn10003(m, b+224)
	a = m.M
	if J == 0 {
		goto b
	}
	goto d
i:
	d = base.I32_trunc_sat_f64_u(aE)
	goto j
e:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	Fn9162(m, b+352, b+208, 277256, 3214896)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, r, U, V, W, j, s, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, t, ag, ah, ai, aj, ak, al, u, am, an, ao, ap, aq, ar int64
	var as, at, v, w, x, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, g, aK, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	d = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aI)
	D = 707
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694452031086133248
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 731880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2486184, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5504712)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, g)
	a = m.M
	n = au
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn3407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, N, p, q, r, h, s, d, O, t, P, Q, i int32
	var R, S, T, U int32
	var e, u, j, v, V, W, X, w, Y, Z, aa, x, ab, ac, k, y int64
	var z, A, B, ad, l, C, D, E, F, ae, n, G, H, I, af, o int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, c, at, au, av, aw, f, g float64
	J = m.G0
	b = J - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(u) == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = u
	h = N
	c = as
j:
	s = 2
	Fn9120(m, b+272, s)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = h + base.I32_trunc_sat_f64_u(at)
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681733155453927424
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if t != 0 {
		goto k
	}
	P = Fn10115(m, 195224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(P)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn9394(m, b+224, b+136, 2181120, b+120)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	i = h + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	au = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = au
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn10157(m, b+224, b+104, 101816, 2829696)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = av
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	aw = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10157(m, b+224, b+88, 130952, 2829768)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto n
	}
	B = A
o:
	l = B
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	D = C + -1
	if 3 < uint64(D) {
		goto c
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto p
	}
	E = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(E) {
		goto q
	}
	F = E
r:
	n = F
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674223736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	G = j + -1
	if 3 < uint64(G) {
		goto d
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto s
	}
	H = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(H) {
		goto t
	}
	I = H
u:
	o = I
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto v
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn10004(m, l0, b+24, b+8)
	a = m.M
w:
	m.G0 = b + 2352
	return
a:
	return
i:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+r))) = p
	j = 72
	h = q
	c = base.F64_convert_i32_u(r)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	goto l
b:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	ad = Fn9997(m, f)
	a = m.M
	l = ad
	goto f
n:
	B = 9221120237041090560
	goto o
c:
	n = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	ae = Fn9997(m, g)
	a = m.M
	n = ae
	goto g
q:
	F = 9221120237041090560
	goto r
d:
	o = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
s:
	if base.F64_ge(c, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto d
	}
z:
	af = Fn9997(m, c)
	a = m.M
	o = af
	goto h
t:
	I = 9221120237041090560
	goto u
v:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto w
}
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, r, U, V, W, j, s, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, t, ag, ah, ai, aj, ak, al, u, am, an, ao, ap, aq, ar int64
	var as, at, v, w, x, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, g, aK, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	d = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aI)
	D = 707
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681373615151644672
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 731848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2486112, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5504640)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, g)
	a = m.M
	n = au
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, q, c, d, K, e, k, L, r, s, t, N, O int32
	var P, Q, u, f, R, g, l, S, v, w, x, T, U, y, h, V int32
	var i, n, W, z, A, B, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, o, p, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, C, D, E, F, aJ, aK, G int64
	var aL, aM, aN, aO, aP, aQ float64
	H = m.G0
	b = H - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto g
	}
	d = q
h:
	if d == 0 {
		e = q
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
i:
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(k)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + L
	s = k & 65535
	t = s << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	aM = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aM
j:
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn10157(m, b+272, b+208, 268120, 5939952)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	Fn10157(m, b+256, b+192, 111736, 5940024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	Fn9887(m, b+240, b+176, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	u = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
m:
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[33])))
	if int32(uint32(l)>>16) != g {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + S
	w = l & 65535
	x = w << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	aO = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aO
n:
	o = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn9876(m, b+240, b+128, b+112, b+96, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto o
	}
	h = y
p:
	if h == 0 {
		i = y
		goto q
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = V
q:
	if i == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[34])))
	if int32(uint32(n)>>16) != i {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + W
	A = n & 65535
	B = A << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aQ = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aQ
f:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	Fn10157(m, b+240, b+48, 268120, 5940240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn10157(m, b+240, b+32, 111736, 5940312)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9905(m, b+240, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
		*(*int64)(unsafe.Add(a, uint32(l0))) = G
		m.G0 = b + 2352
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(aL)
	goto h
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	Fn9162(m, b+240, b+224, 677776, 5939880)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(aN)
	goto l
d:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	Fn9162(m, b+240, b+144, 872176, 5940096)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(aP)
	goto p
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9162(m, b+240, b+64, 677776, 5940168)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, N, O, P, r, Q, R, S, T, i, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, s, t, u, ae, j, af, ag, v, w, ah, ai int64
	var aj, b, x, ak, al, y, z, f, am, A, an, B, C, ao, ap, aq int32
	var ar, as, c, e, at, au, D, av, aw, ax, ay, g, E, az, aA, F int32
	var G, H, n, aB, I, aC, o, J, h, aD, aE, K, aF, aG, k, aH int32
	var aI, aJ int32
	var aK, aL, aM, aN, l, p, q, L, aO, aP, aQ, aR float64
	_ = aI
	d = 0
	aj = m.G0
	b = aj - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	x = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if x != 0 {
		goto f
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	z = al + y
	N = int64(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = N
	aK = *(*float64)(unsafe.Add(a, uint32(z)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = aK
	f = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if f == ak {
		goto a
	}
	am = 0
	A = *(*int32)(unsafe.Add(a, _consts[37]))
	if A == am {
		goto a
	}
	if uint32(f) < uint32(A) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	B = int32(uint32(f) >> 5)
	C = an + B&134217472 + B&224
	O = *(*int64)(unsafe.Add(a, uint32(C)))
	P = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if O&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(P^-1) == 0 {
		goto a
	}
g:
	ao = *(*int32)(unsafe.Add(a, _consts[39]))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(f)>>9)))) = uint8(ap)
a:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 320
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn10015(m, b+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = m.G0
	k = aG - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(k))) = 33554836
	aH = *(*int32)(unsafe.Add(a, _consts[35]))
	aI = Fn9991(m, aH, 33554854, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if x != 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ar != 0 {
		goto h
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = as
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + aq
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(c+at)))
	D = c + au
	aL = *(*float64)(unsafe.Add(a, uint32(D)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aL
	r = int64(*(*uint8)(unsafe.Add(a, uint32(D)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn10157(m, b+256, b+160, 710344, 5562384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aw != 72 {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ax = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aM))))
	i = 1
	l = base.F64_convert_i32_u(ax)
k:
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	if i != 1 {
		goto l
	}
	if g != 1 {
		goto b
	}
	if base.F64_ne(l, p) != 0 {
		goto b
	}
	goto a
c:
	return
j:
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn9872(m, b+304, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+304))
	i = T
	l = aN
	goto k
b:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(c+F)))
	H = c + G
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H)+64)))
	q = *(*float64)(unsafe.Add(a, uint32(H)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto m
	}
	L = float64(0)
	if base.F64_gt(q, L)|base.F64_lt(q, L) != 1 {
		goto d
	}
	goto a
l:
	E = base.I32_wrap_i64(i)
	if E&-129 != 67 {
		goto n
	}
	if g&127 == 67 {
		goto o
	}
n:
	if E != g {
		goto b
	}
	if g != 4 {
		goto p
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	az = Fn10146(m, b+128, b+112)
	a = m.M
	if az != 0 {
		goto b
	}
	goto a
o:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	aA = Fn10130(m, b+96, b+80)
	a = m.M
	if aA != 0 {
		goto a
	}
	goto b
p:
	if base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(p) {
		goto b
	}
	goto a
e:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	h = c + o
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(c+aD)))
	K = c + aE
	aO = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	aP = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aP
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	aQ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aQ
	u = int64(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn9876(m, b+304, b+48, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+304))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(h)+64)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = aR
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto a
	}
	Fn10056(m, o)
	a = m.M
	goto a
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+I)))
	o = aC
	J = I
	goto e
m:
	if n&255 == 0 {
		o = G
		J = F
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = Fn10003(m, b+64)
	a = m.M
	if aB != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, r, U, V, W, j, s, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, t, ag, ah, ai, aj, ak, al, u, am, an, ao, ap, aq, ar int64
	var as, at, v, w, x, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, g, aK, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	d = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aI)
	D = 707
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 731952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2486328, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5504856)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, g)
	a = m.M
	n = au
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, G, k int32
	var d, e, H, f, g, I, l, n, o, J, K, L, N int32
	var c, O, P, p, Q, R, h, S, T, U, V, W, q, r, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, i, j, az, aA, aB, aC int64
	var aD, aE, s int64
	var aF, aG, aH, aI float64
	t = m.G0
	b = t - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Fn10157(m, b+368, b+256, 268120, 6104688)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if p == 0 {
		goto c
	}
	if p != 7 {
		goto h
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto c
	}
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	Fn10157(m, b+336, b+240, 625488, 6104760)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	if h == 0 {
		goto d
	}
	if h != 7 {
		goto i
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aG) == 0 {
		goto d
	}
i:
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn10157(m, b+272, b+224, 132312, 6104832)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch z + -11 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn10157(m, b+288, b+176, 293344, 6104904)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	Fn4507(m, b+320, b+160, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn5682(m, b+272, l1, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	F = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if F == 0 {
		goto l
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn9166(m, b+304, b+96, 132312, b+80, 6104976, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto m
	}
	e = k
n:
	if e == 0 {
		f = k
		goto o
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = H
o:
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[43])))
	if int32(uint32(g)>>16) != f {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + I
	n = g & 65535
	o = n << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	aI = *(*float64)(unsafe.Add(a, uint32(l+o+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aI
g:
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	Fn9876(m, b+272, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		m.G0 = b + 2432
		return
	}
a:
	return
l:
	Fn10017(m, 42, 96824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn8796(m, b+288, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
k:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Fn8760(m, b+288, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
m:
	e = base.I32_trunc_sat_f64_u(aH)
	goto n
f:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	Fn9162(m, b+272, b+64, 872176, 6105048)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, l, n, J, K, o, p, L, N, q, r, O, P, s, h int32
	var i, e, t, Q, R, u, S, v, T, w, x, y, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, z, A, j, B, C int32
	var aj, k, ak int32
	var f, al, am, an, ao, ap, aq, D, E, F, d, c, G, H, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, g, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP int64
	_, _, _, _, _, _, _ = N, P, Q, W, Z, ab, ad
	I = m.G0
	b = I - 2544
	m.G0 = b
	l = -1
	n = 0
g:
	if l == 1 {
		y = n
		goto c
	}
	if 33030144 <= uint32(b+496) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+496)) < 131073 {
		goto d
	}
	Fn8678(m, b+496)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	p = base.B2i32(uint32(o&-5) < 3) | base.B2i32(o&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(p)
	if p == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto i
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	Fn10004(m, l0, b+296, b+280)
	a = m.M
b:
	m.G0 = b + 2544
	return
j:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto b
a:
	ai = int32(m.ExcTag)
	aN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ai == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
c:
	if y != 0 {
		goto m
	}
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	E = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	Fn9121(m, b+464, b+168, b+152, b+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	W = Fn10113(m, V+4690, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn4654(m, b+432, b+120, l1, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto n
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aa + -1
	goto b
h:
	N = 0
	q = *(*int32)(unsafe.Add(a, _consts[44]))
	r = q + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = r
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	if q < O {
		v = r
		goto e
	}
	P = 0
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	if s <= h {
		t = h
		goto o
	}
	i = h
p:
	if i != 0 {
		goto q
	}
	e = 8
r:
	if e < s {
		i = e
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = e
	t = e
o:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[46]))
	u = Fn8674(m, R, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[46])) = u
	if u != 0 {
		goto s
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto b
e:
	T = *(*int32)(unsafe.Add(a, _consts[46]))
	w = T + v*164 + -164
	x = b + 316
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = 0
	goto c
s:
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	v = S
	goto e
q:
	e = i << 1
	goto r
t:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = ae + -1
	aD = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn10157(m, b+480, b+264, 535352, 4456320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn9870(m, b+432, b+248, b+232, b+216)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	Fn10004(m, l0, b+200, b+184)
	a = m.M
	goto b
n:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = ac + -1
	goto b
k:
	z = int32(aN)
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	B = b + 316
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C == 0 {
		goto f
	}
	if B == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj == B {
		goto u
	}
	k = 0
v:
	if k != 0 {
		goto w
	}
	Fn66(m, j, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = k
	n = A
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = C
	goto v
}
func Fn4837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, h, A, B, C, i, D, E, F int32
	var j, G, H, I, J int32
	var c, K, L, N, O, P, g, Q, R, k, e, S, T, U, V, W int64
	var X, Y, l, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var f, n, am, an, ao, ap, aq, ar, as, at, au, o, d, p, q, r int64
	var s, av, aw int64
	var ax, ay, az, aA float64
	t = m.G0
	b = t - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+560)) < 131073 {
		goto d
	}
	Fn8678(m, b+560)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if K&4294967167 == 67 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Fn4835(m, b+544, l1, b+336, b+320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if g == 0 {
		goto b
	}
	if g != 7 {
		goto f
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto b
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	Fn10157(m, b+528, b+304, 54560, 4452792)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if y != 6 {
		goto b
	}
	if base.I32_wrap_i64(g) != 32 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	h = z + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	ay = *(*float64)(unsafe.Add(a, uint32(h)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	S = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	Fn8768(m, b+512, b+224, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
h:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn10004(m, l0, b+176, b+160)
	a = m.M
c:
	m.G0 = b + 2608
	return
a:
	return
e:
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	q = 4692713703202619392
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	s = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn9118(m, b+464, b+64, b+48, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn10015(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	j = F + l1
	aA = *(*float64)(unsafe.Add(a, uint32(j)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aA
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(j)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn9870(m, b+496, b+144, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto c
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Fn10157(m, b+480, b+288, 54560, 6252432)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	i = C + l1
	az = *(*float64)(unsafe.Add(a, uint32(i)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = az
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn9870(m, b+368, b+272, b+256, b+240)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	goto h
i:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto c
j:
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto c
}
func Fn4854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, c, i, B, j, C, D, E, h, F, k, d, G int32
	var H, l, I, J, n, e, o, K, L, N, O, f, P, Q int32
	var p, q, R, S, T, U, V, W, X, Y, Z, r, aa, ab, ac, ad int64
	var ae, s, t, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, g, u int64
	var v, aq, ar, as, at, au, av, aw, ax, ay, az, w int64
	var aA, aB, x, aC, aD, aE, aF, aG float64
	y = m.G0
	b = y - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = c + B
	aA = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aA
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	Fn10157(m, b+432, b+304, 487464, 6060192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	aB = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aB
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	Fn10157(m, b+432, b+288, 139696, 6060264)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	E = Fn10129(m, b+272, 594400, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	if E != 0 {
		goto c
	}
	x = float64(1)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = x
	h = Fn10106(m, 0, 2)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Fn10157(m, b+400, b+256, 128032, 6060336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+400))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	k = 3
	Fn9120(m, b+400, k)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = c + base.I32_trunc_sat_f64_u(aD)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(Z)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(G)
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if l != 0 {
		goto e
	}
	I = Fn10115(m, 887784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(I)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn9394(m, b+352, b+240, 2601744, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	Fn10112(m, h, 0, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+h))) = 1
	n = 4
	Fn9120(m, b+384, n)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = c + base.I32_trunc_sat_f64_u(aE)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 122161091
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695872256511836160
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = s
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if o != 0 {
		goto g
	}
	K = Fn10115(m, 887824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	Fn9394(m, b+352, b+192, 2601816, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn9876(m, b+352, b+160, b+144, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	f = c + O
	aF = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aF
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	u = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	aG = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aG
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn9876(m, b+416, b+96, b+80, b+64, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn9901(m, b+352, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = b + 2528
		return
	}
a:
	return
c:
	x = float64(0)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto h
}
func Fn5654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, C, h, f, i, D, d, k, E, F, G, H, I int32
	var J, K, g, j, L, e, l, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y int32
	var c, n, Z, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj, ak, al int64
	var p, q, am, an, ao, ap, r, aq, ar, as, at, au, s, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, t, u, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, v, w, aV, aW, x, y float64
	z = m.G0
	b = z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	h = C + l1
	aT = *(*float64)(unsafe.Add(a, uint32(h)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aT
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	f = b + 400
	i = b + 336
	D = m.G0
	d = D - 48
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if k == 6 {
		goto i
	}
	if k != 33 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	Fn8721(m, d+32, d+16)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	Fn8779(m, f, d)
	a = m.M
d:
	m.G0 = d + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(o+-1) {
		goto k
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+400))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*float64)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(aU))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+464, 4)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	Fn10157(m, b+448, b+304, 376, 5274312)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	Fn9306(m, b+384, b+288, b+272)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = -2251799813685248
	p = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	Fn9895(m, b+512, b+256, b+240, b+224, 0, b+376)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	r = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))))
	aV = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	g = b + 360
	j = b + 208
	L = m.G0
	e = L - 48
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l == 6 {
		goto l
	}
	if l != 33 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as
	Fn8721(m, e+32, e+16)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	Fn8779(m, g, e)
	a = m.M
g:
	m.G0 = e + 48
	s = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if 1 < uint64(s+-1) {
		goto n
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+360))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto b
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if o == 0 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	H = Fn10003(m, b+320)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(aW))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(P)>>4) & 1)
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto g
b:
	Fn9120(m, b+384, 4)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn10157(m, b+432, b+176, 376, 5274384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	Fn9306(m, b+384, b+160, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -2251799813685248
	t = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn9895(m, b+416, b+128, b+112, b+96, 0, b+352)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	Fn5620(m, b+384, b+80, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn10157(m, b+496, b+32, 631168, 5274456)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9881(m, l0, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = b + 2576
	return
n:
	if s == 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Q = Fn10003(m, b+192)
	a = m.M
	if Q == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, i, E, e, g, F, c, j, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V int32
	var d, W, X, Y, Z, aa, k, ab, ac, ad, ae, l, af, ag, ah, ai int64
	var aj, ak, al, am, n, o, p, an, h, q, r, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, s, aA, aB, aC, aD, aE, aF, aG, aH int64
	var t, u, aI, aJ, v int64
	var aK, f, aL, w, x, y, z float64
	A = m.G0
	b = A - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+464)) < 131073 {
		goto d
	}
	Fn8678(m, b+464)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	i = D + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	aK = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aK
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Fn10157(m, b+368, b+312, 316048, 4828272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = b + 352
	g = b + 296
	F = m.G0
	c = F - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto j
	}
	if j != 33 {
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	Fn8721(m, c+32, c+16)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(l+-1) {
		goto l
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(aL))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+400, 4)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	Fn10157(m, b+384, b+264, 376, 4828344)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	Fn9306(m, b+368, b+248, b+232)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = k + -1
	if 3 < uint64(n) {
		goto c
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto m
	}
	o = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(o) {
		goto n
	}
	p = o
o:
	h = p
h:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	Fn9895(m, b+448, b+216, b+200, b+184, 1, b+344)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn6815(m, b+368, l1, b+168, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn10157(m, b+432, b+136, 643736, 4843176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn9881(m, b+328, b+120, b+104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+336))
	if 1 < uint64(s+-1) {
		goto p
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+328))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
i:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn10157(m, b+368, b+40, 643864, 4843896)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn9881(m, b+368, b+24, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2512
	return
l:
	if l == 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	J = Fn10003(m, b+280)
	a = m.M
	if J == 0 {
		goto g
	}
	goto f
c:
	h = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
q:
	an = Fn9997(m, f)
	a = m.M
	h = an
	goto h
n:
	p = 9221120237041090560
	goto o
b:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn5720(m, b+368, l1, b+72, b+56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto i
p:
	if s == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	R = Fn10003(m, b+88)
	a = m.M
	if R != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, r, Q, k, h, s, l, n, c, t, R, S, u int32
	var T, U, V, W, v, X, Y, f, Z, w, aa, x, i, ab int32
	var g, y, ac, ad, ae, af, d, ag, ah, ai, aj, e, z, A, ak, al int64
	var B, C, am, D, an, E, F, j, ao, ap, aq, ar, G, as, at, o int64
	var au, av, aw, H int64
	var ax, ay, p, I, J, K, q, L float64
	N = m.G0
	b = N - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+288)) < 131073 {
		goto h
	}
	Fn8678(m, b+288)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = 0
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if y == 72 {
		k = r
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	Fn9115(m, b+272, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn10116(m, b+128)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+272))
	k = base.I32_trunc_sat_f64_u(ay)
k:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	s = base.I32_trunc_sat_f64_u(ax)
	l = h + s
	n = h + k
	c = r
b:
	if y != 72 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t <= c {
		goto i
	}
	if uint32(t) <= uint32(c) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(R) <= uint32(c) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+S+c<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	if base.I32_wrap_i64(C) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(s)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9424(m, b+240, b+80, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
n:
	f = c + 1
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9870(m, b+176, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(G+-1) {
		goto o
	}
	w = 1
	J = *(*float64)(unsafe.Add(a, uint32(b)+176))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != w {
		c = f
		goto b
	}
	x = w
p:
	i = x
	o = 2
	q = float64(1)
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if au != 0 {
		goto q
	}
	if k == 0 {
		goto r
	}
q:
	Fn10117(m)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn9116(m, b+224, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
r:
	if i != 0 {
		goto s
	}
	H = 2
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	if i != 0 {
		goto u
	}
	L = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2336
	return
a:
	return
i:
	i = 0
	o = 0
	q = float64(0)
	goto j
w:
	x = 1
	goto p
c:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	goto d
l:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn9207(m, b+224, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(U) < 3 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(V) <= 2 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+W)+16))
	if e == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(e) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(A+-1) {
		goto y
	}
	p = float64(0)
	I = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_gt(I, p)|base.F64_lt(I, p) != 1 {
		f = c
		goto e
	}
	i = 0
	o = 0
	q = p
	goto j
m:
	if d&4398046511104 != 0 {
		u = b + 224
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
f:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	goto g
x:
	if e&4398046511104 != 0 {
		v = b + 192
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
y:
	if A == 0 {
		f = c
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	X = Fn10003(m, b+96)
	a = m.M
	if X != 0 {
		goto i
	}
	f = c
	goto e
o:
	if G == 0 {
		c = f
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	aa = Fn10003(m, b+16)
	a = m.M
	if aa == 0 {
		c = f
		goto b
	}
	goto w
s:
	H = o
	goto t
u:
	L = q
	goto v
}
func Fn6065(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, e, f, d, g, ap int64
	var aq, h, ar, as, at, au int64
	i = m.G0
	a = i - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+544)) < 131073 {
		goto b
	}
	Fn8678(m, a+544)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	Fn10157(m, a+528, a+176, 128016, 5872416)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	Fn10157(m, a+512, a+160, 222232, 5872488)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if C&4294967167 != 67 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = E
e:
	H = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	Fn10157(m, a+480, a+128, 128016, 5872560)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	Fn10157(m, a+464, a+112, 222240, 5872632)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if O&4294967167 != 67 {
		goto f
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Q
g:
	T = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	Fn10157(m, a+432, a+80, 128040, 5872704)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Fn10157(m, a+416, a+64, 222232, 5872776)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if Z&4294967167 != 67 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ab
i:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ah
	Fn10157(m, a+384, a+32, 128040, 5872848)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aj
	Fn10157(m, a+368, a+16, 222240, 5872920)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if ak&4294967167 != 67 {
		goto j
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = am
c:
	e = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	ap = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	h = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = h
	ar = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4663697316467703808
	at = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g
	Fn10143(m, l0, 9, a+192)
	b = m.M
	m.G0 = a + 2592
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	Fn9072(m, a+336, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	R = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	Fn9072(m, a+336, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ad
	Fn9072(m, a+336, a+48)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	an = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ao
	Fn9072(m, a+336, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, n, c, d, R, e, j, S, o, p, q, T, U int32
	var r, f, V, g, k, W, s, t, u, X, Y, Z, v, h, aa, i int32
	var l, ab, w, x, y, ac, ad, ae int32
	var z, af, ag, ah, ai, A, B, C, D, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, E, F, G, H, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, I, J, K, L, aD, aE, aF, aG, N int64
	var aH, aI, aJ, aK, aL, aM float64
	O = m.G0
	b = O - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if af == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = R
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[57])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + S
	p = j & 65535
	q = p << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	aI = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aI
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	C = 4689171351615832064
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn9870(m, b+304, b+208, b+192, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = V
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[58])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + W
	t = k & 65535
	u = t << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	aK = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aK
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	Fn10157(m, b+320, b+144, 128032, 3972480)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = 4683535255011852288
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn9933(m, b+304, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aa
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[59])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + ab
	x = l & 65535
	y = x << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aM = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aM
q:
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	K = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	Fn9870(m, b+304, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto r
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
s:
	m.G0 = b + 2400
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aH)
	goto g
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	Fn9162(m, b+304, b+224, 241168, 3972336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aJ)
	goto k
d:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	Fn9162(m, b+304, b+160, 442120, 3972408)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aL)
	goto o
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9162(m, b+304, b+48, 444056, 3972552)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
r:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto s
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, F, h, e, G, H, f int32
	var i, I, J, j, c, K, k, L, N, O int32
	var d, P, Q, R, S, T, U, V, W, X, Y, l, n, Z, aa, o int64
	var p, ab, ac, ad, ae, g, af, q, ag, ah, ai, aj, ak, al, am, an int64
	var r, ao, ap, aq, ar, s, as, at, au, av, aw, ax, ay, az, aA, t int64
	var aB, u, v, aC, aD, aE float64
	w = m.G0
	b = w - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	Fn10157(m, b+400, b+288, 694432, 6047592)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	Fn10157(m, b+384, b+272, 183536, 6047664)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	Fn10157(m, b+368, b+256, 111736, 6047736)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn9900(m, b+416, b+240, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if l == 0 {
		goto f
	}
	if l != 7 {
		goto e
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		goto e
	}
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
g:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	E = Fn10129(m, b+192, 596928, 4)
	a = m.M
	if E == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn10157(m, b+320, b+176, 887112, 6047880)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if g != 1 {
		goto h
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(v, u) != 0 {
		goto b
	}
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2480
	return
a:
	return
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	Fn10157(m, b+320, b+208, 139696, 6047808)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	goto g
b:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = f + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1120)))
	aC = *(*float64)(unsafe.Add(a, uint32(i)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn10157(m, b+352, b+96, 592584, 6047952)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn10157(m, b+320, b+80, 128032, 6048024)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	j = 2
	Fn9120(m, b+336, j)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = f + base.I32_trunc_sat_f64_u(aE)
	K = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695867583587418112
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	if k != 0 {
		goto i
	}
	L = Fn10115(m, 887192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn9394(m, b+320, b+64, 2601240, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9870(m, b+320, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
h:
	h = base.I32_wrap_i64(q)
	e = base.I32_wrap_i64(g)
	if e&-129 != 67 {
		goto k
	}
	if h&-129 == 67 {
		goto l
	}
k:
	if e != h {
		goto b
	}
	if e != 4 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	G = Fn10146(m, b+160, b+144)
	a = m.M
	if G != 0 {
		goto b
	}
	goto c
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	H = Fn10130(m, b+128, b+112)
	a = m.M
	if H != 0 {
		goto c
	}
	goto b
m:
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(u) {
		goto b
	}
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto j
}
func Fn7091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, I, J, K, L, o, N, O, P, p, c, f, Q int32
	var g, k, R, q, r, s, S, T, t, u, l, h, U, V, W, X int32
	var d, v, Y, i, w, x, Z, j, aa, y, ab, ac, ad, n int32
	var e, ae, af, ag, ah, ai, aj, z, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, A, aB, aC, aD, aE, B, aF int64
	var aG, aH, aI, aJ, C, aK, aL, aM, aN, aO, D int64
	var aP, aQ, aR, aS, aT, aU, E float64
	F = m.G0
	b = F - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	I = Fn10129(m, b+272, 265576, 4)
	a = m.M
	if I != 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	J = Fn10129(m, b+112, 220904, 5)
	a = m.M
	if J != 0 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn10155(m, b+368, b+96, 245448, 3320232, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	o = L + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(o)+144)))
	aP = *(*float64)(unsafe.Add(a, uint32(o)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn10157(m, b+336, b+80, 241616, 3320304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	Fn9876(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn10015(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	m.G0 = b + 2448
	return
g:
	E = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if D != 1 {
		goto h
	}
	n = base.F64_eq(E, float64(27))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	goto c
f:
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto i
	}
	f = p
j:
	if f == 0 {
		g = p
		goto k
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Q
k:
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[65])))
	if int32(uint32(k)>>16) != g {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + R
	r = k & 65535
	s = r << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aw
	aR = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aR
l:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	T = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[61]))))
	l = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	if uint32(U) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62]))) = h + u
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(h)>>4)))) = uint8(W)
	d = h
n:
	v = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Y + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	w = c + d
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = -536561674111000
	x = c + l1
	aS = *(*float64)(unsafe.Add(a, uint32(x)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aS
	A = int64(*(*uint8)(unsafe.Add(a, uint32(x)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	Fn9878(m, b+320, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+320))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	Fn9120(m, b+352, 2)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = c + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = aT
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aa)
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if y != 0 {
		goto o
	}
	ab = Fn10115(m, 291592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(ab)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	Fn9394(m, b+2432, b+208, 2219568, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	Fn10112(m, d, 1, b+176)
	a = m.M
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(d)
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	Fn9870(m, l0, b+160, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
i:
	f = base.I32_trunc_sat_f64_u(aQ)
	goto j
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	Fn9162(m, b+2432, b+256, 245184, 3320160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	X = Fn10019(m, u, 72)
	a = m.M
	d = X
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(y)
	goto p
h:
	if base.I32_wrap_i64(D) != 1 {
		n = 0
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(E) == 27)
	goto d
}
func Fn7170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, k, l, n, o, H, e, h, I, c, p, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var d, Z, aa, ab, q, ac, ad, ae, af, ag, r, ah, ai, aj, ak, s int64
	var al, am, an, ao, ap, aq, ar, as, t, u, v, at, i, w, x, y int64
	var z, au, j, A, B, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI int64
	var aJ, f, aK, C, D, g float64
	E = m.G0
	b = E - 4464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aJ = *(*float64)(unsafe.Add(a, uint32(n)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aJ
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	o = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+o))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(o)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	Fn7171(m, b+2416, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	r = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	f = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e = b + 256
	h = b + 192
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto k
	}
	if p != 33 {
		goto l
	}
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	Fn8721(m, c+32, c+16)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	s = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(s+-1) {
		goto m
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+256))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+288, 4)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	Fn10157(m, b+272, b+160, 376, 3759432)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	Fn9306(m, b+2416, b+144, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = r + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	u = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(u) {
		goto o
	}
	v = u
p:
	i = v
h:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto c
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	y = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(y) {
		goto r
	}
	z = y
s:
	j = z
i:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9895(m, b+352, b+112, b+96, b+80, 2, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2416) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+2416)) < 131073 {
		goto j
	}
	Fn8678(m, b+2416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn10157(m, b+336, b+64, 438040, 3759504)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto t
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn9166(m, b+320, b+48, 437928, b+32, 3759576, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto u
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn10004(m, l0, b+16, b)
	a = m.M
v:
	m.G0 = b + 4464
	return
m:
	if s == 0 {
		goto g
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	N = Fn10003(m, b+176)
	a = m.M
	if N == 0 {
		goto g
	}
	goto f
b:
	i = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	at = Fn9997(m, f)
	a = m.M
	i = at
	goto h
o:
	v = 9221120237041090560
	goto p
c:
	j = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	au = Fn9997(m, g)
	a = m.M
	j = au
	goto i
r:
	z = 9221120237041090560
	goto s
t:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto v
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, g, e, c, C, D, E, F, G, H, I, J, K int32
	var L, k, f, N, O, l, P, Q, R int32
	var d, n, o, p, S, T, h, U, V, W, X, Y, Z, q, aa, ab int64
	var r, ac, ad, ae, af, ag, i, ah, ai, aj, ak, s, t, u, al, am int64
	var an, ao, ap, aq, ar, as, at, v int64
	var au, av, aw, w, x, y, ax, ay, j float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 5)
	a = m.M
	c = g + e
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = au
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	av = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = av
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	aw = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aw
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	Fn7439(m, b+320, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = w
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	if h&4294967295 != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto b
	}
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	Fn10157(m, b+304, b+176, 104176, 5400600)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn9881(m, b+240, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(q+-1) {
		goto i
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	Fn10157(m, b+288, b+112, 214592, 5400672)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn10157(m, b+272, b+96, 368, 5400744)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	ax = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ax
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto k
	}
l:
	Fn10056(m, e)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	K = Fn10113(m, J+8529, e)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	Fn10157(m, b+224, b+80, 217536, 5402328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	k = 3
	Fn9120(m, b+256, k)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = g + base.I32_trunc_sat_f64_u(ay)
	N = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(N)
	O = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(O)
	j = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = j
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = j
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	if l != 0 {
		goto m
	}
	P = Fn10115(m, 706176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(P)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn9394(m, b+224, b+64, 2465880, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn9870(m, b+224, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2384
		return
	}
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 195
	r = 4694053320682110976
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = r
	goto l
i:
	if q == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	F = Fn10003(m, b+128)
	a = m.M
	if F != 0 {
		goto j
	}
	goto b
m:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto n
}
func Fn7493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, g, f int32
	var G, H, I, J, K, L, N, O int32
	var c, h, P, Q, R, S, i, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, d, j, ae, af, ag, ah, ai, aj, ak, al, k, l, am, an int64
	var ao, ap, n, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, o int64
	var aC, p, aD, e, q, r, s float64
	t = m.G0
	b = t - 4464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if w != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4607182418800017408
i:
	if 33030144 <= uint32(b+2416) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+2416)) < 131073 {
		goto e
	}
	Fn8678(m, b+2416)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h == 0 {
		goto f
	}
	if h != 7 {
		goto j
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto f
	}
j:
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	Fn10157(m, b+352, b+272, 439760, 3767928)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	Fn10157(m, b+2416, b+256, 439776, 3768000)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	p = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = p
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	Fn10157(m, b+320, b+240, 440024, 3768072)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn7479(m, b+304, b, b+224, b+208)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	if base.I32_wrap_i64(i) != 72 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(p))))
	d = 1
	e = base.F64_convert_i32_u(E)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if j != 1 {
		goto m
	}
	if d != 1 {
		goto b
	}
	if base.F64_eq(q, e) != 0 {
		goto c
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(n+-1) {
		goto n
	}
	r = *(*float64)(unsafe.Add(a, uint32(l6)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto g
	}
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn7480(m, b+2416, b, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
q:
	m.G0 = b + 4464
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn9872(m, b+2416, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	d = ad
	e = aD
	goto l
c:
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Fn9873(m, b+2416, b+112, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
m:
	g = base.I32_wrap_i64(d)
	f = base.I32_wrap_i64(j)
	if f&-129 != 67 {
		goto r
	}
	if g&-129 == 67 {
		goto s
	}
r:
	if f != g {
		goto b
	}
	if f != 4 {
		goto t
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	G = Fn10146(m, b+176, b+160)
	a = m.M
	if G == 0 {
		goto c
	}
	goto b
s:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	H = Fn10130(m, b+144, b+128)
	a = m.M
	if H == 0 {
		goto b
	}
	goto c
t:
	if base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(e) {
		goto c
	}
	goto b
g:
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn7479(m, b+2416, b, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
n:
	if n == 0 {
		goto h
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	J = Fn10003(m, b+64)
	a = m.M
	if J == 0 {
		goto h
	}
	goto g
p:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto q
}
func Fn7577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, N, p, q, r, h, s, d, O, t, P, Q, i int32
	var R, S, T, U int32
	var e, u, j, v, V, W, X, w, Y, Z, aa, x, ab, ac, k, y int64
	var z, A, B, ad, l, C, D, E, F, ae, n, G, H, I, af, o int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, c, at, au, av, aw, f, g float64
	J = m.G0
	b = J - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(u) == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = u
	h = N
	c = as
j:
	s = 2
	Fn9120(m, b+272, s)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = h + base.I32_trunc_sat_f64_u(at)
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681450031209775104
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	if t != 0 {
		goto k
	}
	P = Fn10115(m, 178624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(P)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn9394(m, b+224, b+136, 2164560, b+120)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	i = h + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	au = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = au
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn10157(m, b+224, b+104, 97696, 2762736)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = av
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	aw = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10157(m, b+224, b+88, 130952, 2762808)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto n
	}
	B = A
o:
	l = B
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	D = C + -1
	if 3 < uint64(D) {
		goto c
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto p
	}
	E = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(E) {
		goto q
	}
	F = E
r:
	n = F
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674223736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	G = j + -1
	if 3 < uint64(G) {
		goto d
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto s
	}
	H = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(H) {
		goto t
	}
	I = H
u:
	o = I
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto v
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn10004(m, l0, b+24, b+8)
	a = m.M
w:
	m.G0 = b + 2352
	return
a:
	return
i:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+r))) = p
	j = 72
	h = q
	c = base.F64_convert_i32_u(r)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	goto l
b:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	ad = Fn9997(m, f)
	a = m.M
	l = ad
	goto f
n:
	B = 9221120237041090560
	goto o
c:
	n = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	ae = Fn9997(m, g)
	a = m.M
	n = ae
	goto g
q:
	F = 9221120237041090560
	goto r
d:
	o = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
s:
	if base.F64_ge(c, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto d
	}
z:
	af = Fn9997(m, c)
	a = m.M
	o = af
	goto h
t:
	I = 9221120237041090560
	goto u
v:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto w
}
func Fn7608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, A, e, f, d, B, C, i, j, D, E, F, G, H int32
	var k, l, I, J, n, o, K, L int32
	var c, p, N, O, P, Q, q, R, S, T, U, V, r, s, t, W int64
	var X, Y, u, v, w, Z, aa, ab, g, ac, ad, ae, af, ag, ah, x int64
	var h, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay float64
	y = m.G0
	b = y - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	c = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	d = e + f
	av = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = av
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	Fn10157(m, b+512, b+304, 721928, 5515224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	Fn10157(m, b+496, b+288, 722080, 5515296)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+496))
	q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aw
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto d
	}
	Fn10056(m, f)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(i)
	j = e + i
	R = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[69]))))
	ax = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn10157(m, b+464, b+272, 721928, 5515368)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	Fn10157(m, b+448, b+256, 722080, 5515440)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9120(m, b+432, 2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = Fn10113(m, F+5933, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(G)
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	s = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Fn9217(m, b+384, b+240, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	l = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+l))) = k
	u = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l)
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn9432(m, b+384, b+192, b+176, b+160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn9876(m, b+480, b+144, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(n)
	o = e + n
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+3168)))
	ay = *(*float64)(unsafe.Add(a, uint32(o)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn9876(m, b+384, b+80, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2576
	return
a:
	return
e:
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto f
}
func Fn7638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, N, n, d, e, O, f, k, P, o, p, q, Q int32
	var R, S, r, T, U, s, g, h, V, i, l, W, t, u, v, X int32
	var Y, Z, aa int32
	var c, w, ab, ac, ad, ae, af, ag, x, y, z, A, ah, ai, j, B int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, C, D, E int64
	var F, aw, ax, ay, az, aA, aB, G int64
	var H, I, aC, aD, aE, aF, aG float64
	J = m.G0
	b = J - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(w+-1) {
		goto h
	}
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto c
	}
d:
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto i
	}
	h = s
j:
	if h == 0 {
		i = s
		goto k
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = V
k:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[71])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	t = g + W
	u = l & 65535
	v = u << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	aG = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aG
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	E = 4684024537686212608
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9900(m, b+384, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn10157(m, b+368, b+32, 435272, 4325928)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn9881(m, b+320, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
l:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2464
	return
a:
	return
c:
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == 7 {
		goto m
	}
	e = n
n:
	if e == 0 {
		f = n
		goto o
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = O
o:
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[72])))
	if int32(uint32(k)>>16) != f {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + P
	p = k & 65535
	q = p << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	aD = *(*float64)(unsafe.Add(a, uint32(o+q+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aD
p:
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	z = 4684024537686212608
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	Fn9900(m, b+384, b+224, b+208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn10157(m, b+368, b+192, 435256, 4325784)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = d + l1
	aE = *(*float64)(unsafe.Add(a, uint32(r)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aE
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	B = int64(*(*uint8)(unsafe.Add(a, uint32(r)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn9870(m, b+336, b+176, b+160, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	Fn9870(m, b+320, b+128, b+112, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
h:
	if w == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	N = Fn10003(m, b+256)
	a = m.M
	if N == 0 {
		goto d
	}
	goto c
m:
	e = base.I32_trunc_sat_f64_u(aC)
	goto n
g:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn9162(m, b+320, b+240, 430584, 4325712)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto p
i:
	h = base.I32_trunc_sat_f64_u(aF)
	goto j
e:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn9162(m, b+320, b+80, 430584, 4325856)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, e, f, d, G, g, c, H, I, J, k, h int32
	var K, l, L, N, O, P, Q, R, S, T, n, o, U, p, q, V int32
	var W int32
	var r, s, X, Y, Z, t, u, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, v, al, am, an, w, ao, ap, aq, x, i, ar, y, z, j int64
	var as, A, B int64
	var at, au, av, aw, ax, ay, az float64
	_ = F
	C = m.G0
	b = C - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	f = 6
	d = Fn10114(m, l1, f)
	a = m.M
	G = Fn10113(m, e+4547, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + g
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(G)
	Fn10056(m, d)
	a = m.M
	H = Fn10113(m, e+4563, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(H)
	Fn10056(m, d)
	a = m.M
	I = Fn10113(m, e+4549, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(I)
	Fn10056(m, d)
	a = m.M
	J = Fn10113(m, e+4556, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(J)
	Fn10056(m, d)
	a = m.M
	k = 2
	Fn9120(m, b+336, k)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(b)+336))
	h = g + base.I32_trunc_sat_f64_u(at)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(K)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	if l != 0 {
		goto c
	}
	L = Fn10115(m, 516096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	Fn9394(m, b+352, b+224, 2313312, b+208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn9304(m, b+352, b+192, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	au = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = au
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P == 0 {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	Fn9166(m, b+272, b+144, 516120, b+128, 4424856, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	R = Fn10113(m, e+4560, d)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(R)
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn9166(m, b+352, b+112, 516744, b+96, 4425288, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	av = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = av
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9166(m, b+272, b+80, 516872, b+64, 4425360, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(n)
	o = g + n
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2752)))
	aw = *(*float64)(unsafe.Add(a, uint32(o)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9881(m, b+272, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+272))
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ax
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(p)
	q = g + p
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+3360)))
	ay = *(*float64)(unsafe.Add(a, uint32(q)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn9881(m, b+272, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+272))
	A = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = az
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2416
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(l)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8002(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, e, c, A, B, h, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P int32
	var d, Q, R, S, T, f, i, U, V, W, X, Y, Z, j, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, k, ak, al, am, an, l, n, o int64
	var ao, ap, aq, ar, as, p, at, au, av, aw, ax, ay, q int64
	var g, r, s, t, u float64
	v = m.G0
	b = v - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn10157(m, b+352, b+224, 721928, 5544888)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn10157(m, b+336, b+208, 723760, 5544960)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	g = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = r
	if i != 72 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(r))))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
e:
	h = base.I32_wrap_i64(f)
	if h == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn9166(m, b+304, b+176, 725136, b+160, 5545032, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = g
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = s
	if j != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(s))))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(D)
h:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn9166(m, b+272, b+128, 724936, b+112, 5545104, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = g
	if h != 72 {
		goto i
	}
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = t
	if k != 72 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(t))))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(G)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g))
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn9083(m, b+272, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2416
	return
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	Fn9872(m, b+320, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
m:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn9872(m, b+272, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	if p != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	J = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(u))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(J)
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if L == 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn9166(m, b+272, b+80, 352, b+64, 5545176, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	Fn9872(m, b+272, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	goto k
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9872(m, b+288, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, r, U, V, W, j, s, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, t, ag, ah, ai, aj, ak, al, u, am, an, ao, ap, aq, ar int64
	var as, at, v, w, x, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, g, aK, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	d = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aI)
	D = 707
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681376913686528000
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 731816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2486040, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5504568)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, g)
	a = m.M
	n = au
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn8092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, e, d, v, w, i, x, y, z, A, B, C, D int32
	var E, f, g, j, k, F, G, H, I, J, K int32
	var c, L, N, O, l, P, Q, R, h, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, n, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, o, p, at, q, r, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD float64
	s = m.G0
	b = s - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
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
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	v = Fn10129(m, b+352, 96784, 10)
	a = m.M
	if v != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = e + w
	O = int64(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	aA = *(*float64)(unsafe.Add(a, uint32(i)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	aB = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aB
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn9878(m, b+512, b+256, b+240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	S = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn9870(m, b+496, b+224, b+208, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn10157(m, b+480, b+176, 261248, 4289568)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if A != 72 {
		goto e
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+480))
	B = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aC))+12))
	if B == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	Fn10157(m, b+464, b+96, 111680, 4289640)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	Fn9870(m, b+384, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2624
	return
a:
	return
d:
	aD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aD
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	Fn10157(m, b+544, b+336, 454800, 4289496)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	r = 4691876425098067968
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	Fn9870(m, b+432, b+320, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	Fn10015(m, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn10157(m, b+448, b+160, 111680, 6242496)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn9870(m, b+384, b+144, b+128, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	f = Fn10049(m, E, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	j = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + j
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn10109(m, f, k, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(f)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn9301(m, b+384, b+j, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	var c, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK int64
	var aL, aM float64
	d = m.G0
	b = d - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	Fn10157(m, b+528, b+432, 262352, 4536096)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	Fn8201(m, b+544, l1, b+416, b+400)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if i != 7 {
		goto d
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto e
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	Fn8200(m, b+448, l1, b+384, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = O
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	Fn10004(m, l0, b+288, b+272)
	a = m.M
b:
	m.G0 = b + 2608
	return
a:
	return
e:
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Fn10157(m, b+496, b+256, 590296, 4536672)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn10157(m, b+480, b+240, 590264, 4536744)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn10157(m, b+464, b+224, 590280, 4536816)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn8197(m, b+512, l1, b+208, b+192, b+176, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if q != 7 {
		goto g
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto h
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto i
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
f:
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
h:
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn8198(m, b+448, l1, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto j
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
i:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto b
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto b
}
func Fn8407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y int32
	var g, h, Z, aa, ab, ac, ad, ae, e, af, ag, i, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, j, ar, as, at, au, k, l, c, n, o int64
	var p, q, av, aw, r, d, s, t, u, v, ax, ay int64
	var w, x, az, y, f, z, A, B, C, D float64
	E = m.G0
	b = E - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+464)) < 131073 {
		goto d
	}
	Fn8678(m, b+464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(h+-1) {
		goto i
	}
	w = *(*float64)(unsafe.Add(a, uint32(l5)))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto e
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(i+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(l5)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto f
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
l:
	m.G0 = b + 2528
	return
a:
	return
g:
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	t = 4684294467790831616
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	v = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	Fn9125(m, b+432, b+208, b+192, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn10015(m, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	Fn10157(m, b+448, b+256, 146936, 2723208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if J != 72 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(b)+448))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(az))))
	f = base.F64_convert_i32_u(L)
n:
	z = float64(0)
	if base.F64_gt(f, z)|base.F64_lt(f, z) != 1 {
		goto b
	}
	goto g
i:
	if h == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	H = Fn10003(m, b+272)
	a = m.M
	if H == 0 {
		goto b
	}
	goto e
o:
	if e == 0 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	O = Fn10003(m, b+224)
	a = m.M
	if O != 0 {
		goto g
	}
	goto b
m:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	Fn9872(m, b+2512, b+240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = y
	if 1 < uint64(e+-1) {
		goto o
	}
	f = y
	goto n
h:
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = 4684296941691994112
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	q = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9125(m, b+352, b+64, b+48, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn10015(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q != 9 {
		goto p
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn8799(m, b+2512, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
q:
	j = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(j+-1) {
		goto r
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+448))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
	goto h
j:
	if i == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	P = Fn10003(m, b+128)
	a = m.M
	if P == 0 {
		goto c
	}
	goto f
p:
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10157(m, b+2512, b+112, 46288, 2723280)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	goto q
r:
	if j == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	T = Fn10003(m, b+80)
	a = m.M
	if T != 0 {
		goto h
	}
	goto c
k:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto l
}
func Fn8608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, d, k, e, f, B, l, C, D, E, F, G, H int32
	var I, J, c, n, o, K, L, N, O, P, Q, R, S int32
	var g, T, U, p, V, W, X, q, r, Y, Z, aa, ab, ac, ad, ae int64
	var af, s, h, ag, t, ah, ai, i, aj, ak, al, j, am, an, ao, u int64
	var ap, aq, v, ar, as, w, x int64
	var at, au, av, aw, ax, ay, az, aA float64
	y = m.G0
	b = y - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	d = Fn10114(m, l1, 5)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	k = 2
	Fn9120(m, b+320, k)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = e + base.I32_trunc_sat_f64_u(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	if l != 0 {
		goto d
	}
	C = Fn10115(m, 453536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(C)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Fn9394(m, b+256, b+208, 2268240, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn9304(m, b+256, b+176, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	H = Fn10113(m, G+3444, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(H)
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I == F {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn9166(m, b+336, b+128, 453560, b+112, 4036560, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	c = e + d
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(n)
	o = e + n
	s = int64(*(*uint8)(unsafe.Add(a, uint32(o)+576)))
	au = *(*float64)(unsafe.Add(a, uint32(o)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = au
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn9881(m, b+288, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if t == 0 {
		goto c
	}
	if t != 7 {
		goto g
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto c
	}
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn10157(m, b+256, b+64, 216800, 4036632)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	aw = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aw
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	Fn10157(m, b+256, b+48, 216824, 4036704)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	ax = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ax
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn10157(m, b+256, b+32, 216768, 4036776)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+256))
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ay
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn10157(m, b+256, b+16, 103784, 4036848)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+256))
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = az
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn10157(m, b+256, b, 110024, 4036920)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+256))
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aA
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2400
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, I, b, h, i, e, J, K, L, p, N, O, P, Q, R, S int32
	var T, U, V, q, r, s, W, j, X, Y, k, Z, aa, ab, ac, ad int32
	var t, g, ae, l, af, ag, ah, ai, u, aj, ak, al, am, an, v, d int64
	var ao, c, w, x, ap, aq, ar, as, at, au, av, y, z, aw, ax, n int64
	var ay, az, A, B, C, D, aA, aB, aC, aD, aE int64
	var aF, aG, E, F, aH, f, aI, o, G, aJ float64
	H = 0
	t = 0
	I = m.G0
	b = I - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(aF)
	e = h + i
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J == H {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+L)))
	if uint64(g) < 18444492273895866368 {
		goto b
	}
	if g&4398046511104 == 0 {
		goto k
	}
	p = b + 368
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+368))
	l = ae
	E = aG
l:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	if base.I32_wrap_i64(l) != 38 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	N = Fn9956(m, b+240, b+224, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(N)
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn10112(m, i, 2, b+208)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	P = Fn9958(m, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(R)+148)) = P
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9957(m, l0, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = b + 384
	return
b:
	F = float64(0)
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(T) < 4 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(U) < 4 {
		goto h
	}
	v = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+V)+24))
	if d == v {
		c = v
		f = F
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	c = 1
	f = base.F64_reinterpret_i64(d)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	r = Fn10151(m, b+160, b+144)
	a = m.M
	if r != 2 {
		j = r
		goto i
	}
	if base.I32_wrap_i64(c) == 2 {
		goto d
	}
	if c&4294967167 != 67 {
		goto d
	}
	s = base.I32_trunc_sat_f64_u(f)
	if s != 0 {
		goto n
	}
	j = 1
i:
	if l3 != 0 {
		goto d
	}
	if j == 0 {
		goto d
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn9207(m, l0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
k:
	l = int64(uint64(g)>>43) & 255
	E = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
a:
	return
h:
	c = 0
	f = F
	goto c
m:
	if d&4398046511104 != 0 {
		q = b + 368
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
		aH = *(*float64)(unsafe.Add(a, uint32(b)+368))
		c = ao
		f = aH
		goto c
	}
	c = int64(uint64(d)>>43) & 255
	f = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
d:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn8911(m, b+320, b+128, b+112, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if k&-129 == 67 {
		goto f
	}
	if k < 6 {
		goto f
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aI) == 0) != 0 {
		goto f
	}
	y = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn9303(m, b+368, b+96, b+80, 931225541)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+368))
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = o
	if 1 < uint64(n+-1) {
		goto o
	}
	G = float64(0)
	if base.F64_gt(o, G)|base.F64_lt(o, G) == 1 {
		goto g
	}
j:
	ad = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(ad)+148)) = 1
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto e
n:
	W = *(*int32)(unsafe.Add(a, uint32(h+s)))
	j = base.B2i32(W == 0)
	goto i
f:
	Fn10017(m, 42, 55032)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn10112(m, i, 2, b+48)
	a = m.M
	C = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn9303(m, b+368, b+32, b+16, 344506837)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*float64)(unsafe.Add(a, uint32(l0))) = aJ
	goto e
o:
	if n == 0 {
		goto j
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aa = Fn10003(m, b+64)
	a = m.M
	if aa == 0 {
		goto j
	}
	goto g
	goto g
}
func Fn9172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, g, h, o, d, p, c, i, q, r, s, t, u int32
	var j, k, v, w, e, x, y, z, A, f, B, C, D, E, F, G int64
	var H, I, J int64
	var K, L, N, O float64
	l = m.G0
	b = l - 128
	m.G0 = b
	j = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn9303(m, b+112, b+64, b+48, -1793307432)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	g = base.I32_trunc_sat_f64_u(K)
	e = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	if e != 0 {
		goto c
	}
	if g != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680772182291251200
d:
	m.G0 = b + 128
	return
a:
	return
g:
	Fn10017(m, 42, 54608)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 54568)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = base.I32_wrap_i64(e)
	if h&-129 == 67 {
		goto b
	}
	if h < 6 {
		goto b
	}
	if base.B2i32(e == 7)&base.B2i32(g == 0) != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn9290(m, b+80, b+32, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	if f == 0 {
		goto h
	}
	if f != 7 {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto e
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680772182291251200
	goto d
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	d = b + 80
	p = m.G0
	c = p - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 6 {
		goto i
	}
	if i != 33 {
		goto j
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	Fn8721(m, c+32, c+16)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	Fn8779(m, d, c)
	a = m.M
f:
	m.G0 = c + 48
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(O, float64(0)) != 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(N))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(s)>>4) & 1)
	goto f
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto f
}
func Fn9210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, v, f, C, D, j, E, w, aa, ab, ac, F, k, ad, G int32
	var l, ae, af, ag, H, n, o, I, J, K, ah, ai, aj, L, ak, N int32
	var p, al, q, r, O, g, P, Q, h, x, am, y, z, an, R, A int32
	var ao, S, T, ap, aq int32
	var s, ar, as, at, au, av, aw, ax, ay, az, U, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, V int64
	var a3, c, W, a4, a5, a6, e, i, a7, a8, t, a9, u, d, X, B float64
	var Y float64
	Z = m.G0
	b = Z - 320
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 72 {
		goto p
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(a3)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	j = base.I32_trunc_sat_f64_s(c)
q:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	w = E + f
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aa) <= uint32(j) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(ab) <= uint32(j) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ar = *(*int64)(unsafe.Add(a, uint32(E+ac+j<<3)))
	if ar == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	k = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(k) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto i
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn10112(m, f, k, b+128)
	a = m.M
a:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 320
	return
e:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn9292(m, b+272, b+96, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
p:
	if 11 < uint32(v+-80) {
		goto e
	}
	if v != 81 {
		goto s
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 1 {
		goto t
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = a5
u:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(i, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto j
	}
	n = base.I32_trunc_sat_f64_u(i)
v:
	if base.F64_ne(i, base.F64_convert_i32_u(n)) != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = o + base.I32_trunc_sat_f64_u(a7)
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != -1 {
		A = J
		goto k
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = o + base.I32_trunc_sat_f64_u(a8)
	ah = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ah-ai+o)))
	if aj&2147483647 == 2147483646 {
		A = 0
		goto k
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	L = b + 192
	t = float64(0)
	ak = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(L)))
	p = N + base.I32_trunc_sat_f64_u(a9)
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = *(*int32)(unsafe.Add(a, uint32(N+(al-q)+-4)))
	if r < ak {
		d = t
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < O {
		z = O
		goto l
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	g = base.I32_wrap_i64(aQ)
	if 83 <= g {
		goto w
	}
	h = 1
f:
	x = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < x {
		goto x
	}
	if r < q {
		d = t
		goto c
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(r-q), base.F64_convert_i32_u(h)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto m
	}
	y = base.I32_trunc_sat_f64_s(u)
y:
	if y < 0 {
		d = t
		goto c
	}
	z = y
l:
	d = base.F64_convert_i32_u(z)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	R = base.I32_trunc_sat_f64_s(d)
z:
	A = R
k:
	if uint32(A) <= uint32(n) {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
B:
	*(*uint8)(unsafe.Add(a, uint32(o+ao+n)+4)) = uint8(T)
	goto a
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto C
	}
	C = 2147483647
D:
	if base.F64_ne(c, c) != 0 {
		goto E
	}
	D = C
F:
	j = D
	goto q
C:
	C = -2147483648
	goto D
E:
	D = 0
	goto F
d:
	W = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = W
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	Fn9319(m, b+272, b+112)
	a = m.M
	if base.F64_le(c, float64(2.147483646e+09)) == 0 {
		goto e
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(a4, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = W
	if base.F64_gt(c, float64(-1)) == 0 {
		goto G
	}
	l = base.I32_trunc_sat_f64_u(c)
H:
	if 2147483646 < uint32(l) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto o
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	Fn10112(m, f, l, b)
	a = m.M
	goto a
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto I
	}
	F = 0
J:
	k = F
	goto r
I:
	F = -1
	goto J
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn9292(m, b+288, b+176, b+160, b+144)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto a
	}
b:
	return
G:
	if base.F64_gt(c, float64(0)) != 0 {
		goto K
	}
	G = 0
L:
	l = G
	goto H
K:
	G = -1
	goto L
o:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	Fn9292(m, b+272, b+48, b+32, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
s:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	Fn9292(m, b+304, b+256, b+240, b+224)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
t:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 1 {
		goto M
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
N:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	e = a6
	goto u
M:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn9062(m, b+272, b+208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto N
j:
	if base.F64_gt(i, float64(0)) != 0 {
		goto O
	}
	H = 0
P:
	n = H
	goto v
O:
	H = -1
	goto P
w:
	if !(85 <= uint32(g)) {
		h = 2
		goto f
	}
	if !(87 <= uint32(g)) {
		h = 4
		goto f
	}
	if g == 90 {
		goto Q
	}
	P = 8
R:
	if g == 89 {
		goto S
	}
	Q = P
T:
	h = Q
	goto f
Q:
	P = 4
	goto R
S:
	Q = 2
	goto T
m:
	am = Fn10005(m, u)
	a = m.M
	y = am
	goto y
x:
	if x*h+q <= r {
		z = x
		goto l
	}
	d = t
	goto c
n:
	an = Fn10005(m, d)
	a = m.M
	R = an
	goto z
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		S = 0
		goto U
	}
	X = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), X)), e)
	if base.F64_lt(B, float64(0)) != 0 {
		goto V
	}
	Y = B
W:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
U:
	T = S
	goto B
V:
	Y = base.F64_add(B, X)
	goto W
}
func Fn9786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, d, e int32
	var f, g, O, P, Q, R, S, h, T, U, V, W, X, i, Y, Z int64
	var aa, ab, ac, j, ad, ae, af, ag, ah, k, ai, aj, ak, al, am, l int64
	var an, ao, ap, aq, ar, n, as, at, au, av, aw, o, ax, ay, az, aA int64
	var aB, p, q int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, r, c, s, t float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+256)) < 131073 {
		goto g
	}
	Fn8678(m, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4683462137488605184
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O != g {
		goto n
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aC, float64(126976)) != 0 {
		goto h
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4666573638885965824
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y != i {
		goto o
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aE, float64(9728)) != 0 {
		goto i
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4666151426420899840
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai != k {
		goto p
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aG, float64(8960)) != 0 {
		goto j
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4667277326327742464
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = n
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as != n {
		goto q
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aI, float64(11008)) != 0 {
		goto k
	}
f:
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if p != 1 {
		goto r
	}
	d = base.F64_eq(r, float64(169))
l:
	c = base.F64_convert_i32_u(d)
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	s = float64(0)
	if base.F64_gt(c, s)|base.F64_lt(c, s) != 0 {
		goto t
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q != 1 {
		goto u
	}
	e = base.F64_eq(t, float64(174))
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
t:
	m.G0 = b + 2320
	return
a:
	return
b:
	c = float64(1)
	goto s
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4683655582815617024
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T != h {
		goto v
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aD, float64(129791)) == 0 {
		goto c
	}
	goto b
n:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	x = Fn10149(m, b+240, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 1 < uint32(x) {
		goto c
	}
	goto h
v:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	z = Fn10149(m, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 1 {
		goto b
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4666819379734773760
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad != j {
		goto w
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aF, float64(10175)) != 0 {
		goto b
	}
	goto d
o:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	B = Fn10149(m, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 1 < uint32(B) {
		goto d
	}
	goto i
w:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	D = Fn10149(m, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		goto b
	}
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4666291614153441280
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an != l {
		goto x
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aH, float64(9215)) != 0 {
		goto b
	}
	goto e
p:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	F = Fn10149(m, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 1 < uint32(F) {
		goto e
	}
	goto j
x:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	H = Fn10149(m, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 1 {
		goto b
	}
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4667417514060283904
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = o
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax != o {
		goto y
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aJ, float64(11263)) != 0 {
		goto b
	}
	goto f
q:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	J = Fn10149(m, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 1 < uint32(J) {
		goto f
	}
	goto k
y:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	L = Fn10149(m, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 1 {
		goto b
	}
	goto f
r:
	if base.I32_wrap_i64(p) != 1 {
		d = 0
		goto l
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(r) == 169)
	goto l
u:
	if base.I32_wrap_i64(q) != 1 {
		e = 0
		goto m
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(t) == 174)
	goto m
}
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, d, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C int32
	var c, e, D, E, F, G, f, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, g, U, V, W, X, Y, Z, aa, ab, i, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, h, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az int64
	var aA, j, k float64
	l = m.G0
	b = l - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < d {
		goto f
	}
	if d == 67 {
		goto g
	}
	if d == 72 {
		goto h
	}
i:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn10157(m, b+512, b+48, 1236504, 6357920)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 2624
	return
a:
	return
j:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	Fn8778(m, b+432, b+400)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(i+-1) {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+432))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	Fn9627(m, b+528, b+304, b+288, b+272)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto b
h:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(aA))+12))
	if t == r {
		goto m
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn10157(m, b+544, b+208, 1236504, 6352592)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn9870(m, b+560, b+192, b+176, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn9230(m, l0, b+96, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	if d == 81 {
		goto j
	}
	if d != 195 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Fn9200(m, l0, b+256, b+240, b+224)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
m:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn9191(m, b+560, b+144, b+128, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto n
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	Fn10157(m, b+496, b+368, 1236504, 6357848)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	Fn9870(m, b+528, b+352, b+336, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
k:
	if i == 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	x = Fn10003(m, b+384)
	a = m.M
	if x == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn9889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, d, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C int32
	var c, e, D, E, F, G, f, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, g, U, V, W, X, Y, Z, aa, ab, i, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, h, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az int64
	var aA, j, k float64
	l = m.G0
	b = l - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < d {
		goto f
	}
	if d == 67 {
		goto g
	}
	if d == 72 {
		goto h
	}
i:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn10157(m, b+512, b+48, 1236520, 6358856)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 2624
	return
a:
	return
j:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	Fn8778(m, b+432, b+400)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(i+-1) {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+432))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	Fn9178(m, b+528, b+304, b+288, b+272)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto b
h:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(aA))+12))
	if t == r {
		goto m
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn10157(m, b+544, b+208, 1236520, 6352736)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn9870(m, b+560, b+192, b+176, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn9229(m, l0, b+96, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	if d == 81 {
		goto j
	}
	if d != 195 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Fn9198(m, l0, b+256, b+240, b+224)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
m:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn8730(m, b+560, b+144, b+128, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto n
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	Fn10157(m, b+496, b+368, 1236520, 6358784)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	Fn9870(m, b+528, b+352, b+336, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
k:
	if i == 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	x = Fn10003(m, b+384)
	a = m.M
	if x == 0 {
		goto e
	}
	goto c
	goto c
}
