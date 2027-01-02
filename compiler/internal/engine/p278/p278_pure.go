package p278

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p277"
	"unsafe"
)

func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, H, I, J, g, h, d, K, L, N, i, O, P int32
	var Q, j, R, S, T, U, k, V, W, X int32
	var c, l, Y, Z, n, o, aa, ab, ac, ad, p, ae, af, q, r, ag int64
	var ah, s, t, ai, aj, u, v, ak, al, w, x, y, am, an, z, A int64
	var ao, e, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var B, C, aD, aE, f, D, aF float64
	E = m.G0
	b = E - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	B = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto e
	}
h:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	Fn10157(m, b+496, b+304, 97528, 2635584)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if g|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+496))
	d = h + base.I32_trunc_sat_f64_u(aD)
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	switch K + -14 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto k
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2560
	return
c:
	return
e:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto l
	}
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
g:
	if l == 0 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	H = Fn10003(m, b+320)
	a = m.M
	if H != 0 {
		goto h
	}
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(z == 0) == 0 {
		goto m
	}
	f = float64(1)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = f
	D = float64(0)
	if base.F64_gt(f, D)|base.F64_lt(f, D) != 0 {
		goto o
	}
	k = h + l1
	aF = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aF
	A = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	Fn10157(m, b+464, b+160, 6328, 2635656)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
o:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto p
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
i:
	if g != 195 {
		goto q
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = P
r:
	if j != 69 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	s = 4681674881337655296
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	R = Fn10130(m, b+288, b+272)
	a = m.M
	if R != 0 {
		goto d
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	u = 4681676530605096960
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	S = Fn10130(m, b+256, b+240)
	a = m.M
	if S != 0 {
		goto d
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	w = 4681678179872538624
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	T = Fn10130(m, b+224, b+208)
	a = m.M
	if T != 0 {
		goto d
	}
	goto a
j:
	if g != 195 {
		goto s
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	i = L
t:
	if i != 69 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	q = 4681673232070213632
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	O = Fn10130(m, b+192, b+176)
	a = m.M
	if O == 0 {
		goto a
	}
	goto d
s:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = N
	goto t
q:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = Q
	goto r
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
m:
	aE = *(*float64)(unsafe.Add(a, uint32(l5)))
	f = base.F64_convert_i32_u(base.B2i32(z == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aE) == 0))
	goto n
p:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto b
}
func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, l, c, d, P, e, h, Q, n, o, p, R, S int32
	var T, U, V, q, f, W, g, i, X, r, s, t, Y, Z, u, aa int32
	var ab, ac, ad int32
	var v, ae, af, ag, ah, j, k, w, x, ai, aj, y, ak, al, z, A int64
	var am, an, B, ao, ap, aq, ar, as, at, C, D, au, av, E, aw, ax int64
	var ay, F, G, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, H, I, J, K, aN, aO, aP float64
	L = m.G0
	b = L - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto h
	}
	d = l
i:
	if d == 0 {
		e = l
		goto j
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = P
j:
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(h)>>16) != e {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + Q
	o = h & 65535
	p = o << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	aM = *(*float64)(unsafe.Add(a, uint32(n+p+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aM
k:
	j = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	w = 4688570056194392064
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn9870(m, b+400, b+288, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(y+-1) {
		goto l
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+400))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto c
	}
b:
	u = c + l1
	aP = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aP
	E = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn10157(m, b+448, b+128, 376, 3606720)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	Fn8763(m, b+336, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	G = 4688726461723443200
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn9218(m, b+432, b+96, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
m:
	m.G0 = b + 2528
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(aL)
	goto i
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	Fn9162(m, b+416, b+304, 245184, 3606576)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
c:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	A = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	Fn9906(m, b+368, b+224, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(B+-1) {
		goto n
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
o:
	q = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto p
	}
	f = q
q:
	if f == 0 {
		g = q
		goto r
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = W
r:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + X
	s = i & 65535
	t = s << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	aO = *(*float64)(unsafe.Add(a, uint32(r+t+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aO
g:
	C = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn9881(m, l0, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
l:
	if y == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	T = Fn10003(m, b+240)
	a = m.M
	if T != 0 {
		goto b
	}
	goto c
n:
	if B == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	V = Fn10003(m, b+192)
	a = m.M
	if V == 0 {
		goto b
	}
	goto o
p:
	f = base.I32_trunc_sat_f64_u(aN)
	goto q
f:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	Fn9162(m, b+416, b+176, 307688, 3606648)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, q, d, f, Q, g, n, R, r, s, t, S, T int32
	var u, v, o, h, U, V, W, X, e, w, Y, i, x, y, j, Z int32
	var z, aa, ab, ac, ad, ae, af, A, k, ag, l, p, ah, B, C, D int32
	var ai, E, aj, ak int32
	var c, al, am, an, ao, ap, aq, F, ar, as, at, au, av, G, aw, ax int64
	var ay, az, aA, H, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var I, aN, aO, aP, aQ, aR, aS, aT, aU, aV, J int64
	var aW, aX, aY, K, L, aZ, a0, a1 float64
	N = m.G0
	b = N - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto h
	}
	f = q
i:
	if f == 0 {
		g = q
		goto j
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = Q
j:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[10])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	r = d + R
	s = n & 65535
	t = s << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	aX = *(*float64)(unsafe.Add(a, uint32(r+t+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aX
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	T = 2
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	o = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(U) <= uint32(h) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = h + v
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(h)>>4)))) = uint8(W)
	e = h
m:
	w = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Y + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	x = d + e
	y = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = -536561674111000
	Fn9120(m, b+384, 2)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = d + base.I32_trunc_sat_f64_u(aY)
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4686830216482390016
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if z != 0 {
		goto n
	}
	aa = Fn10115(m, 292440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(aa)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	Fn9394(m, b+288, b+224, 2220144, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
o:
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	Fn10112(m, e, 1, b+192)
	a = m.M
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(e)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn9870(m, b+256, b+176, b+160, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(H+-1) {
		goto p
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+256))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto e
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2464
	return
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(aW)
	goto i
d:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn9162(m, b+288, b+240, 245184, 3366456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
l:
	X = Fn10019(m, v, 72)
	a = m.M
	e = X
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(z)
	goto o
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	Fn10157(m, b+352, b+112, 97528, 3366528)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	af = Fn10129(m, b+96, 102160, 18)
	a = m.M
	if af == 0 {
		goto b
	}
	A = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto q
	}
	k = A
r:
	if k == 0 {
		l = A
		goto s
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = ag
s:
	if l == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(p)>>16) != l {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	B = d + ah
	C = p & 65535
	D = C << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	a0 = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a0
g:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	E = d + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(E)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(E)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn10157(m, b+304, b+64, 242272, 3366672)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn9876(m, b+288, b+48, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	if H == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	ad = Fn10003(m, b+128)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto e
q:
	k = base.I32_trunc_sat_f64_u(aZ)
	goto r
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	Fn9162(m, b+288, b+80, 245448, 3366600)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, f, d, w, x, y, z, A, g, B, C, D, E int32
	var F, G, H, I, J, K, L, N int32
	var c, h, i, j, O, P, k, l, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, n, am int64
	var an, o, ao, ap, aq, ar, as, at, p, q, au, av, r, s, aw, ax int64
	var e, ay float64
	_, _ = w, x
	t = m.G0
	b = t - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+480)) < 131073 {
		goto e
	}
	Fn8678(m, b+480)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if h != 1 {
		goto f
	}
	if base.F64_eq(e, float64(181)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(211)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(155)) != 0 {
		goto a
	}
	if base.F64_ne(e, float64(195)) != 0 {
		goto d
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto g
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2528
	return
c:
	return
d:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	j = 4640361281679785984
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	y = Fn10154(m, b+320, b+304)
	a = m.M
	if y != 0 {
		goto h
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	l = 4641909394051694592
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	z = Fn10154(m, b+208, b+192)
	a = m.M
	if z == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn10157(m, b+464, b+176, 97528, 3793416)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	g = Fn10129(m, b+160, 110152, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(g)
	if g == 0 {
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn10157(m, b+432, b+144, 128816, 3793488)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if C != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+432))
	E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(ay))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(E)
l:
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	o = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	J = Fn10154(m, b+112, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(J)
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
f:
	f = base.I32_trunc_sat_f64_u(e)
	d = base.I32_wrap_i64(h)
	w = base.B2i32(d != 1)
	if d != 1 {
		goto n
	}
	if f == 181 {
		goto a
	}
n:
	if d != 1 {
		goto o
	}
	if f == 211 {
		goto a
	}
o:
	x = base.B2i32(d != 1)
	if d != 1 {
		goto p
	}
	if f == 155 {
		goto a
	}
p:
	if d != 1 {
		goto d
	}
	if f == 195 {
		goto a
	}
	goto d
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto q
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
k:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn9872(m, b+416, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	goto l
h:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	Fn10157(m, b+464, b+288, 163968, 3793344)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	G = Fn10154(m, b+272, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 0 {
		ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
		Fn10004(m, l0, b+240, b+224)
		a = m.M
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto b
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, k, e, n, f, E, o, F, G, H, I, J, g int32
	var i, K, d, p, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, q, Y, Z, aa, r, ab, ac, ad, ae, af, ag, ah int64
	var j, ai, aj, ak, al, am, an, ao, ap, s, aq, ar, as, at, t, au int64
	var av, aw, ax, ay, az, aA, aB, u, v, w, aC, l, x, y, aD, aE int64
	var aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, h, aQ, z, A float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + l1
	aL = *(*float64)(unsafe.Add(a, uint32(e)+2888))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2896)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aL
	aM = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = 2
	Fn9120(m, b+496, n)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = k + base.I32_trunc_sat_f64_u(aO)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693946599334739968
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	if o != 0 {
		goto h
	}
	F = Fn10115(m, 724200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn9394(m, b+368, b+312, 2479704, b+296)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aP = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aP
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn10157(m, b+464, b+280, 721384, 5491392)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 336
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	Fn8721(m, d+32, d+16)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aQ))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn10157(m, b+416, b+120, 376, 5491464)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2592
	return
l:
	if t == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aC = Fn9997(m, h)
	a = m.M
	l = aC
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto q
}
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, S, T, U, s, c, f, V, g, n, W, t, u, v, X int32
	var Y, w, h, Z, i, o, aa, x, y, z, ab, ac, A, d, ad, j int32
	var p, ae, B, C, D, af, ag, ah, ai, k, q, aj, E, F, G, H int32
	var ak, al, am int32
	var I, J, an, ao, l, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, K, L, e, N, O, aF, aG, aH, aI, aJ, aK int64
	var P, Q, aL, aM, r, aN float64
	R = m.G0
	b = R - 2352
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(J+-1) {
		goto j
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 262368)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(l) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ap == 7 {
		goto l
	}
	f = s
m:
	if f == 0 {
		g = s
		goto n
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = V
n:
	if g == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[16])))
	if int32(uint32(n)>>16) != g {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	t = c + W
	u = n & 65535
	v = u << 3
	*(*int64)(unsafe.Add(a, uint32(t+v+n&65528)+8)) = 0
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))) = uint8(X)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	w = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto p
	}
	h = w
q:
	if h == 0 {
		i = w
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Z
r:
	if i == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(o)>>16) != i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + aa
	y = o & 65535
	z = y << 3
	*(*int64)(unsafe.Add(a, uint32(x+z+o&65528)+8)) = 0
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))) = uint8(ab)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = -4616189618054758400
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = l
	A = 0
	if l == 7 {
		goto t
	}
	d = A
u:
	if d == 0 {
		j = A
		goto v
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = ad
v:
	if j == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(p)>>16) != j {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	B = c + ae
	C = p & 65535
	D = C << 3
	*(*int64)(unsafe.Add(a, uint32(B+D+p&65528)+8)) = -4616189618054758400
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))) = uint8(af)
w:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	K = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn8869(m, b+240, b+64, b+48, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = r
	if d != 0 {
		goto x
	}
	k = 0
y:
	if k == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(q)>>16) != k {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aj = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	E = c + aj
	F = q & 65535
	G = 3
	H = F << (uint(G) % 32)
	aN = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(E+H+q&65528)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(E+F+H&524224))) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < uint32(G) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 2352
	return
j:
	if J == 0 {
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	U = Fn10003(m, b+176)
	a = m.M
	if U == 0 {
		goto e
	}
	goto d
k:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = base.I32_trunc_sat_f64_u(aL)
	goto m
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	Fn9166(m, b+2336, b+160, 262192, b+144, 2988600, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(aM)
	goto q
g:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn9166(m, b+2336, b+128, 262216, b+112, 2988672, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto s
t:
	d = base.I32_trunc_sat_f64_u(r)
	goto u
h:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn9166(m, b+2336, b+96, 262248, b+80, 2988744, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto w
x:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = ai
	goto y
i:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9166(m, b+2336, b+16, 262272, b, 2988816, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, r, S, T, s, U, c, t, f, V, g, l int32
	var W, u, v, w, X, Y, x, h, Z, i, n, aa, y, z, A, ab int32
	var ac, d, B, j, ad, k, o, ae, C, D, E, af, ag, ah, ai int32
	var e, aj, ak, F, al, am, an, ao, ap, aq, ar, as, p, q, G, H int64
	var at, au, av, aw, ax, ay, I, J, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, K int64
	var L, N, aT, aU, aV, aW, aX, aY float64
	O = m.G0
	b = O - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn10157(m, b+304, b+208, 124360, 3942240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(F+-1) {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+304))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		c = r
		goto d
	}
	d = r
b:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	B = 0
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto i
	}
	j = B
j:
	if j == 0 {
		k = B
		goto k
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ad
k:
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[20])))
	if int32(uint32(o)>>16) != k {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	C = d + ae
	D = o & 65535
	E = D << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aY = *(*float64)(unsafe.Add(a, uint32(C+E+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aY
l:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Fn10157(m, b+256, b+48, 3152, 3942528)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai == 0 {
		goto m
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
n:
	m.G0 = b + 2368
	return
a:
	return
d:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	t = 0
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ap == 7 {
		goto o
	}
	f = t
p:
	if f == 0 {
		g = t
		goto q
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = V
q:
	if g == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(l)>>16) != g {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + W
	v = l & 65535
	w = v << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	aU = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aU
r:
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	G = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9870(m, b+240, b+160, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto s
	}
	h = x
t:
	if h == 0 {
		i = x
		goto u
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Z
u:
	if i == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[22])))
	if int32(uint32(n)>>16) != i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	y = c + aa
	z = n & 65535
	A = z << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	aW = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aW
v:
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn9881(m, b+240, b+96, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = c
	goto b
h:
	if F == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[1]))
		d = S
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	T = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	U = Fn10003(m, b+192)
	a = m.M
	if U == T {
		d = s
		goto b
	}
	c = s
	goto d
o:
	f = base.I32_trunc_sat_f64_u(aT)
	goto p
f:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	Fn9162(m, b+240, b+176, 444072, 3942312)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto r
s:
	h = base.I32_trunc_sat_f64_u(aV)
	goto t
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	Fn9162(m, b+240, b+112, 444040, 3942384)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto v
i:
	j = base.I32_trunc_sat_f64_u(aX)
	goto j
e:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn9162(m, b+240, b+64, 443768, 3942456)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
m:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto n
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, e, f, I, c, j, J, K, L, N, O int32
	var g, k, l, h, P, Q, R, n, S, o, i, T, U, V, W, X int32
	var Y, Z, aa int32
	var d, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, q, al, am, an int64
	var ao, ap, aq, ar, as, at, au, r, s, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, t, u, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU int64
	var v, w, aV, x, y, aW, z, A, B, C float64
	D = m.G0
	b = D - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+448)) < 131073 {
		goto e
	}
	Fn8678(m, b+448)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(p+-1) {
		goto k
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 739600)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn8752(m, b+432, b+296)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	e = b + 384
	f = b + 280
	I = m.G0
	c = I - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 6 {
		goto l
	}
	if j != 33 {
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	Fn8721(m, c+32, c+16)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	Fn8779(m, e, c)
	a = m.M
h:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(q+-1) {
		goto n
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+384))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243880)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if p == 0 {
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	G = Fn10003(m, b+312)
	a = m.M
	if G == 0 {
		goto g
	}
	goto f
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*float64)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aV))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto h
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto h
i:
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = -536561673615168
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	Fn9895(m, b+416, b+248, b+232, b+216, 1, b+376)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	g = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if g < 6 {
		goto a
	}
	if g&2147483519 == 67 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aW) != k) == k {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = *(*float64)(unsafe.Add(a, uint32(b)+416))
	s = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if s != 1 {
		goto o
	}
	if r != 1 {
		goto c
	}
	if base.F64_ne(A, z) != 0 {
		goto c
	}
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == 0 {
		goto p
	}
	m.G0 = b + 2496
	return
n:
	if q == 0 {
		goto j
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	N = Fn10003(m, b+264)
	a = m.M
	if N == 0 {
		goto j
	}
	goto i
c:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn10157(m, b+400, b+136, 376, 5509104)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	n = g + -6
	if 27 < uint32(n) {
		goto d
	}
	if int32(1)<<(uint(n)%32)&134217731 == 0 {
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	Fn8763(m, b+360, b+120)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+360))
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	C = *(*float64)(unsafe.Add(a, uint32(b)+400))
	u = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if u != 1 {
		goto q
	}
	if t != 1 {
		goto a
	}
	if base.F64_eq(B, C) != 0 {
		goto d
	}
	goto a
o:
	l = base.I32_wrap_i64(r)
	h = base.I32_wrap_i64(s)
	if h&-129 != 67 {
		goto r
	}
	if l&-129 == 67 {
		goto s
	}
r:
	if h != l {
		goto c
	}
	if h != 4 {
		goto t
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	P = Fn10146(m, b+200, b+184)
	a = m.M
	if P != 0 {
		goto c
	}
	goto a
s:
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	Q = Fn10130(m, b+168, b+152)
	a = m.M
	if Q != 0 {
		goto a
	}
	goto c
t:
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(z) {
		goto c
	}
	goto a
d:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn8763(m, b+344, b+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	Fn9299(m, b+328, b+24, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
q:
	o = base.I32_wrap_i64(t)
	i = base.I32_wrap_i64(u)
	if i&-129 != 67 {
		goto u
	}
	if o&-129 == 67 {
		goto v
	}
u:
	if i != o {
		goto a
	}
	if i != 4 {
		goto w
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	T = Fn10146(m, b+104, b+88)
	a = m.M
	if T == 0 {
		goto d
	}
	goto a
v:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	U = Fn10130(m, b+72, b+56)
	a = m.M
	if U == 0 {
		goto a
	}
	goto d
w:
	if base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(C) {
		goto d
	}
	goto a
p:
	Fn10017(m, 43, 262008)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, k, e, n, f, E, o, F, G, H, I, J, g int32
	var i, K, d, p, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, q, Y, Z, aa, r, ab, ac, ad, ae, af, ag, ah int64
	var j, ai, aj, ak, al, am, an, ao, ap, s, aq, ar, as, at, t, au int64
	var av, aw, ax, ay, az, aA, aB, u, v, w, aC, l, x, y, aD, aE int64
	var aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, h, aQ, z, A float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + l1
	aL = *(*float64)(unsafe.Add(a, uint32(e)+2472))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2480)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aL
	aM = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = 2
	Fn9120(m, b+496, n)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = k + base.I32_trunc_sat_f64_u(aO)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694478831682060288
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if o != 0 {
		goto h
	}
	F = Fn10115(m, 725472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn9394(m, b+368, b+312, 2482008, b+296)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aP = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aP
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn10157(m, b+464, b+280, 721384, 5493768)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 336
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	Fn8721(m, d+32, d+16)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aQ))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn10157(m, b+416, b+120, 376, 5493840)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2592
	return
l:
	if t == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aC = Fn9997(m, h)
	a = m.M
	l = aC
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto q
}
func Fn1594(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var F, a, G, H, d, c, I, J, K, L, e, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var f, ad float64
	var g, ae, h, i, af, ag, ah, ai, j, k, l, aj, ak, al, n, o int64
	var p, am, an, ao, q, r, s, ap, aq, ar, t, u, v, as, at, au int64
	var w, x, y, av, aw, ax, z, A, B, ay, az, aA, C, D, E, aB int64
	var aC, aD, aE int64
	F = m.G0
	a = F - 2736
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(G-(a+688)) < 131073 {
		goto b
	}
	Fn8678(m, a+688)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[24]))
	c = Fn10114(m, l1, 1)
	b = m.M
	I = Fn10113(m, d+7966, c)
	b = m.M
	f = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g
	ae = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ae
	Fn10157(m, a+656, a+384, 376, 6045504)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(b, _consts[1]))
	e = c + L
	N = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(N)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, c)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = h
	af = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ai
	Fn9136(m, a+624, a+368, a+352, a+336, K)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn10113(m, d+7967, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(P)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j
	k = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = l
	aj = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = al
	Fn9430(m, a+624, a+320, a+304, a+288)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn10113(m, d+7968, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(R)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = n
	o = 4686542969069633536
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	am = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ao
	Fn9430(m, a+624, a+272, a+256, a+240)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn10113(m, d+7969, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(T)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = q
	r = 4688830915328081920
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = s
	ap = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ar
	Fn9430(m, a+624, a+224, a+208, a+192)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn10113(m, d+7970, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(V)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = t
	u = 4695866140478406656
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	as = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = au
	Fn9430(m, a+624, a+176, a+160, a+144)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn10113(m, d+7971, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(X)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = w
	x = 4683573188163010560
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	av = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ax
	Fn9430(m, a+624, a+128, a+112, a+96)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn10113(m, d+7972, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(Z)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	A = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	ay = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aA
	Fn9216(m, a+624, a+80, a+64, a+48)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn10113(m, d+7973, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = base.F64_convert_i32_u(ab)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = C
	D = 4691367488653361152
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	aB = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a))) = aD
	Fn9430(m, a+624, a+32, a+16, a)
	b = m.M
	ac = m.ExcPending
	if ac == 0 {
		aE = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aE
		ad = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = ad
		m.G0 = a + 2736
		return
	}
a:
	return
}
func Fn1851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, d, j, J, K, n, e, p, L, N, O, P, o int32
	var f, q, Q, R, r, g, s, S, T int32
	var c, t, U, k, u, h, v, w, V, W, X, x, Y, Z, aa, y int64
	var ab, ac, l, z, i, A, B, ad, ae, af, C, ag, ah, ai, aj, D int64
	var ak, al, am int64
	var an, ao, E, ap, aq, F, ar float64
	G = m.G0
	b = G - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	j = d + l1
	an = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = an
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	U = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	Fn10157(m, b+544, b+272, 129072, 2711256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	u = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	v = 4682310948814323712
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	w = 4682000336779476992
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	Fn9933(m, b+528, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+528))
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	n = 2
	Fn9120(m, b+528, n)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+528))
	e = d + base.I32_trunc_sat_f64_u(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ao
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if p != 0 {
		goto c
	}
	L = Fn10115(m, 135264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(L)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn9394(m, b+384, b+176, 2110776, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	ap = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ap
	y = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+536))
	Fn10157(m, b+496, b+144, 129072, 2711328)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	z = 4681831561744613376
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	A = 4682324692709670912
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	B = 4682000336779476992
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn9933(m, b+384, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+384))
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = d + base.I32_trunc_sat_f64_u(F)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aq
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if q != 0 {
		goto e
	}
	Q = Fn10115(m, 135296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(Q)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn9394(m, b+384, b+48, 2110848, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	r = 2
	Fn9120(m, l0, r)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = d + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = F
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = E
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if s != 0 {
		goto g
	}
	S = Fn10115(m, 135328)
	a = m.M
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(S)
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9394(m, b+384, b+16, 2110920, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	m.G0 = b + 2624
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto h
}
func Fn1947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, r, c, f, X, g, l, Y, s, t, u, Z int32
	var aa, ab, v, h, ac, i, n, ad, w, x, y, ae, af, ag, ah, z int32
	var j, ai, k, o, aj, A, B, C, ak, al int32
	var d, am, an, ao, ap, D, E, F, aq, ar, as, at, au, av, G, H int64
	var I, aw, ax, J, ay, az, aA, aB, aC, aD, K, L, N, aE, aF, aG int64
	var aH, aI, p, O, P, aJ, aK, q, Q, R, S, e, aL, aM float64
	T = m.G0
	b = T - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
k:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto l
	}
	f = r
m:
	if f == 0 {
		g = r
		goto n
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = X
n:
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(l)>>16) != g {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Y
	t = l & 65535
	u = t << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	aI = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aI
o:
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn10157(m, b+240, b+144, 292424, 3383808)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(F+-1) {
		goto p
	}
	p = float64(0)
	O = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_gt(O, p)|base.F64_lt(O, p) == 1 {
		goto f
	}
	e = p
b:
	z = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto q
	}
	j = z
r:
	if j == 0 {
		k = z
		goto s
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ai
s:
	if k == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[29])))
	if int32(uint32(o)>>16) != k {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	A = c + aj
	B = o & 65535
	C = B << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aM = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aM
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(aH)
	goto m
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn9162(m, b+192, b+160, 149184, 3383736)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
f:
	v = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto t
	}
	h = v
u:
	if h == 0 {
		i = v
		goto v
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ac
v:
	if i == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[30])))
	if int32(uint32(n)>>16) != i {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + ad
	x = n & 65535
	y = x << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	aK = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aK
w:
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn10157(m, b+208, b+96, 124552, 3383952)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(I+-1) {
		goto x
	}
	q = float64(0)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(Q, q)|base.F64_lt(Q, q) == 1 {
		e = q
		goto b
	}
j:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(J+-1) {
		goto y
	}
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto c
	}
z:
	e = float64(12)
	goto b
p:
	P = float64(0)
	if F == 0 {
		e = P
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	ab = Fn10003(m, b+128)
	a = m.M
	if ab == 0 {
		e = P
		goto b
	}
	goto f
t:
	h = base.I32_trunc_sat_f64_u(aJ)
	goto u
i:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn9162(m, b+192, b+112, 245536, 3383880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
x:
	if I == 0 {
		goto j
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ag = Fn10003(m, b+80)
	a = m.M
	if ag == 0 {
		goto j
	}
	e = float64(0)
	goto b
c:
	e = float64(4)
	goto b
y:
	if J == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	ah = Fn10003(m, b+64)
	a = m.M
	if ah != 0 {
		goto z
	}
	goto c
q:
	j = base.I32_trunc_sat_f64_u(aL)
	goto r
g:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Fn9162(m, b+192, b+48, 279584, 3384024)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, k, l, P, Q, R, n, o, S, T, p, f, g, d, q int32
	var U, V, r, W, s, X, t, u, v, Y, w, Z, aa, ab, ac, ad int32
	var ae, af, ag, x, y, ah, h, ai, aj, ak, al, am, an, ao, z, A int32
	var i, B, C, ap, j, aq int32
	var c, e, D, ar, as, at, au, E, F, G, av, aw, ax, ay, az, aA int64
	var H, I, J, K, aB, aC, aD, aE, aF, aG, aH, aI, aJ, L, N, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY float64
	_, _, _, _, _ = R, T, U, aa, ac
	O = m.G0
	b = O - 2560
	m.G0 = b
	k = -1
	l = 0
i:
	if k == 1 {
		v = l
		goto b
	}
	if 33030144 <= uint32(b+496) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	R = 0
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	if n < S {
		s = o
		goto d
	}
	T = 0
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	if p <= f {
		q = f
		goto j
	}
	g = f
k:
	if g != 0 {
		goto l
	}
	d = 8
m:
	if d < p {
		g = d
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	q = d
j:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[33]))
	r = Fn8674(m, V, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[33])) = r
	if r != 0 {
		goto n
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto o
e:
	goto p
a:
	ao = int32(m.ExcTag)
	aU = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ao == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
b:
	if v != 0 {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Y + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	aV = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	Fn9870(m, l0, b+40, b+24, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ab + -1
	m.G0 = b + 2560
	return
d:
	X = *(*int32)(unsafe.Add(a, _consts[33]))
	t = X + s*164 + -164
	u = b + 268
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto b
n:
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	s = W
	goto d
l:
	d = g << 1
	goto m
t:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ad + -1
	au = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
	E = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	if base.I32_wrap_i64(E) != 0 {
		goto u
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
u:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = 4681406600500477952
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	av = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	Fn8916(m, b+480, b+248, b+232, 1970251400, 3669648)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ag + l1
	aW = *(*float64)(unsafe.Add(a, uint32(x)+24))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aW
	if y&127 != 67 {
		goto v
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
w:
	H = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4696017460766179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 0
	Fn10143(m, b+432, 3, b+320)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+488))
	h = base.I32_wrap_i64(K)
	if h == 58 {
		goto f
	}
	if h == 195 {
		goto f
	}
	if h != 67 {
		goto x
	}
f:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn9281(m, b+416, b+200, b+184)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if ak != 58 {
		goto y
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4681406600500477952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn9241(m, b+304, b+104, b+88, 1970251400, b+72, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
z:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	Fn10015(m, b+56)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
v:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	Fn9072(m, b+368, b+216)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto w
x:
	if K != 1 {
		goto A
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aF == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
		aX = *(*float64)(unsafe.Add(a, uint32(b)+480))
		aY = *(*float64)(unsafe.Add(a, uint32(b)+432))
		*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(aX, aY)
		goto g
	}
A:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn9558(m, b+416, b+168, b+152)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
y:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn9166(m, b+272, b+136, 97064, b+120, 3669720, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
q:
	z = int32(aU)
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	B = b + 268
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if C == 0 {
		goto h
	}
	if B == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap == B {
		goto B
	}
	j = 0
C:
	if j != 0 {
		goto D
	}
	Fn66(m, i, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	k = j
	l = A
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	j = C
	goto C
}
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, j, d, L, e, c, k, N, l, f, O, n int32
	var P, Q, R, S, T, U, V, W, o, p, X, q, r, Y, s, t int32
	var Z, aa int32
	var u, ab, ac, v, ad, ae, af, w, x, ag, ah, ai, aj, ak, al, am int64
	var an, y, ao, ap, aq, ar, as, z, at, au, av, A, g, aw, B, C int64
	var h, ax, D, E, i, ay, F, G int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH float64
	_ = K
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	K = 0
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	d = Fn10114(m, l1, 5)
	a = m.M
	L = Fn10113(m, j+4296, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	k = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(L)
	Fn10056(m, d)
	a = m.M
	N = Fn10113(m, j+4298, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(N)
	Fn10056(m, d)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	l = 2
	Fn9120(m, b+384, l)
	a = m.M
	az = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = e + base.I32_trunc_sat_f64_u(az)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(O)
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if n != 0 {
		goto c
	}
	P = Fn10115(m, 501320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(P)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn9394(m, b+336, b+256, 2304600, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn9304(m, b+336, b+224, b+208, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn10113(m, j+4299, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(S)
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T == 0 {
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9166(m, b+400, b+176, 6328, b+160, 4375392, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	aA = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aA
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn9166(m, b+336, b+144, 501528, b+128, 4375464, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	aB = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aB
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn9166(m, b+336, b+112, 501544, b+96, 4375536, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(o)
	p = e + o
	A = int64(*(*uint8)(unsafe.Add(a, uint32(p)+2928)))
	aC = *(*float64)(unsafe.Add(a, uint32(p)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn9881(m, b+336, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+336))
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aD
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(q)
	r = e + q
	C = int64(*(*uint8)(unsafe.Add(a, uint32(r)+3136)))
	aE = *(*float64)(unsafe.Add(a, uint32(r)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	Fn9881(m, b+336, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aF
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(s)
	t = e + s
	E = int64(*(*uint8)(unsafe.Add(a, uint32(t)+3168)))
	aG = *(*float64)(unsafe.Add(a, uint32(t)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	Fn9881(m, b+336, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+336))
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aH
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2464
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(n)
	goto d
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
}
func Fn2277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, O, e, P, i, Q, j, l, R, p, q, r, S int32
	var s, T, f, k, U, c, t, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af int32
	var d, ag, ah, ai, aj, u, v, w, ak, al, am, an, ao, ap, aq, x int64
	var ar, as, at, au, av, aw, ax, ay, y, z, A, B, az, n, C, D int64
	var E, F, aA, o, G, H, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO int64
	var aP, aQ, aR, aS, I, J, g, h float64
	K = m.G0
	b = K - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+384)) < 131073 {
		goto d
	}
	Fn8678(m, b+384)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if P != 0 {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l3)))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ag == 7 {
		goto l
	}
	i = 0
m:
	if i == 0 {
		j = O
		goto n
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+i)+6)))
	j = Q
n:
	if j == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+j<<2&28)+uint32(_consts[37])))
	if int32(uint32(l)>>16) != j {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+i)+12))
	p = e + R
	q = l & 65535
	r = q << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	aQ = *(*float64)(unsafe.Add(a, uint32(p+r+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aQ
o:
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l4))) = v
k:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	s = e + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(s)+432)))
	aR = *(*float64)(unsafe.Add(a, uint32(s)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	Fn10157(m, b+320, b+208, 6328, 4081056)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	f = b + 272
	k = b + 192
	U = m.G0
	c = U - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto p
	}
	if t != 33 {
		goto q
	}
	an = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	Fn8721(m, c+32, c+16)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	Fn8779(m, f, c)
	a = m.M
f:
	m.G0 = c + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(x+-1) {
		goto r
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+272))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	i = base.I32_trunc_sat_f64_u(aP)
	goto m
e:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn9162(m, b+336, b+224, 268120, 4080984)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(aS))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(X)>>4) & 1)
	goto f
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+304, 4)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+288, b+160, 376, 4081128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn9306(m, b+256, b+144, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto t
	}
	B = A
u:
	n = B
i:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto c
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	E = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(E) {
		goto w
	}
	F = E
x:
	o = F
j:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn9895(m, b+352, b+112, b+96, b+80, 2, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn10157(m, b+368, b+64, 455464, 4081200)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn9881(m, b+336, b+48, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto y
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn10004(m, l0, b+16, b)
	a = m.M
z:
	m.G0 = b + 2432
	return
r:
	if x == 0 {
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	Y = Fn10003(m, b+176)
	a = m.M
	if Y == 0 {
		goto h
	}
	goto g
b:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
s:
	if base.F64_ge(g, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
A:
	az = Fn9997(m, g)
	a = m.M
	n = az
	goto i
t:
	B = 9221120237041090560
	goto u
c:
	o = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
v:
	if base.F64_ge(h, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	aA = Fn9997(m, h)
	a = m.M
	o = aA
	goto j
w:
	F = 9221120237041090560
	goto x
y:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto z
}
func Fn2720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, P, n, Q, o, i, R, S, j, T, U, V, k int32
	var W, X, Y, e, Z, p int32
	var c, q, r, aa, s, ab, ac, ad, ae, af, ag, ah, ai, t, u, aj int64
	var ak, al, am, v, w, an, ao, ap, f, x, aq, ar, y, z, as, at int64
	var au, av, A, B, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, C int64
	var g, h, D int64
	var aH, E, F, aI, aJ, G, H, I, aK, J, l, d, K float64
	L = m.G0
	b = L - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+448)) < 131073 {
		goto g
	}
	Fn8678(m, b+448)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	n = P + l1
	aH = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aH
	q = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn10157(m, b+400, b+272, 513128, 4401528)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+408))
	F = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if r != 1 {
		goto j
	}
	if s != 1 {
		goto b
	}
	if base.F64_eq(E, F) != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if j < 6 {
		goto d
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aI) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	u = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9293(m, b+384, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
k:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	w = 4692560871086358528
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9233(m, b+432, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = aJ
	g = ap
l:
	if g&-129 != 67 {
		K = l
		D = g
		goto m
	}
	d = l
	h = g
e:
	e = -32
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if Z != base.I32_trunc_sat_f64_u(d) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = 0
o:
	p = e + 4
	if p != 0 {
		e = p
		goto n
	}
	K = d
	D = h
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2496
	return
a:
	return
c:
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4692560183891591168
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(x+-1) {
		goto p
	}
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto h
	}
	d = float64(513192)
	h = f
	goto e
j:
	o = base.I32_wrap_i64(s)
	i = base.I32_wrap_i64(r)
	if i&-129 != 67 {
		goto q
	}
	if o&-129 == 67 {
		goto r
	}
q:
	if i != o {
		goto b
	}
	if i != 4 {
		goto s
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	R = Fn10146(m, b+256, b+240)
	a = m.M
	if R == 0 {
		goto c
	}
	goto b
s:
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(F) {
		goto c
	}
	goto b
r:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	S = Fn10130(m, b+224, b+208)
	a = m.M
	if S == 0 {
		goto b
	}
	goto c
d:
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	goto k
h:
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if k < 6 {
		goto f
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0) != 0 {
		goto f
	}
	if k|128 == 195 {
		goto f
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	Fn9293(m, b+384, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
t:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	B = 4692560596208451584
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	Fn9233(m, b+368, b+144, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if ay&4294967167 != 67 {
		goto u
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn10122(m, b+320, b+80, b+64)
	a = m.M
i:
	J = *(*float64)(unsafe.Add(a, uint32(b)+320))
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = J
	l = J
	g = C
	goto l
p:
	I = float64(513192)
	if x == 0 {
		d = I
		h = f
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	V = Fn10003(m, b+192)
	a = m.M
	if V == 0 {
		d = I
		h = f
		goto e
	}
	goto h
f:
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	goto t
u:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn9559(m, b+320, b+112, b+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn2721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, g, f, j, k, E, F, G, l, c, H, n, I int32
	var J, K, L, N, O, P, Q int32
	var d, o, R, S, T, p, U, V, W, q, X, Y, Z, aa, ab, r int64
	var ac, ad, ae, h, af, ag, ah, ai, aj, ak, s, al, am, an, ao, ap int64
	var t, aq, u, e, v, w, ar, as, i, x, y, at, au, av, aw int64
	var ax, z, A, ay, az, aA, aB, aC float64
	B = m.G0
	b = B - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	f = g + l1
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	k = g + j
	ax = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ax
	o = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	Fn9878(m, b+576, b+304, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(p+-1) {
		goto f
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+576))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto c
	}
d:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al&4294967167 != 67 {
		goto g
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
e:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4692602377650307072
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	aC = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4682408805349195776
	Fn10143(m, b+560, 3, b+400)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	w = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn9118(m, b+496, b+112, b+96, b+80, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	x = 4683347238523502592
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	y = 4692603064845074432
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn9183(m, b+464, b+48, b+32, b+16, -1468418294)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10015(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	ay = *(*float64)(unsafe.Add(a, uint32(f)+8))
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = 3
	Fn9120(m, b+528, l)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(b)+528))
	c = g + base.I32_trunc_sat_f64_u(aA)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(W)
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4692461227845091328
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = az
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	if n != 0 {
		goto h
	}
	I = Fn10115(m, 515608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(I)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	X = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9394(m, b+464, b+256, 2313096, b+240)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	aB = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	Fn9878(m, b+512, b+224, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	Fn9876(m, b+464, b+192, b+176, b+160, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2640
	return
f:
	if p == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	F = Fn10003(m, b+272)
	a = m.M
	if F == 0 {
		goto d
	}
	goto c
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto i
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	Fn9072(m, b+464, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, D, i, c, f, l, E, F, e, G, g, j, H int32
	var n, o, p, q, I, J, K int32
	var r, L, N, O, P, h, s, Q, R, S, T, U, V, W, t, u int64
	var d, v, k, w, X, Y, Z, aa, ab, ac int64
	var x, y, ad, ae, z, af float64
	A = m.G0
	b = A - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto g
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 841000)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	ad = *(*float64)(unsafe.Add(a, uint32(f)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	P = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	ae = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ae
	l = Fn10106(m, i, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+l))) = i
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn9933(m, b+2352, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn9121(m, b+272, b+64, b+48, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if base.I32_wrap_i64(k) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = z
	if k == 7 {
		goto i
	}
	e = 0
j:
	if e == 0 {
		g = i
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	g = G
k:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[43])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+280))
	H = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + H
	o = j & 65535
	p = 3
	q = o << (uint(p) % 32)
	af = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(n+q+j&65528)+8)) = af
	*(*uint8)(unsafe.Add(a, uint32(n+o+q&524224))) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < uint32(p) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 2368
	return
g:
	if r == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	D = Fn10003(m, b+160)
	a = m.M
	if D == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = base.I32_trunc_sat_f64_u(z)
	goto j
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9166(m, b+2352, b+16, 680136, b, 5849232, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, c, n, I, J, K, L, N, o, e, O, f, i int32
	var P, p, q, r, Q, s, g, R, h, j, S, t, u, v, T, U int32
	var V, W, X, k, Y int32
	var d, w, Z, aa, ab, x, y, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, z, am, an, ao, ap, aq, ar, l, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, A, aL, aM int64
	var aN, B, C, aO, aP, aQ, aR, aS, D, E float64
	F = m.G0
	b = F - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	n = c + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	aN = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn10157(m, b+432, b+272, 376, 3616152)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	Fn8763(m, b+336, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	y = 4688573767046135808
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn9218(m, b+416, b+240, b+224, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn9870(m, l0, b+192, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(z+-1) {
		goto i
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto d
	}
b:
	m.G0 = b + 2512
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	e = o
k:
	if e == 0 {
		f = o
		goto l
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = O
l:
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(i)>>16) != f {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + P
	q = i & 65535
	r = q << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aP = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aP
m:
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	if l == 0 {
		goto e
	}
	if l != 7 {
		goto n
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto e
	}
n:
	s = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto o
	}
	g = s
p:
	if g == 0 {
		h = s
		goto q
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = R
q:
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[45])))
	if int32(uint32(j)>>16) != h {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + S
	u = j & 65535
	v = u << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	aS = *(*float64)(unsafe.Add(a, uint32(t+v+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aS
r:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn10157(m, b+368, b+96, 128016, 3616368)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn9870(m, b+352, b+80, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn9886(m, b+288, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(A+-1) {
		goto s
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+288))
	E = float64(0)
	k = base.F64_gt(D, E) | base.F64_lt(D, E) ^ 1
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	goto b
i:
	if z == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	N = Fn10003(m, b+144)
	a = m.M
	if N == 0 {
		goto b
	}
	goto d
j:
	e = base.I32_trunc_sat_f64_u(aO)
	goto k
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9162(m, b+304, b+128, 262272, 3616224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
o:
	g = base.I32_trunc_sat_f64_u(aR)
	goto p
g:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	Fn9162(m, b+304, b+112, 262328, 3616296)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
s:
	if base.B2i32(A == 0) != 0 {
		k = 1
		goto h
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	X = Fn10003(m, b)
	a = m.M
	k = base.B2i32(X == 0)
	goto h
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, D, f, E, g, c, F, k, h, G, l, H int32
	var I, J, K, L, n, o, N, O, P, Q, R, S, T, U int32
	var i, p, V, W, X, q, r, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var s, j, ah, t, d, u, e, v, w, ai, aj, ak, al, am, an, x int64
	var ao, ap, aq, ar, y int64
	var as, at, au, av, aw, ax, ay, az float64
	_ = C
	z = m.G0
	b = z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	f = Fn10114(m, l1, 4)
	a = m.M
	E = Fn10113(m, D+1137, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + g
	F = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(E)
	Fn10056(m, f)
	a = m.M
	k = 2
	Fn9120(m, b+496, k)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = g + base.I32_trunc_sat_f64_u(as)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(G)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	if l != 0 {
		goto c
	}
	H = Fn10115(m, 211080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(H)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Fn9394(m, b+512, b+288, 2188896, b+272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	Fn9304(m, b+512, b+256, b+240, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	at = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = at
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K == 0 {
		goto e
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	Fn9166(m, b+416, b+208, 6328, b+192, 2923152, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = g + n
	s = int64(*(*uint8)(unsafe.Add(a, uint32(o)+208)))
	au = *(*float64)(unsafe.Add(a, uint32(o)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	Fn9881(m, b+416, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+416))
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = av
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	Fn9405(m, b+480, b+144, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aw
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn9405(m, b+464, b+96, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ax
	v = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	ay = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ay
	if w == 0 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn9166(m, b+416, b+48, 211104, b+32, 2923224, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	az = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = az
	if x == 0 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9166(m, b+416, b+16, 211112, b, 2923296, 1)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2576
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(l)
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var v, a, w, x, y, z, A, c, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var d, T, U, V, W, g, X, Y, Z, h, aa, ab, ac, ad, ae, af int64
	var e, f, i, ag, j, ah, ai, aj, ak, al, am, k, an, l, ao, ap int64
	var n, aq, ar, as, at, au, o, av, aw, ax, ay, az, p int64
	var q, aA, r, s, aB, aC, aD, aE, aF, t, u, aG, aH float64
	v = m.G0
	a = v - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(w-(a+416)) < 131073 {
		goto c
	}
	Fn8678(m, a+416)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = U
	Fn10157(m, a+384, a+256, 721928, 5523000)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	Fn10157(m, a+368, a+240, 723760, 5523072)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 37
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = q
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	c = A + l1
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	aA = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = aA
	Y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	Z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Z
	Fn10157(m, a+352, a+224, 723208, 5523144)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(h+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+352))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
e:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = af
	Fn10157(m, a+336, a+176, 747808, 5523288)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
l:
	e = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if e == 0 {
		goto m
	}
	if e != 7 {
		f = e
		goto f
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		f = e
		goto f
	}
m:
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 9218868437227405312
	f = 1
f:
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 37
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	aC = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	ag = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ag
	Fn10157(m, a+272, a+160, 3152, 5523360)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = j
	ah = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ah
	if j != 1 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if ai != 1 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+352))
	aE = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.F64_lt(aD, aE) != 0 {
		goto h
	}
b:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	m.G0 = a + 2464
	return
a:
	return
d:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	Fn10157(m, a+336, a+192, 724936, 5523216)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
k:
	if h == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ab
	C = Fn10003(m, a+208)
	b = m.M
	if C == 0 {
		goto e
	}
	goto d
n:
	Fn10017(m, 42, 96824)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	aF = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = k
	an = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = an
	Fn10157(m, a+320, a+112, 723208, 5523432)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if 1 < uint64(l+-1) {
		goto o
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+320))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto i
	}
j:
	aH = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = aH
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	av = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	P = *(*int32)(unsafe.Add(b, uint32(a)+408))
	Fn10157(m, a+288, a+32, 3152, 5523648)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto n
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = az
	Fn9166(m, a+272, a+16, 747808, a, 5523720, 1)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = am
	G = Fn10149(m, a+144, a+128)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != -1 {
		goto b
	}
	goto h
i:
	aG = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = aG
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	aq = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aq
	K = *(*int32)(unsafe.Add(b, uint32(a)+408))
	Fn10157(m, a+288, a+80, 3152, 5523504)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto p
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	Fn9166(m, a+272, a+64, 724936, a+48, 5523576, 1)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
o:
	if l == 0 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ap
	J = Fn10003(m, a+96)
	b = m.M
	if J == 0 {
		goto j
	}
	goto i
p:
	Fn10017(m, 42, 96824)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, c, e, I, f, k, J, p, q, r, K, L int32
	var N, s, g, O, h, l, P, t, u, v, Q, R, S, w, i, T int32
	var j, n, U, x, y, z, V, A, W, X, Y, Z int32
	var d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, B, C, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, D, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, E int64
	var aR, aS, aT, aU, aV, aW, aX float64
	F = m.G0
	b = F - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa == 7 {
		goto f
	}
	e = o
g:
	if e == 0 {
		f = o
		goto h
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = I
h:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[47])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + J
	q = k & 65535
	r = q << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	aS = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aS
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	Fn10157(m, b+320, b+224, 133880, 3859800)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn9870(m, b+256, b+208, b+192, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ao == 7 {
		goto j
	}
	g = s
k:
	if g == 0 {
		h = s
		goto l
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
l:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[48])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + P
	u = l & 65535
	v = u << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aU = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aU
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn10157(m, b+256, b+144, 127936, 3859944)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn9870(m, b+256, b+128, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aA == 7 {
		goto n
	}
	i = w
o:
	if i == 0 {
		j = w
		goto p
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = T
p:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + U
	y = n & 65535
	z = y << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aW = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aW
q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	A = c + l1
	aX = *(*float64)(unsafe.Add(a, uint32(A)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aX
	D = int64(*(*uint8)(unsafe.Add(a, uint32(A)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn10157(m, b+288, b+64, 441296, 3860088)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	Fn10157(m, b+272, b+48, 441376, 3860160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn9870(m, b+256, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
s:
	m.G0 = b + 2400
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aR)
	goto g
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn9162(m, b+256, b+240, 443768, 3859728)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(aT)
	goto k
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	Fn9162(m, b+256, b+160, 443768, 3859872)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
n:
	i = base.I32_trunc_sat_f64_u(aV)
	goto o
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn9162(m, b+256, b+80, 444080, 3860016)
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
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var v, a, w, x, y, z, A, c, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var d, T, U, V, W, g, X, Y, Z, h, aa, ab, ac, ad, ae, af int64
	var e, f, i, ag, j, ah, ai, aj, ak, al, am, k, an, l, ao, ap int64
	var n, aq, ar, as, at, au, o, av, aw, ax, ay, az, p int64
	var q, aA, r, s, aB, aC, aD, aE, aF, t, u, aG, aH float64
	v = m.G0
	a = v - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(w-(a+416)) < 131073 {
		goto c
	}
	Fn8678(m, a+416)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = U
	Fn10157(m, a+384, a+256, 721928, 5525448)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	Fn10157(m, a+368, a+240, 723760, 5525520)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 37
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = q
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	c = A + l1
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	aA = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = aA
	Y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	Z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Z
	Fn10157(m, a+352, a+224, 723208, 5525592)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(h+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+352))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
e:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = af
	Fn10157(m, a+336, a+176, 748008, 5525736)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
l:
	e = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if e == 0 {
		goto m
	}
	if e != 7 {
		f = e
		goto f
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		f = e
		goto f
	}
m:
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = -4503599627370496
	f = 1
f:
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 37
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	aC = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	ag = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ag
	Fn10157(m, a+272, a+160, 3152, 5525808)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = j
	ah = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ah
	if j != 1 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if ai != 1 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+352))
	aE = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.F64_gt(aD, aE) != 0 {
		goto h
	}
b:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	m.G0 = a + 2464
	return
a:
	return
d:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	Fn10157(m, a+336, a+192, 725136, 5525664)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
k:
	if h == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ab
	C = Fn10003(m, a+208)
	b = m.M
	if C == 0 {
		goto e
	}
	goto d
n:
	Fn10017(m, 42, 96824)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	aF = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = k
	an = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = an
	Fn10157(m, a+320, a+112, 723208, 5525880)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if 1 < uint64(l+-1) {
		goto o
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+320))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto i
	}
j:
	aH = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = aH
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	av = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	P = *(*int32)(unsafe.Add(b, uint32(a)+408))
	Fn10157(m, a+288, a+32, 3152, 5526096)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto n
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = az
	Fn9166(m, a+272, a+16, 748008, a, 5526168, 1)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = am
	G = Fn10149(m, a+144, a+128)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 1 {
		goto b
	}
	goto h
i:
	aG = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = aG
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	aq = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aq
	K = *(*int32)(unsafe.Add(b, uint32(a)+408))
	Fn10157(m, a+288, a+80, 3152, 5525952)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto p
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	Fn9166(m, a+272, a+64, 725136, a+48, 5526024, 1)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
o:
	if l == 0 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ap
	J = Fn10003(m, a+96)
	b = m.M
	if J == 0 {
		goto j
	}
	goto i
p:
	Fn10017(m, 42, 96824)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, h, e, d, x, k, l, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, n, i, N, O, P int32
	var c, o, Q, R, S, j, p, T, U, V, W, X, Y, Z, q, aa int64
	var ab, ac, ad, ae, f, af, g, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, r, ay, az, aA, aB, aC, aD int64
	var aE, s int64
	var aF, aG, aH, t, aI, aJ, aK float64
	u = m.G0
	b = u - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = h + e
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aF
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	Fn10157(m, b+416, b+288, 3152, 5651160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	j = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	aG = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	l = h + k
	aH = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aH
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	Fn10157(m, b+368, b+272, 667232, 5651232)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	Fn9870(m, b+400, b+256, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if A != 33 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[50]))
	if B != 0 {
		t = float64(87832)
		goto g
	}
	C = Fn9365(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = base.F64_convert_i32_u(C)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = t
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn9164(m, b+336, b+192, b+176)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	aI = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(aI, float64(0)) != 0 {
		goto i
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	if f == 0 {
		goto c
	}
	if f != 7 {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto c
	}
j:
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	I = Fn10113(m, H+6422, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(I)
	if base.I32_wrap_i64(f) != 32 {
		goto k
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn8768(m, b+336, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
l:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
m:
	m.G0 = b + 2496
	return
a:
	return
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn9034(m, b+336, b+208, 32, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
c:
	Fn10017(m, 42, 97192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(n)
	i = h + n
	r = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	aK = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn3653(m, b+336, N, b+160, b+144, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto m
k:
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn10157(m, b+352, b+96, 54560, 6311400)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn9870(m, b+336, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	goto l
}
func Fn3805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, C, D, E, F, i, j, h, f int32
	var G, H, I, J, d, k, K, g, L, l, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, n, ab, ac, e int32
	var c, ad, ae, o, af, ag, p, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, q, r, aK, aL, aM, aN, s, aO, aP, aQ, aR, aS int64
	var aT, aU int64
	var aV, aW, aX, aY, t, u, aZ float64
	v = m.G0
	b = v - 2512
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	Fn10157(m, b+2496, b+304, 142880, 5437680)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if o == 0 {
		goto d
	}
	if o != 7 {
		goto g
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto d
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aW))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(B)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 0
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if ah != p {
		goto j
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(aX, float64(0)) != 0 {
		goto e
	}
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn10157(m, b+2496, b+240, 142880, 5438040)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aS
	e = b + 416
b:
	aT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	m.G0 = b + 2512
	return
a:
	return
d:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U != 72 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(aY))))
	u = base.F64_convert_i32_u(W)
m:
	if base.F64_gt(u, float64(0)) == 0 {
		goto f
	}
	e = l2
	goto b
h:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	Fn9872(m, b+416, b+288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
e:
	F = 2
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[5]))))
	h = i * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if uint32(G) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = f + j
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = 72
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(f)>>4)))) = uint8(I)
	d = f
o:
	k = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	g = K + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	Fn10157(m, b+400, b+224, 142880, 5437752)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	l = 0
	Fn10112(m, d, l, b+208)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	Fn10112(m, d, 1, b+192)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(d)
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(d+N)+12))
	if O == l {
		goto p
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	Fn10157(m, b+336, b+176, 97264, 5437824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn10157(m, b+320, b+160, 710696, 5437896)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn9870(m, b+368, b+144, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = b + 368
	goto b
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	D = Fn10149(m, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 1 {
		goto k
	}
	goto e
n:
	J = Fn10019(m, j, 72)
	a = m.M
	d = J
	goto o
p:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	Fn10157(m, b+352, b+96, 710696, 5437968)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn9192(m, b+368, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = b + 368
	goto b
f:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aa + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[52]))))
	aZ = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn10157(m, b+400, b, 142880, 5438112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = b + 400
	goto b
q:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	Y = Fn10149(m, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 1 {
		e = l2
		goto b
	}
	goto f
l:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn9872(m, b+2496, b+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 0
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = r
	if q != r {
		goto q
	}
	u = t
	goto m
}
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, l, K, L, n, N, d, f int32
	var O, o, P, p, q, Q, R, S, r, T, U, V, W, e, h, X int32
	var s, Y, Z, aa, ab int32
	var c, ac, ad, ae, af, i, ag, ah, t, ai, j, aj, ak, al, am, g int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, u, ax, ay, az, v, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, w int64
	var aL, x, k, y, aM, z, A, aN, aO, B, aP, aQ, aR float64
	C = m.G0
	b = C - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn10157(m, b+464, b+272, 710344, 5608248)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if G != 72 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(aL))))
	k = base.F64_convert_i32_u(I)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	y = float64(0)
	if base.F64_gt(k, y)|base.F64_lt(k, y) == 1 {
		d = l
		goto d
	}
	e = l
b:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	h = e + l1
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	s = e + X
	v = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	aP = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn10157(m, b+2528, b+64, 3152, 5608464)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aQ
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	aR = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	Fn10157(m, b+400, b+48, 3152, 5608536)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn9873(m, b+2528, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = b + 2544
		return
	}
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = d + l1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	o = d + O
	aM = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = z
	t = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	Fn10157(m, b+2528, b+224, 710344, 5608320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	A = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = A
	if j == 0 {
		goto e
	}
	if j != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto e
	}
h:
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+q))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	aN = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aN
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	S = *(*int32)(unsafe.Add(a, uint32(d+R)))
	r = d + S
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	aO = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aO
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	Fn10157(m, b+352, b+208, 710344, 5608392)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	B = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = B
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn9876(m, b+320, b+192, b+176, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn9212(m, b+2528, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = B
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn9899(m, b+2528, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = d
	goto b
i:
	if i != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	e = K
	goto b
f:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn9872(m, b+2528, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = x
	if 1 < uint64(i+-1) {
		goto i
	}
	k = x
	goto g
j:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	N = Fn10003(m, b+240)
	a = m.M
	if N == L {
		e = n
		goto b
	}
	d = n
	goto d
}
func Fn5155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, e, c, P, s, Q, t, u, r, f, R, S, T int32
	var U, d, v, V, g, W, w, X, Y, x, Z, aa, y, ab, ac, z int32
	var ad, ae, A, af, ag, h, ah, ai, aj int32
	var ak, i, B, C, al, am, an, ao, j, D, ap, aq, ar, k, E, as int64
	var at, au, l, F, av, aw, ax, n, G, H, ay, az, aA, aB, o, aC int64
	var I, aD, p, J, aE, aF, aG, aH, aI, aJ, aK, K, q, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY float64
	L = m.G0
	b = L - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+864)) < 131073 {
		goto b
	}
	Fn8678(m, b+864)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	s = e + P
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	aO = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aO
	Q = 6
	t = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[5]))))
	r = t * 12
	f = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	R = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(R) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = f + u
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = 72
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(f)>>4)))) = uint8(T)
	d = f
d:
	v = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	g = V + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	aP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aP
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	w = e + W
	aQ = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aQ
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	C = int64(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	al = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	Fn9870(m, b+640, b+416, b+400, b+384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	Fn10112(m, d, 0, b+368)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	x = e + Y
	aR = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aR
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	D = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	ap = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	Fn9881(m, b+608, b+352, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	Fn10112(m, d, 1, b+320)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	y = e + aa
	aS = *(*float64)(unsafe.Add(a, uint32(y)+3080))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aS
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	E = int64(*(*uint8)(unsafe.Add(a, uint32(y)+3088)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	as = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Fn9881(m, b+576, b+304, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	Fn10112(m, d, 2, b+272)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	z = e + ac
	aT = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aT
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	F = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	av = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	Fn9881(m, b+544, b+256, b+240)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn10112(m, d, 3, b+224)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aU
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	A = e + ae
	aV = *(*float64)(unsafe.Add(a, uint32(A)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aV
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(A)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	ay = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	az = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn9870(m, b+512, b+208, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn10112(m, d, 4, b+160)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	h = e + ag
	aW = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aW
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	aX = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aX
	I = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn9881(m, b+688, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aY
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn9876(m, b+464, b+112, b+96, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn10112(m, d, 5, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(d)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		m.G0 = b + 2912
		return
	}
a:
	return
c:
	U = Fn10019(m, u, 72)
	a = m.M
	d = U
	goto d
}
func Fn5486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, t, u, f, g, F, G, H, I, J, v, d int32
	var K, L, N, w, O, P, Q, R, S, T, U, V, W int32
	var h, x, i, y, k, X, Y, Z, l, aa, ab, ac, ad, ae, e, af int64
	var n, z, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var j, au, o, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, p, c, aH, q, aI, aJ, A, aK, r, s float64
	_ = F
	B = m.G0
	b = B - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+368)) < 131073 {
		goto e
	}
	Fn8678(m, b+368)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	x = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	y = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	Fn9473(m, b+2432, b+256, b+240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = base.I32_trunc_sat_f64_u(aG)
	f = t + u
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = base.B2i32(g != 72)
	p = base.F64_add(aF, float64(-1))
	c = float64(0)
	k = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = c
	if g != 72 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	q = base.F64_convert_i32_u(G)
	l = 1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if aa != 1 {
		goto f
	}
	if l != 1 {
		goto f
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_lt(aI, q) != 0 {
		goto g
	}
o:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
p:
	m.G0 = b + 2448
	return
a:
	return
q:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn9880(m, b+352, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	Fn5488(m, l0, b, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
m:
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn9872(m, b+2432, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	q = aH
	l = Z
	goto n
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if g != 72 {
		goto r
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(c)
s:
	if 2147483646 < uint32(d) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(K) <= uint32(d) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(L) <= uint32(d) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(t+N+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto t
	}
	r = base.F64_reinterpret_i64(e)
	j = 1
j:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn5487(m, b+2432, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = k
	if k != 1 {
		goto k
	}
	if o != 1 {
		goto k
	}
	if base.F64_gt(s, p) == 0 {
		goto d
	}
u:
	goto q
f:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	I = Fn10149(m, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto o
	}
	goto g
c:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	r = aK
	j = at
	goto j
r:
	if g&-129 != 67 {
		goto v
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn9060(m, b+2432, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto w
	}
	v = 0
x:
	d = v
	goto s
w:
	v = -1
	goto x
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn9878(m, b+2432, b+112, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(u)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9424(m, b+2432, b+80, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
t:
	if e&4398046511104 == 0 {
		goto y
	}
	w = b + 2432
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	af = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	A = aJ
	n = af
z:
	if base.I32_wrap_i64(n) != 0 {
		r = A
		j = n
		goto j
	}
	goto b
y:
	A = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	n = int64(uint64(e)>>43) & 255
	goto z
v:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn9878(m, b+2432, b+176, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
d:
	p = s
	c = base.F64_add(c, float64(1))
	k = o
	goto l
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	T = Fn10149(m, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 1 {
		goto u
	}
	goto d
	goto d
}
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, l, J, K, L, f, i, N, c, n, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var d, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, o, am, an, ao int64
	var ap, p, aq, ar, as, at, au, av, aw, ax, q, r, s, t, ay, j int64
	var u, v, w, az, k, x, y, aA, aB, aC, aD, z, A, B, e, aE int64
	var aF, aG, aH, aI, aJ, aK, C int64
	var aL, g, aM, D, E, h float64
	F = m.G0
	b = F - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = I + l1
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	aL = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aL
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	Fn10157(m, b+464, b+288, 316048, 4757928)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	Fn10157(m, b+432, b+272, 127048, 4758000)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn10157(m, b+368, b+256, 622128, 4758072)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	o = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = b + 352
	i = b + 240
	N = m.G0
	c = N - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if n == 6 {
		goto j
	}
	if n != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	Fn8721(m, c+32, c+16)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	Fn8779(m, f, c)
	a = m.M
e:
	m.G0 = c + 48
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(p+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aM))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
f:
	Fn9120(m, b+416, 4)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	Fn10157(m, b+400, b+208, 376, 4758144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	Fn9306(m, b+368, b+192, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+448))
	q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	r = q + -1
	if 3 < uint64(r) {
		goto b
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	s = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(s) {
		goto n
	}
	t = s
o:
	j = t
h:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	u = o + -1
	if 3 < uint64(u) {
		goto c
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto p
	}
	v = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(v) {
		goto q
	}
	w = v
r:
	k = w
i:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	x = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn9895(m, b+496, b+160, b+144, b+128, 2, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn10157(m, b+368, b+112, 127048, 4775352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn10157(m, b+448, b+96, 622488, 4775424)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	Y = Fn10113(m, X+7721, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(Y)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn5009(m, b+368, b+80, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2560
	return
l:
	if p == 0 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	R = Fn10003(m, b+224)
	a = m.M
	if R == 0 {
		goto g
	}
	goto f
b:
	j = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto h
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	ay = Fn9997(m, h)
	a = m.M
	j = ay
	goto h
n:
	t = 9221120237041090560
	goto o
c:
	k = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
t:
	az = Fn9997(m, g)
	a = m.M
	k = az
	goto i
q:
	w = 9221120237041090560
	goto r
}
func Fn5585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, r, c, e, P, f, n, Q, s, t, u, R, v int32
	var g, S, h, o, T, w, x, y, U, z, i, V, j, p, W, A int32
	var B, C, X, Y, Z, aa, D, k, ab, l, q, ac, E, F, G, ad int32
	var ae, af int32
	var d, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, H, I, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, J int64
	var K, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV float64
	L = m.G0
	b = L - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ag == 7 {
		goto h
	}
	e = r
i:
	if e == 0 {
		f = r
		goto j
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = P
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[69])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + Q
	t = n & 65535
	u = t << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	aP = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aP
k:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	v = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if am == 7 {
		goto l
	}
	g = v
m:
	if g == 0 {
		h = v
		goto n
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
n:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[70])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + T
	x = o & 65535
	y = x << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	aR = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aR
o:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	z = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto p
	}
	i = z
q:
	if i == 0 {
		j = z
		goto r
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = V
r:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[71])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + W
	B = p & 65535
	C = B << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	aT = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aT
s:
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn10157(m, b+288, b+144, 245768, 3081192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn10157(m, b+272, b+128, 45288, 3081264)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn9870(m, b+256, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aE == 7 {
		goto t
	}
	k = D
u:
	if k == 0 {
		l = D
		goto v
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ab
v:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[72])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + ac
	F = q & 65535
	G = F << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aV = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aV
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn10157(m, b+224, b+48, 128016, 3081408)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn5580(m, l0, b, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aO)
	goto i
c:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	Fn9162(m, b+208, b+192, 45304, 3080976)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aQ)
	goto m
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9162(m, b+208, b+176, 262328, 3081048)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto o
p:
	i = base.I32_trunc_sat_f64_u(aS)
	goto q
e:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn9162(m, b+208, b+160, 245536, 3081120)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
t:
	k = base.I32_trunc_sat_f64_u(aU)
	goto u
f:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn9162(m, b+208, b+64, 245536, 3081336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, c, A, B, f, C, D, E, F, G, H, g int32
	var I, J, K, L, N, O, P int32
	var d, h, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, i int64
	var j, ad, k, ae, af, ag, ah, ai, l, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, n, av, aw, ax, ay, o int64
	var az, p, aA, aB, q, aC, aD, r, s, t, aE, aF, u, v, e float64
	w = m.G0
	b = w - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+448)) < 131073 {
		goto e
	}
	Fn8678(m, b+448)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = z + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	az = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	A = Fn10129(m, b+256, 6352, 1)
	a = m.M
	if A != 0 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	B = Fn10129(m, b+240, 6344, 1)
	a = m.M
	if B == 0 {
		goto i
	}
h:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	p = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(f)
	Fn5922(m, b+368, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f&127 != 67 {
		goto j
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if T&4294967167 != 67 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Fn10122(m, b+400, b+192, b+176)
	a = m.M
k:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+400))
	i = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aB
	q = float64(570536)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		e = q
		goto b
	}
	v = q
l:
	Fn10056(m, l1)
	a = m.M
	e = v
b:
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = e
	Fn10056(m, l1)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2496
	return
a:
	return
i:
	aC = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn10157(m, b+384, b+160, 569672, 4489512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aD
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn9870(m, b+304, b+144, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(l+-1) {
		goto m
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto f
	}
g:
	Fn5922(m, b+416, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn5925(m, b+272, l1, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	Fn10015(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn9559(m, b+400, b+224, b+208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
j:
	if f != 1 {
		goto c
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if Y != 1 {
		goto c
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(D)
	aA = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(p, aA)
	e = float64(570536)
	goto b
f:
	t = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = base.I64_extend_i32_u(g)
	Fn5922(m, b+320, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g&127 != 67 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if al&4294967167 != 67 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn10122(m, b+288, b+48, b+32)
	a = m.M
o:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aF
	u = float64(570560)
	if 3 <= uint32(base.I32_wrap_i64(n)) {
		v = u
		goto l
	}
	e = u
	goto b
m:
	if l == 0 {
		goto g
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	H = Fn10003(m, b+96)
	a = m.M
	if H == 0 {
		goto g
	}
	goto f
d:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	Fn9559(m, b+288, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
n:
	if g != 1 {
		goto d
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if aq != 1 {
		goto d
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(J)
	aE = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(t, aE)
	e = float64(570560)
	goto b
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, b, E, F, n, e, c, o, p, G, H, I, J, j, K, q int32
	var L, N, O, P, Q, R, S, T, U, V, W, X int32
	var d, r, s, t, u, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, v, w, f, an, ao, ap, aq, g, ar, h, x, as int64
	var at, y, au, av, aw, ax, z, i, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, A, aH, B, k, aI, l, aJ, aK, C float64
	_ = Q
	D = m.G0
	b = D - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 5)
	a = m.M
	c = n + e
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aD
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	aE = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aE
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	aF = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aF
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	p = n + o
	aG = *(*float64)(unsafe.Add(a, uint32(p)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aG
	u = int64(*(*uint8)(unsafe.Add(a, uint32(p)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Fn10157(m, b+368, b+256, 128816, 4306344)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn10157(m, b+352, b+240, 183536, 4306416)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn10157(m, b+336, b+224, 368, 4306488)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	Fn9870(m, b+320, b+208, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = A
	if uint32(j) < 3 {
		q = j
		B = A
		goto h
	}
	Fn10056(m, e)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	q = K
	B = aH
h:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = B
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(q) & 255
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn10157(m, b+320, b+160, 446648, 4306560)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn9876(m, b+320, b+144, b+128, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if g == 0 {
		goto i
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if g != 7 {
		h = g
		l = k
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		h = g
		l = k
		goto c
	}
i:
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = ar
	l = aI
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto d
	}
	if x != 7 {
		goto k
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto d
	}
k:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	Fn10157(m, b+400, b+80, 471856, 4306632)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+400))
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aK
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn10157(m, b+320, b+64, 473552, 4306704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	S = Fn10113(m, R+3988, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(S)
	T = *(*int32)(unsafe.Add(a, _consts[73]))
	if T != 0 {
		C = float64(87744)
		goto m
	}
	U = Fn9340(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = base.F64_convert_i32_u(U)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = C
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9128(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 2464
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, t, d, h, V, i, l, W, u, v, w, X, x int32
	var Y, n, o, y, p, c, z, Z, aa, A, ab, ac, ad, ae, B, af int32
	var ag, j, ah, ai, k, aj int32
	var g, ak, al, am, an, C, ao, D, E, ap, aq, ar, as, e, at, au int64
	var av, aw, f, F, G, ax, ay, H, I, az, J, aA, K, L, N, O int64
	var q, aB, aC, aD, P int64
	var aE, aF, aG, aH, r, Q, s, R float64
	S = m.G0
	b = S - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+256)) < 131073 {
		goto g
	}
	Fn8678(m, b+256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto k
	}
	h = t
l:
	if h == 0 {
		i = t
		goto m
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = V
m:
	if i == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[74])))
	if int32(uint32(l)>>16) != i {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	u = d + W
	v = l & 65535
	w = v << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	aF = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aF
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	x = 0
	aG = *(*float64)(unsafe.Add(a, uint32(b)+240))
	E = C & 4294967295
	if E == 72 {
		n = x
		goto o
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn9115(m, b+224, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	Fn10116(m, b+96)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = base.I32_trunc_sat_f64_u(aH)
o:
	o = d + n
	y = base.I32_trunc_sat_f64_u(aG)
	p = d + y
	c = x
p:
	if E != 72 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z <= c {
		goto i
	}
	if uint32(z) <= uint32(c) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(Z) <= uint32(c) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(d+aa+c<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
c:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	if base.I32_wrap_i64(I) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(y)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9424(m, b+192, b+48, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
s:
	j = c + 1
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn10157(m, b+176, b+32, 715680, 5480808)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	ai = Fn10129(m, b+16, 48168, 5)
	a = m.M
	if ai == 0 {
		c = j
		goto p
	}
	k = 1
	q = 2
	s = float64(1)
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if aB != 0 {
		goto t
	}
	if n == 0 {
		goto u
	}
t:
	Fn10117(m)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9116(m, b+176, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
u:
	if k != 0 {
		goto v
	}
	P = 2
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	if k != 0 {
		goto x
	}
	R = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2304
	return
a:
	return
k:
	h = base.I32_trunc_sat_f64_u(aE)
	goto l
h:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn9162(m, b+176, b+128, 243488, 5480736)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
i:
	k = 0
	q = 0
	s = float64(0)
	goto j
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	goto c
q:
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn9207(m, b+176, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ac) < 3 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ad) <= 2 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+ae)+16))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(G+-1) {
		goto A
	}
	r = float64(0)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_gt(Q, r)|base.F64_lt(Q, r) != 1 {
		j = c
		goto d
	}
	k = 0
	q = 0
	s = r
	goto j
r:
	if e&4398046511104 != 0 {
		A = b + 176
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
e:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	goto f
z:
	if f&4398046511104 != 0 {
		B = b + 144
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
A:
	if G == 0 {
		j = c
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	af = Fn10003(m, b+64)
	a = m.M
	if af != 0 {
		goto i
	}
	j = c
	goto d
v:
	P = q
	goto w
x:
	R = s
	goto y
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, k, e, n, f, E, o, F, G, H, I, J, g int32
	var i, K, d, p, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, q, Y, Z, aa, r, ab, ac, ad, ae, af, ag, ah int64
	var j, ai, aj, ak, al, am, an, ao, ap, s, aq, ar, as, at, t, au int64
	var av, aw, ax, ay, az, aA, aB, u, v, w, aC, l, x, y, aD, aE int64
	var aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, h, aQ, z, A float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + l1
	aL = *(*float64)(unsafe.Add(a, uint32(e)+2680))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aL
	aM = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = 2
	Fn9120(m, b+496, n)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = k + base.I32_trunc_sat_f64_u(aO)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4659096959817089024
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	if o != 0 {
		goto h
	}
	F = Fn10115(m, 726096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn9394(m, b+368, b+312, 2483088, b+296)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aP = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aP
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn10157(m, b+464, b+280, 721384, 5496432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 336
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	Fn8721(m, d+32, d+16)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aQ))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn10157(m, b+416, b+120, 376, 5496504)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2592
	return
l:
	if t == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aC = Fn9997(m, h)
	a = m.M
	l = aC
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto q
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var t, a, u, v, w, h, x, y, z, A, B, C, D, E, F, G int32
	var c, i, H, f, I, J, K, L, N, O, P, Q, j, R, S, T int64
	var U, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, k, l, g, aq, ar, as, at, n, e int64
	var o, p, au, av, aw, ax, q int64
	var ay, r, s float64
	t = m.G0
	a = t - 2736
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+688)) < 131073 {
		goto c
	}
	Fn8678(m, a+688)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	h = w + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	ay = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	H = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = H
	Fn10157(m, a+656, a+288, 6328, 2873904)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f
	I = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Q
	Fn9933(m, a+544, a+272, a+256, a+240, a+224, a+208)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(j+-1) {
		goto e
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+544))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
f:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(b, uint32(l0))) = q
	m.G0 = a + 2736
	return
a:
	return
b:
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if T&4294967167 != 67 {
		goto g
	}
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = V
h:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = Z
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	aa = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	Fn8818(m, a+624, a+160, a+144, a+128)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if ac&4294967167 != 67 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ae
j:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ak
	Fn10157(m, a+592, a+96, 97528, 2873976)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if al&4294967167 != 67 {
		goto k
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = an
d:
	k = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = l
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = 4686022900069695488
	aq = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4686023724703416320
	as = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4686024549337137152
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = 4686025373970857984
	Fn10143(m, a+560, 7, a+368)
	b = m.M
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = n
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	p = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	au = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = av
	Fn9118(m, a+352, a+64, a+48, a+32, a+16)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a))) = ax
	Fn10015(m, a)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if j == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	z = Fn10003(m, a+192)
	b = m.M
	if z != 0 {
		goto f
	}
	goto b
g:
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = X
	Fn9072(m, a+576, a+176)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	af = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	Fn9072(m, a+576, a+112)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
k:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ap
	Fn9072(m, a+480, a+80)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, k, e, n, f, E, o, F, G, H, I, J, g int32
	var i, K, d, p, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, q, Y, Z, aa, r, ab, ac, ad, ae, af, ag, ah int64
	var j, ai, aj, ak, al, am, an, ao, ap, s, aq, ar, as, at, t, au int64
	var av, aw, ax, ay, az, aA, aB, u, v, w, aC, l, x, y, aD, aE int64
	var aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, h, aQ, z, A float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + l1
	aL = *(*float64)(unsafe.Add(a, uint32(e)+2760))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aL
	aM = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = 2
	Fn9120(m, b+496, n)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = k + base.I32_trunc_sat_f64_u(aO)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694487765214035968
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	if o != 0 {
		goto h
	}
	F = Fn10115(m, 726536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn9394(m, b+368, b+312, 2483880, b+296)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aP = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aP
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn10157(m, b+464, b+280, 721384, 5498880)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 336
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	Fn8721(m, d+32, d+16)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aQ))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn10157(m, b+416, b+120, 376, 5498952)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2592
	return
l:
	if t == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aC = Fn9997(m, h)
	a = m.M
	l = aC
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto q
}
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, Y, t, c, d, Z, h, o, aa, u, v, w, ab int32
	var ac, i, x, ad, j, p, ae, y, z, A, af, ag, ah, ai, k, q int32
	var aj, B, C, D, E, ak, F, f, al, l, r, am, G, H, I, J int32
	var an, ao, ap int32
	var K, aq, ar, g, L, as, at, au, av, aw, ax, ay, az, N, O, e int64
	var P, s, aA, aB, aC, aD, aE, Q, aF, aG, aH, aI, aJ, aK int64
	var R, S, n, T, U, aL, aM float64
	V = m.G0
	b = V - 2336
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(K+-1) {
		goto k
	}
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 266968)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(g) == 0 {
		goto l
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = n
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if g == 7 {
		goto m
	}
	d = t
n:
	if d == 0 {
		h = t
		goto o
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	h = Z
o:
	if h == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[77])))
	if int32(uint32(o)>>16) != h {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + aa
	v = o & 65535
	w = v << 3
	*(*int64)(unsafe.Add(a, uint32(u+w+o&65528)+8)) = 0
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))) = uint8(ab)
p:
	i = 0
	x = Fn10106(m, i, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+x))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 72
	T = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = T
	if d == i {
		j = i
		goto q
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = ad
q:
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[78])))
	if int32(uint32(p)>>16) != j {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + ae
	z = p & 65535
	A = z << 3
	*(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8)) = T
	af = 72
	*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))) = uint8(af)
	Fn10056(m, d)
	a = m.M
r:
	N = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn9121(m, b+2320, b+96, b+80, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = U
	if d != 0 {
		goto s
	}
	k = 0
t:
	if k == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[79])))
	if int32(uint32(q)>>16) != k {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	B = c + aj
	C = q & 65535
	D = 3
	E = C << (uint(D) % 32)
	*(*float64)(unsafe.Add(a, uint32(B+E+q&65528)+8)) = U
	*(*uint8)(unsafe.Add(a, uint32(B+C+E&524224))) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < uint32(D) {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	F = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aE == 7 {
		goto u
	}
	f = F
v:
	if f == 0 {
		l = F
		goto w
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	l = al
w:
	if l == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[80])))
	if int32(uint32(r)>>16) != l {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	G = c + am
	H = r & 65535
	I = 3
	J = H << (uint(I) % 32)
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(G+J+r&65528)+8)) = aM
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < uint32(I) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 2336
	return
k:
	if K == 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Y = Fn10003(m, b+176)
	a = m.M
	if Y == 0 {
		goto e
	}
	goto d
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = base.I32_trunc_sat_f64_u(n)
	goto n
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn9166(m, b+2320, b+160, 221424, b+144, 3072192, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
g:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn9166(m, b+2320, b+128, 97064, b+112, 3072264, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
s:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = ai
	goto t
h:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn9166(m, b+2320, b+48, 266776, b+32, 3072336, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto i
u:
	f = base.I32_trunc_sat_f64_u(aL)
	goto v
j:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9166(m, b+2320, b+16, 221424, b, 3072408, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var ab, b, ac, ad, w, d, j, ae, k, o, af, x, y, z, ag, A int32
	var ah int32
	var ai, aj, p, ak, c, e, f, g, h, i float64
	var al, am, an, ao, ap, aq, B, l, ar, n, C, D, E, F, G, H int64
	var as, q, I, J, K, at, r, L, N, O, au, s, P, Q, R, av int64
	var t, S, T, U, V, aw, u, W, X, Y, Z, ax, v, ay, az, aA int64
	var aB, aC, aD, aa int64
	ab = m.G0
	b = ab - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+160)) < 131073 {
		goto g
	}
	Fn8678(m, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto h
	}
g:
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto q
	}
	j = w
r:
	if j == 0 {
		k = w
		goto s
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ae
s:
	if k == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[81])))
	if int32(uint32(o)>>16) != k {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	x = d + af
	y = o & 65535
	z = y << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	aj = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aj
t:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if l == 0 {
		goto u
	}
	p = *(*float64)(unsafe.Add(a, uint32(l7)))
	if l != 7 {
		n = l
		c = p
		goto j
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		n = l
		c = p
		goto j
	}
u:
	A = d + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(A)+176)))
	ak = *(*float64)(unsafe.Add(a, uint32(A)+168))
	n = ar
	c = ak
j:
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l6)))
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = B + -1
	if 3 < uint64(F) {
		goto a
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto v
	}
	G = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(G) {
		goto w
	}
	H = G
x:
	q = H
k:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	I = D + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto y
	}
	J = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(J) {
		goto z
	}
	K = J
A:
	r = K
l:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	L = C + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto C
	}
	O = N
D:
	s = O
m:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	P = n + -1
	if 3 < uint64(P) {
		goto d
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto F
	}
	R = Q
G:
	t = R
n:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	U = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(U) {
		goto I
	}
	V = U
J:
	u = V
o:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	i = *(*float64)(unsafe.Add(a, uint32(l8)))
	W = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	Y = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Y) {
		goto L
	}
	Z = Y
M:
	v = Z
p:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	Fn9895(m, b+128, b+32, b+16, b, 6, b+64)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
		m.G0 = b + 2208
		return
	}
h:
	return
q:
	j = base.I32_trunc_sat_f64_u(ai)
	goto r
i:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn9162(m, b+128, b+48, 444960, 4021080)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto h
	}
	goto t
a:
	q = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
v:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto a
	}
N:
	as = Fn9997(m, g)
	a = m.M
	q = as
	goto k
w:
	H = 9221120237041090560
	goto x
b:
	r = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
O:
	at = Fn9997(m, f)
	a = m.M
	r = at
	goto l
z:
	K = 9221120237041090560
	goto A
c:
	s = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
B:
	if base.F64_ge(e, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	au = Fn9997(m, e)
	a = m.M
	s = au
	goto m
C:
	O = 9221120237041090560
	goto D
d:
	t = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto n
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto d
	}
Q:
	av = Fn9997(m, c)
	a = m.M
	t = av
	goto n
F:
	R = 9221120237041090560
	goto G
e:
	u = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto o
H:
	if base.F64_ge(h, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
R:
	aw = Fn9997(m, h)
	a = m.M
	u = aw
	goto o
I:
	V = 9221120237041090560
	goto J
f:
	v = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto p
K:
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
S:
	ax = Fn9997(m, i)
	a = m.M
	v = ax
	goto p
L:
	Z = 9221120237041090560
	goto M
}
func Fn7085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, l, d, e, E, f, i, F, n, o, p, G, q int32
	var g, H, h, j, I, r, s, t, J, K, L, N, O, u, P, Q int32
	var R, S, T, U int32
	var c, V, W, X, Y, Z, aa, ab, ac, ad, ae, v, w, x, y, af int64
	var ag, ah, ai, k, aj, ak, al, am, an, z, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, A int64
	var aH, aI, aJ, aK, aL, aM float64
	B = m.G0
	b = B - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V == 7 {
		goto f
	}
	e = l
g:
	if e == 0 {
		f = l
		goto h
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
h:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[82])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + F
	o = i & 65535
	p = o << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	aI = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aI
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	q = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto j
	}
	g = q
k:
	if g == 0 {
		h = q
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = H
l:
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[83])))
	if int32(uint32(j)>>16) != h {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + I
	s = j & 65535
	t = s << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	aK = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aK
m:
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn10157(m, b+400, b+224, 125312, 3232752)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	y = 4688299576333959168
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	Fn9890(m, b+448, b+208, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	if k == 1 {
		goto n
	}
	if base.I32_wrap_i64(k) == 1 {
		goto b
	}
o:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2512
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aH)
	goto g
d:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Fn9162(m, b+304, b+256, 45304, 3232608)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(aJ)
	goto k
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn9162(m, b+304, b+240, 245536, 3232680)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
b:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn10155(m, b+304, b+160, 245448, 3232824, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	O = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	u = d + O
	aM = *(*float64)(unsafe.Add(a, uint32(u)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aM
	z = int64(*(*uint8)(unsafe.Add(a, uint32(u)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn10157(m, b+368, b+144, 238160, 3232896)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	Fn10155(m, b+352, b+128, 245536, 3232968, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	Fn10157(m, b+336, b+112, 263688, 3233040)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Fn9881(m, b+320, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9876(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn10015(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(aL, float64(-1)) != 0 {
		goto o
	}
	goto b
	goto b
}
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, A, f, c, B, C, D, E, F, G, H, I, J, K int32
	var L, h, N, O, P int32
	var d, i, j, k, Q, R, l, n, S, T, U, V, W, X, Y, Z int64
	var o, p, aa, ab, ac, ad, q, ae, af, r, s, ag, ah, g, t, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, u, v, av, aw int64
	var e, w, x, ax float64
	_, _ = B, C
	y = m.G0
	b = y - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+496)) < 131073 {
		goto e
	}
	Fn8678(m, b+496)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	e = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if i != 1 {
		goto i
	}
	if base.F64_eq(e, float64(238)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(145)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(10)) != 0 {
		goto a
	}
	if base.F64_ne(e, float64(107)) != 0 {
		goto d
	}
a:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto j
	}
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2560
	return
c:
	return
d:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	k = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	Q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	D = Fn10154(m, b+336, b+320)
	a = m.M
	if D != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = 4628574517030027264
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	S = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	E = Fn10154(m, b+304, b+288)
	a = m.M
	if E == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	Fn10157(m, b+480, b+272, 97168, 3786648)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	G = Fn10154(m, b+256, b+240)
	a = m.M
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto k
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	Fn10004(m, l0, b+224, b+208)
	a = m.M
	goto b
i:
	f = base.I32_trunc_sat_f64_u(e)
	c = base.I32_wrap_i64(i)
	B = base.B2i32(c != 1)
	if c != 1 {
		goto l
	}
	if f == 238 {
		goto a
	}
l:
	if c != 1 {
		goto m
	}
	if f == 145 {
		goto a
	}
m:
	C = base.B2i32(c != 1)
	if c != 1 {
		goto n
	}
	if f == 10 {
		goto a
	}
n:
	if c != 1 {
		goto d
	}
	if f == 107 {
		goto a
	}
	goto d
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	Fn7836(m, b+2544, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(q+-1) {
		goto o
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto g
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	h = L + l1
	ax = *(*float64)(unsafe.Add(a, uint32(h)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ax
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	Fn9933(m, b+448, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto q
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn10004(m, l0, b+160, b+144)
	a = m.M
	goto b
o:
	if q == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	J = Fn10003(m, b+176)
	a = m.M
	if J == 0 {
		goto h
	}
	goto g
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, l, K, L, n, N, d, f int32
	var O, o, P, p, q, Q, R, S, r, T, U, V, W, e, h, X int32
	var s, Y, Z, aa, ab int32
	var c, ac, ad, ae, af, i, ag, ah, t, ai, j, aj, ak, al, am, g int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, u, ax, ay, az, v, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, w int64
	var aL, x, k, y, aM, z, A, aN, aO, B, aP, aQ, aR float64
	C = m.G0
	b = C - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn10157(m, b+464, b+272, 710344, 5608608)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if G != 72 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(aL))))
	k = base.F64_convert_i32_u(I)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	y = float64(0)
	if base.F64_gt(k, y)|base.F64_lt(k, y) == 1 {
		d = l
		goto d
	}
	e = l
b:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	h = e + l1
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	s = e + X
	v = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	aP = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn10157(m, b+2528, b+64, 3152, 5608824)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aQ
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	aR = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	Fn10157(m, b+400, b+48, 3152, 5608896)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn9873(m, b+2528, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = b + 2544
		return
	}
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = d + l1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	o = d + O
	aM = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = z
	t = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	Fn10157(m, b+2528, b+224, 710344, 5608680)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	A = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = A
	if j == 0 {
		goto e
	}
	if j != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto e
	}
h:
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+q))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	aN = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aN
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	S = *(*int32)(unsafe.Add(a, uint32(d+R)))
	r = d + S
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	aO = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aO
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	Fn10157(m, b+352, b+208, 710344, 5608752)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	B = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = B
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn9876(m, b+320, b+192, b+176, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn9212(m, b+2528, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = B
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn9899(m, b+2528, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = d
	goto b
i:
	if i != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	e = K
	goto b
f:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn9872(m, b+2528, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = x
	if 1 < uint64(i+-1) {
		goto i
	}
	k = x
	goto g
j:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	N = Fn10003(m, b+240)
	a = m.M
	if N == L {
		e = n
		goto b
	}
	d = n
	goto d
}
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, k, e, n, f, E, o, F, G, H, I, J, g int32
	var i, K, d, p, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, q, Y, Z, aa, r, ab, ac, ad, ae, af, ag, ah int64
	var j, ai, aj, ak, al, am, an, ao, ap, s, aq, ar, as, at, t, au int64
	var av, aw, ax, ay, az, aA, aB, u, v, w, aC, l, x, y, aD, aE int64
	var aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, h, aQ, z, A float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + l1
	aL = *(*float64)(unsafe.Add(a, uint32(e)+2120))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aL
	aM = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = 2
	Fn9120(m, b+496, n)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = k + base.I32_trunc_sat_f64_u(aO)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4683224642977005568
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	if o != 0 {
		goto h
	}
	F = Fn10115(m, 725400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn9394(m, b+368, b+312, 2481864, b+296)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aP = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aP
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn10157(m, b+464, b+280, 721384, 5493552)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 336
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	Fn8721(m, d+32, d+16)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aQ))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn10157(m, b+416, b+120, 376, 5493624)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2592
	return
l:
	if t == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aC = Fn9997(m, h)
	a = m.M
	l = aC
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto q
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, r, c, e, O, f, l, P, s, t, u, Q, R int32
	var g, S, T, v, h, U, i, n, V, w, x, y, W, X, Y, z int32
	var j, Z, k, o, aa, A, B, C, ab, ac int32
	var d, ad, ae, af, ag, p, q, ah, ai, aj, ak, D, al, am, an, ao int64
	var ap, aq, ar, as, at, E, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, F, G, H, I, aJ, aK, aL, aM, J int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV float64
	K = m.G0
	b = K - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == 7 {
		goto g
	}
	e = r
h:
	if e == 0 {
		f = r
		goto i
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = O
i:
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[85])))
	if int32(uint32(l)>>16) != f {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + P
	t = l & 65535
	u = t << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ae
	aO = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aO
j:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn9870(m, b+368, b+256, b+240, b+224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = c + l1
	aP = *(*float64)(unsafe.Add(a, uint32(g)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aP
	D = int64(*(*uint8)(unsafe.Add(a, uint32(g)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	Fn9900(m, b+320, b+208, b+192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if T != 0 {
		goto k
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto l
	}
k:
	v = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto m
	}
	h = v
n:
	if h == 0 {
		i = v
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
o:
	if i == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[86])))
	if int32(uint32(n)>>16) != i {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + V
	x = n & 65535
	y = x << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ap
	aS = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aS
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	aT = *(*float64)(unsafe.Add(a, uint32(g)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aT
	E = int64(*(*uint8)(unsafe.Add(a, uint32(g)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn9876(m, b+2432, b+128, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
q:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2448
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aN)
	goto h
c:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	Fn9162(m, b+2432, b+272, 265400, 3068736)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
l:
	z = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto r
	}
	j = z
s:
	if j == 0 {
		k = z
		goto t
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = Z
t:
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[87])))
	if int32(uint32(o)>>16) != k {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	A = c + aa
	B = o & 65535
	C = B << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aG
	aV = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aV
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	H = 4638883538052055040
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn9876(m, b+2432, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
m:
	h = base.I32_trunc_sat_f64_u(aR)
	goto n
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9162(m, b+2432, b+176, 264992, 3068808)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
r:
	j = base.I32_trunc_sat_f64_u(aU)
	goto s
e:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn9162(m, b+2432, b+64, 264992, 3068880)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, h, d, n, w, x, y, z, i, j, c, A, ab, ac, ad int32
	var ae, af, ag, ah, ai, o, e, B, f, k, p, aj, ak, al, am, an int32
	var C, ao, ap, l, D, E, aq, F, G, H, I, ar, as, at, au, J int32
	var K, q int32
	var av, aw, L, ax, N, ay, r, az, aA, aB, O float64
	var s, P, aC, aD, aE, aF, t, Q, R, aG, S, aH, aI, aJ, aK, u int64
	var T, U, aL, V, aM, aN, aO, aP, g, W, aQ, aR, X, aS, aT, aU int64
	var aV, v, Y, Z, aW int64
	_ = an
	aa = m.G0
	b = aa - 352
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = h + base.I32_trunc_sat_f64_u(av)
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n < 1 {
		goto e
	}
	w = l1 - l0
	x = 4
	y = d + x
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	z = 0
	i = z
	j = z
j:
	c = i
k:
	A = base.B2i32(-1 < c) & base.B2i32(s == 195)
	if A != 1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab <= c {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
	L = base.F64_convert_i32_u(ac)
	t = 1
l:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	Q = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	ae = Fn10151(m, b+208, b+192)
	a = m.M
	switch ae {
	case 0, 2:
		goto m
	default:
	}
n:
	e = c
	B = 1
o:
	if e-i != w {
		goto a
	}
	if w < 1 {
		q = j
		goto g
	}
	f = i
	k = l0
	p = l0<<1 + h + x
p:
	if s != 195 {
		goto b
	}
	if f < 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= f {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+f+4))))
	r = base.F64_convert_i32_u(ak)
	g = 1
q:
	am = *(*int32)(unsafe.Add(a, _consts[88]))
	if am <= k {
		l = -1
		goto h
	}
	an = 0
	az = *(*float64)(unsafe.Add(a, _consts[89]))
	C = base.I32_trunc_sat_f64_u(az)
	aA = *(*float64)(unsafe.Add(a, _consts[90]))
	if base.F64_eq(aA, float64(0)) != 0 {
		goto r
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+C))))
	l = ao
h:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	D = Fn10151(m, b+80, b+64)
	a = m.M
	if D != 2 {
		F = D
		goto s
	}
	if base.I32_wrap_i64(g) == 2 {
		goto a
	}
	if g&4294967167 != 67 {
		goto a
	}
	if l != 0 {
		goto a
	}
	E = base.I32_trunc_sat_f64_u(r)
	if E == 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+E)))
	F = base.B2i32(aq == 0)
s:
	if F == 0 {
		goto a
	}
t:
	G = 1
	H = k + G
	if l1 != H {
		f = f + G
		k = H
		p = p + 2
		goto p
	}
	q = j
g:
	m.G0 = b + 352
	return q
e:
	q = -1
	goto g
u:
	e = o
	B = 0
	goto o
f:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(c)
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	Fn8876(m, b+336, b+240, b+224)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
		aw = *(*float64)(unsafe.Add(a, uint32(b)+336))
		L = aw
		t = aF
		goto l
	}
c:
	return 0
m:
	if A == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= c {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
	N = base.F64_convert_i32_u(ag)
	u = 1
v:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	T = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	ai = Fn10151(m, b+144, b+128)
	a = m.M
	switch ai {
	case 0, 2:
		goto w
	default:
		goto n
	}
i:
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(c)
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn8876(m, b+336, b+176, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+336))
	N = ax
	u = aK
	goto v
w:
	o = c + 1
	if o < n {
		c = o
		goto k
	}
	goto u
a:
	I = 0
	if B == I {
		J = I
		goto x
	}
	if e < 0 {
		goto d
	}
	if s != 195 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar <= e {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+e)+4)))
	O = base.F64_convert_i32_u(as)
	v = 1
y:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Y = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	aW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	au = Fn10151(m, b+16, b)
	a = m.M
	J = base.B2i32(au&-3 != 0)
x:
	K = e + 1
	if K < n {
		i = K
		j = J + j
		goto j
	}
	goto e
b:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(f)
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	Fn8876(m, b+336, b+112, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = ay
	g = aP
	goto q
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+(k+C)+4))))
	l = ap
	goto h
d:
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(e)
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn8876(m, b+336, b+48, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+336))
	O = aB
	v = aV
	goto y
}
func Fn9917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, t, u, v, w, x, i, j, y, z, A, B int32
	var C, D, E, k, l, F, G, H, f, I, J, K, g, L, N, O int32
	var c, P, Q, n, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var d, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM int64
	var o, p, aN, aO float64
	_, _ = J, N
	q = m.G0
	b = q - 2576
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 31 {
		goto g
	}
	if h != 12 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	Fn8778(m, b+432, b+368)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(n+-1) {
		goto i
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+432))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn8757(m, b+480, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
e:
	m.G0 = b + 2576
	return
a:
	return
k:
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	L = *(*int32)(unsafe.Add(a, _consts[91]))
	N = Fn9991(m, L, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(f))) = 33554836
	I = *(*int32)(unsafe.Add(a, _consts[91]))
	J = Fn9991(m, I, 33554854, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	Fn10157(m, b+448, b+144, 3120, 6361232)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if C == 6 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn9875(m, b+416, b+128, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto e
g:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	Fn8808(m, l0, b+400, b+384)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
c:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	Fn10157(m, b+464, b+336, 3120, 6355112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if v == 6 {
		goto n
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn9875(m, b+416, b+320, b+304, b+288, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	goto j
i:
	if n == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	t = Fn10003(m, b+352)
	a = m.M
	if t == 0 {
		goto d
	}
	goto c
n:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+464))
	i = base.I32_trunc_sat_f64_u(aN)
	j = *(*int32)(unsafe.Add(a, uint32(x+i)))
	if 10033 <= uint32(j) {
		goto l
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[92])))
	m.T0[y].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+416, base.I64_extend_i32_u(i)|8589934592, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
m:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	k = base.I32_trunc_sat_f64_u(aO)
	l = *(*int32)(unsafe.Add(a, uint32(E+k)))
	if 10033 <= uint32(l) {
		goto k
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[92])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+416, base.I64_extend_i32_u(k)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, t, u, v, w, x, i, j, y, z, A, B int32
	var C, D, E, k, l, F, G, H, f, I, J, K, g, L, N, O int32
	var c, P, Q, n, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var d, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM int64
	var o, p, aN, aO float64
	_, _ = J, N
	q = m.G0
	b = q - 2576
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 30 {
		goto g
	}
	if h != 11 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	Fn8778(m, b+432, b+368)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(n+-1) {
		goto i
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+432))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn8871(m, b+480, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
e:
	m.G0 = b + 2576
	return
a:
	return
k:
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	L = *(*int32)(unsafe.Add(a, _consts[91]))
	N = Fn9991(m, L, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(f))) = 33554836
	I = *(*int32)(unsafe.Add(a, _consts[91]))
	J = Fn9991(m, I, 33554854, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	Fn10157(m, b+448, b+144, 45712, 6363248)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if C == 6 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn9875(m, b+416, b+128, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto e
g:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	Fn8811(m, l0, b+400, b+384)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
c:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	Fn10157(m, b+464, b+336, 45712, 6357416)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if v == 6 {
		goto n
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn9875(m, b+416, b+320, b+304, b+288, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	goto j
i:
	if n == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	t = Fn10003(m, b+352)
	a = m.M
	if t == 0 {
		goto d
	}
	goto c
n:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+464))
	i = base.I32_trunc_sat_f64_u(aN)
	j = *(*int32)(unsafe.Add(a, uint32(x+i)))
	if 10033 <= uint32(j) {
		goto l
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	y = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[92])))
	m.T0[y].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+416, base.I64_extend_i32_u(i)|8589934592, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
m:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	k = base.I32_trunc_sat_f64_u(aO)
	l = *(*int32)(unsafe.Add(a, uint32(E+k)))
	if 10033 <= uint32(l) {
		goto k
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[92])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+416, base.I64_extend_i32_u(k)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
	goto f
}
