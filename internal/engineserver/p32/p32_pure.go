package p32

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p31"
	"math"
	"unsafe"
)

func Fn34(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var s, a, t, u, v, d, w, x, y, z, A, B, C, D, E, F int32
	var G int32
	var c, f, H, g, h, I, J, K, L, N, e, O, P, Q, i, j int64
	var k, l, R, S, T, U, n, V, W, X, o, p, q, Y, Z, aa int64
	var ab, ac, ad, ae, r int64
	var af, ag, ah float64
	s = m.G0
	a = s - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(t-(a+432)) < 131073 {
		goto b
	}
	Fn474(m, a+432)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	d = v + l1
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	af = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f
	H = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = H
	Fn2110(m, a+400, a+256, 77880, 1088064)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	I = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = L
	Fn1300(m, a+384, a+240, a+224, a+208)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(a)+392))
	if y != 32 {
		goto c
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = N
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	O = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	Q = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Fn1047(m, a+368, a+128, a+112, a+96)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(a)+376))
	if C != 32 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(l1)
	n = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	ag = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	V = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	X = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = X
	Fn1114(m, a+352, a+16, a)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	G = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if G == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ae
h:
	m.G0 = a + 2480
	return
a:
	return
c:
	i = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	Fn2110(m, a+336, a+192, 31320, 1252224)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	R = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	Fn1300(m, a+368, a+176, a+160, a+144)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
e:
	o = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	Fn2110(m, a+320, a+80, 104296, 1252296)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = ah
	q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = q
	Y = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	ac = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ac
	Fn1300(m, a+352, a+64, a+48, a+32)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
g:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(b, uint32(l0))) = r
	goto h
}
func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, t, u, v, e, R, w, x, S, T, f, g, h int32
	var y, z, A, B, i, d, U, V, W, X, Y, j, k, l, Z, n int32
	var o, p, aa, q, r, s int32
	var ab, ac, C, ad, D, ae, af, ag, ah, ai, E, aj, ak, al, am, c int64
	var F, G, an, ao, H, I, ap, aq, ar, as, J, K, at, au, av, aw int64
	var L, N, ax, ay, az, aA int64
	var aB, aC, aD, aE float64
	O = m.G0
	b = O - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+384)) < 131073 {
		goto e
	}
	Fn474(m, b+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	t = b + 240
	u = 85936
	v = 1
	C = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if C&-129 == 67 {
		goto i
	}
	d = 0
c:
	if d != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4680924464651698176
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = D
	if ad&4294967167 != D {
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	U = Fn2093(m, b+192, b+176)
	a = m.M
	if U != 0 {
		goto l
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4680925014407512064
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = E
	if ai&4294967167 != E {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	V = Fn2093(m, b+128, b+112)
	a = m.M
	if V != 0 {
		goto n
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	F = 4680928862698209280
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn751(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn1999(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 2448
	return
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680925564163325952
	goto a
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto p
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = 4680927763186581504
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	q = b + 96
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto f
	}
	if r&2147483519 == 67 {
		goto f
	}
	aE = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0) != 0 {
		s = q
		goto q
	}
f:
	s = b + 80
q:
	az = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto a
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto r
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	K = 4680926663674953728
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	n = b + 160
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto g
	}
	if o&2147483519 == 67 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0) != 0 {
		p = n
		goto s
	}
g:
	p = b + 144
s:
	av = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto o
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = 4680925564163325952
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	j = b + 224
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto h
	}
	if k&2147483519 == 67 {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0) != 0 {
		l = j
		goto t
	}
h:
	l = b + 208
t:
	ar = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto a
i:
	aB = *(*float64)(unsafe.Add(a, uint32(t)))
	e = base.I32_trunc_sat_f64_u(aB)
	if u == e {
		d = 1
		goto c
	}
	R = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + e
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != v {
		i = R
		goto d
	}
	if C == 195 {
		goto u
	}
	T = Fn2091(m, u, e, v)
	a = m.M
	d = T
	goto c
d:
	d = i
	goto c
u:
	f = x + 4
	g = w + 85940
	h = 0
v:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = base.B2i32(y == z)
	if y != z {
		i = A
		goto d
	}
	B = 1
	if h != 0 {
		f = f + B
		g = g + B
		h = h + -1
		goto v
	}
	i = A
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680926663674953728
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680927763186581504
	goto a
}
func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, u, N, d, O, P, Q, v, w, R, e, f, g int32
	var S, h, i, j, T, k, l, n, U, o, p, q, V, r, s, t int32
	var W, X int32
	var Y, Z, aa, ab, ac, ad float64
	var x, y, ae, af, ag, ah, z, A, ai, aj, ak, al, B, C, am, an int64
	var ao, ap, D, E, aq, ar, as, at, F, G, au, av, aw, ax, c, H int64
	var I, ay, az int64
	J = m.G0
	b = J - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+400)) < 131073 {
		goto d
	}
	Fn474(m, b+400)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u|128 != 195 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = N + base.I32_trunc_sat_f64_u(Y)
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != 1 {
		goto c
	}
	if u != 195 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	v = P
k:
	w = v & 65535
	switch w + -38 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23:
		goto c
	case 22:
		goto m
	case 24:
		goto n
	default:
	}
	switch w + -8232 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	H = 4680951402686578688
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn751(m, b+304, b+64, b+48, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn1999(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 2448
	return
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680949203663323136
	goto a
j:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = Q
	goto k
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto r
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	G = 4680927763186581504
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	r = b + 224
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto e
	}
	if s&2147483519 == 67 {
		goto e
	}
	ad = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0) != 0 {
		t = r
		goto s
	}
e:
	t = b + 208
s:
	aw = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto a
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto t
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	E = 4680926663674953728
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	o = b + 192
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto f
	}
	if p&2147483519 == 67 {
		goto f
	}
	ac = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0) != 0 {
		q = o
		goto u
	}
f:
	q = b + 176
u:
	as = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto v
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = 4680925564163325952
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	k = b + 160
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto g
	}
	if l&2147483519 == 67 {
		goto g
	}
	ab = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0) != 0 {
		n = k
		goto w
	}
g:
	n = b + 144
w:
	ao = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto a
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S == 0 {
		goto x
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	A = 4680950303174950912
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	h = b + 128
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto h
	}
	if i&2147483519 == 67 {
		goto h
	}
	aa = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0) != 0 {
		j = h
		goto y
	}
h:
	j = b + 112
y:
	ak = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		goto q
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	y = 4680949203663323136
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	e = b + 96
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto i
	}
	if f&2147483519 == 67 {
		goto i
	}
	Z = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0) != 0 {
		g = e
		goto z
	}
i:
	g = b + 80
z:
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680950303174950912
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680925564163325952
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680926663674953728
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680927763186581504
	goto a
}
func Fn48(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, ai, aj, ak, j, f, al, am, c, C, q, an, ao, ap, D int32
	var E, F, G, r, aq, s, t, ar, as, at, au, av, aw, h, ax, u int32
	var H, k, I, ay, az, aA, J, aB, K, L, v, l, aC, aD, aE, aF int32
	var n, aG, aH, o, N, O, P, g, aI, Q, aJ, aK, d, aL, i, w int32
	var R, x, aM, aN, aO, y, z, A, aP, aQ, S, T, aR, aS, aT int32
	var p, aU, aV, U, aW, aX, V, e, W, X, aY, aZ, a0, a1, a2, Y int64
	var a3, a4, Z, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, aa, ab int64
	var bg, ac, bh, bi, bj, bk, bl, bm, bn, ad int64
	var ae, bo, bp, bq, af, B, ag, br, bs, bt float64
	ah = m.G0
	b = ah - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+272)) < 131073 {
		goto f
	}
	Fn474(m, b+272)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	Fn2110(m, b+2320, b+176, 101248, 1149696)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ae
	j = base.I32_wrap_i64(U)
	if j != 33 {
		goto h
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	f = b + 208
	al = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(b+160)))
	q = C + base.I32_trunc_sat_f64_u(bo)
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an == al {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ao != 0 {
		goto j
	}
i:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
c:
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	aY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aY
	D = base.I32_wrap_i64(X)
	if D == 33 {
		goto k
	}
	if D != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
g:
	m.G0 = c + 48
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	E = b + 144
	F = 7664
	G = 6
	Y = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if Y&-129 == 67 {
		goto m
	}
	h = 0
d:
	af = base.F64_convert_i32_s(h)
n:
	if base.F64_eq(af, float64(0)) != 0 {
		goto b
	}
	if j != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto b
	}
o:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	Fn2110(m, b+240, b+128, 73488, 1149768)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	H = u + l1
	B = *(*float64)(unsafe.Add(a, uint32(H)+2952))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = B
	ag = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Z != 1 {
		goto p
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(ag, B) != 0 {
		goto e
	}
b:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 2336
	return
a:
	return
h:
	af = base.F64_convert_i32_u(base.B2i32(2 < uint32(j&-5)) & base.B2i32(j&-129 != 67))
	goto n
j:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int64)(unsafe.Add(a, uint32(C+ap)))
	if e == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		Fn1982(m, c+32, e)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto g
k:
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a0
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	bp = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bp))
	goto g
m:
	bq = *(*float64)(unsafe.Add(a, uint32(E)))
	r = base.I32_trunc_sat_f64_u(bq)
	if F == r {
		h = 1
		goto d
	}
	aq = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + r
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if ar != G {
		goto q
	}
	if Y == 195 {
		goto r
	}
	as = Fn2091(m, F, r, G)
	a = m.M
	h = as
	goto d
q:
	h = aq
	goto d
r:
	at = *(*int32)(unsafe.Add(a, uint32(t+4)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	av = *(*int32)(unsafe.Add(a, uint32(t+6)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	h = base.B2i32(at == au) & base.B2i32(av == aw)
	goto d
s:
	Fn2001(m, 42, 72808)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn2110(m, b+2320, b+80, 101312, 1149840)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	br = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	be = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	Fn2110(m, b+2320, b+64, 73696, 1149912)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	J = b + 224
	aB = 2
	K = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[5]))))
	v = K * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(aC) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = l + L
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l)>>4)))) = uint8(aE)
	n = l
u:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(n)
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aH + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aB)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	N = n + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto v
	}
	P = O
w:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	bt = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = u + base.I32_trunc_sat_f64_u(bt)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bf)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bs
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = br
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aI)
	Q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if Q != 0 {
		goto x
	}
	aJ = 0
	aK = m.G0
	d = aK - 32
	m.G0 = d
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[10])))
	w = Fn2071(m, i, i)
	a = m.M
	R = i << 3
	if R == aJ {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+aM, x+101368, R)
y:
	if i < 1 {
		goto z
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 101368
	z = aN
	A = aO
A:
	aa = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if aa&-8796093022208 != -1618481116086272 {
		S = A
		goto B
	}
	aP = Fn2080(m, base.I32_wrap_i64(aa))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aP)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	bg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn2077(m, w, z, d)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aQ
B:
	T = z + 1
	if i != T {
		y = y + 8
		z = T
		A = S
		goto A
	}
z:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	bh = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn1003(m, b+2320, b+48, 1057464, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
C:
	if a9 == 0 {
		goto s
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn727(m, b+2320, b+16, 101312, b, 1149984, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
p:
	I = base.I32_wrap_i64(Z)
	if I&-129 != 67 {
		goto D
	}
	if k&127 == 67 {
		goto E
	}
D:
	if I != k {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ag) == base.I32_trunc_sat_f64_u(B) {
		goto e
	}
	goto b
E:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	ay = Fn2093(m, b+112, b+96)
	a = m.M
	if ay == 0 {
		goto b
	}
	goto e
t:
	aF = Fn2003(m, L, 7)
	a = m.M
	n = aF
	goto u
v:
	P = N
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Q)
	goto C
}
func Fn55(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at int64
	c = m.G0
	a = c - 2656
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(d-(a+608)) < 131073 {
		goto b
	}
	Fn474(m, a+608)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = u
	Fn2110(m, a+592, a+400, 101184, 1217160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	Fn2110(m, a+576, a+384, 101248, 1217232)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = y
	Fn2110(m, a+560, a+368, 101336, 1217304)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	Fn2110(m, a+544, a+352, 89512, 1217376)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = C
	Fn2110(m, a+528, a+336, 103376, 1217448)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
	Fn2110(m, a+512, a+320, 104104, 1217520)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = G
	Fn2110(m, a+496, a+304, 101296, 1217592)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = I
	Fn2110(m, a+480, a+288, 101272, 1217664)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = K
	Fn2110(m, a+464, a+272, 72848, 1217736)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = N
	Fn2110(m, a+448, a+256, 99960, 1217808)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	Fn2110(m, a+432, a+240, 88680, 1217880)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = R
	Fn2110(m, a+416, a+224, 101312, 1217952)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	V = *(*int64)(unsafe.Add(b, uint32(l4)))
	W = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	Y = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = at
	Fn50(m, l0, l1, a+208, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2656
		return
	}
a:
	return
}
func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, b, aP, aQ, aR, aS, aT, aU, A, aV, aW, aX, l, S, aY, T int32
	var U, B, n, aZ, a0, a1, a2, o, a3, a4, p, V, W, X, q, f int32
	var a5, a6, Y, a7, a8, d, a9, i, C, Z, D, ba, bb, bc, E, F int32
	var G, bd, be, aa, ab, bf, ac, bg, ad, ae, H, r, bh, bi, bj, bk int32
	var s, bl, bm, t, af, ag, ah, u, g, bn, bo, ai, bp, bq, e, br int32
	var j, I, aj, J, bs, bt, bu, K, L, N, bv, bw, ak, al, bx, v int32
	var am, an, ao, O, w, by, bz, bA, k, x, ap, bB, aq, bC, P, ar int32
	var as, bD, bE, at, bF int32
	var h, au, y, bG, av, bH, bI, Q, bJ, aw, ax, bK, ay, bL, bM, bN int64
	var bO, az, aA, bP, aB, bQ, bR, bS, bT, bU, bV, bW, aC, aD, aE, aF int64
	var aG, z, aH, aI, bX, bY, bZ int64
	var aJ, aK, aL, aM, aN, R, b0, b1, b2, b3, c float64
	aO = m.G0
	b = aO - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aP-(b+304)) < 131073 {
		goto e
	}
	Fn474(m, b+304)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	if aR != 0 {
		aJ = float64(62376)
		goto j
	}
	aS = Fn976(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aJ = base.F64_convert_i32_u(aS)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aJ
	au = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	bG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	Fn826(m, b+288, b+144, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(av+-1) {
		goto k
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto f
	}
g:
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ac = b + 256
	bg = 2
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[5]))))
	H = ad * 12
	r = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	if uint32(bh) <= uint32(r) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6]))) = r + ae
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	bj = 7
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(r)>>4)))) = uint8(bj)
	s = r
m:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u(s)
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	t = bm + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bg)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	af = s + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto n
	}
	ah = ag
o:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ah
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = u + base.I32_trunc_sat_f64_u(b3)
	bn = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bO)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4679807360837877760
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bo)
	ai = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	if ai != 0 {
		goto p
	}
	bp = 0
	bq = m.G0
	e = bq - 32
	m.G0 = e
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[14])))
	I = Fn2071(m, j, j)
	a = m.M
	aj = j << 3
	if aj == bp {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(J+I)+4))
	base.MemoryCopy(m, J+bs, J+108344, aj)
q:
	if j < 1 {
		goto r
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	K = 108344
	L = bt
	N = bu
s:
	az = *(*int64)(unsafe.Add(a, uint32(N+K)))
	if az&-8796093022208 != -1618481116086272 {
		ak = N
		goto t
	}
	bv = Fn2080(m, base.I32_wrap_i64(az))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bv)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aA
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bP
	Fn2077(m, I, L, e)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bw
t:
	al = L + 1
	if j != al {
		K = K + 8
		L = al
		N = ak
		goto s
	}
r:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(I)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	Fn1003(m, b+192, b+64, 1065024, b+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	v = u
b:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	am = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	an = 72
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[5]))))
	O = am * 12
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	if uint32(by) <= uint32(w) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))) = w + ao
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(w)>>4)))) = uint8(an)
	k = w
v:
	x = v + k
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	bV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	ap = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(ap)))
	aC = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto c
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto x
	}
	aF = aE
y:
	z = aF
h:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bE + k
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	if z == 0 {
		goto z
	}
	aH = z
A:
	*(*int64)(unsafe.Add(a, uint32(at+bD)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(k)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	bX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	Fn677(m, l0, b+16, b)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
f:
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	S = b + 256
	aY = 2
	T = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	B = T * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if uint32(aZ) <= uint32(n) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = n + U
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	a1 = 7
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(n)>>4)))) = uint8(a1)
	o = n
C:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(o)
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	p = a4 + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aY)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(a3)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	V = o + 16
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto D
	}
	X = W
E:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = X
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = q + base.I32_trunc_sat_f64_u(b1)
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bJ)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679808460349505536
	a6 = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a6)
	Y = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	if Y != 0 {
		goto F
	}
	a7 = 0
	a8 = m.G0
	d = a8 - 32
	m.G0 = d
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[16])))
	C = Fn2071(m, i, i)
	a = m.M
	Z = i << 3
	if Z == a7 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+ba, D+108312, Z)
G:
	if i < 1 {
		goto H
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 108312
	F = bb
	G = bc
I:
	aw = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if aw&-8796093022208 != -1618481116086272 {
		aa = G
		goto J
	}
	bd = Fn2080(m, base.I32_wrap_i64(aw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bd)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	bK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bK
	Fn2077(m, C, F, d)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = be
J:
	ab = F + 1
	if i != ab {
		E = E + 8
		F = ab
		G = aa
		goto I
	}
H:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(C)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	bL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	Fn1003(m, b+192, b+96, 1064952, b+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	v = q
	goto b
k:
	if av == 0 {
		goto g
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	A = b + 112
	Q = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if Q != 1 {
		goto K
	}
	aM = *(*float64)(unsafe.Add(a, uint32(A)))
	aN = float64(0)
	l = base.F64_gt(aM, aN) | base.F64_lt(aM, aN)
d:
	if l == 0 {
		goto g
	}
	goto f
K:
	R = *(*float64)(unsafe.Add(a, uint32(A)))
	if Q&-129 == 67 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[0]))
		aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(R))))
		l = base.B2i32(aX != aV)
		goto d
	}
	if Q == 4 {
		l = base.F64_ne(R, float64(0))
		goto d
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto d
B:
	a2 = Fn2003(m, U, 7)
	a = m.M
	o = a2
	goto C
D:
	X = V
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Y)
	v = q
	goto b
l:
	bk = Fn2003(m, ae, 7)
	a = m.M
	s = bk
	goto m
n:
	ah = af
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ai)
	v = u
	goto b
u:
	bA = Fn2003(m, ao, an)
	a = m.M
	k = bA
	goto v
c:
	z = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
w:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	as = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
M:
	z = base.I64_extend_i32_u(as) | -2212217395085312
	goto h
x:
	aF = 9221120237041090560
	goto y
i:
	bB = 0
	aq = Fn1981(m, bB, 4)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aq + bC
	aG = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(c, float64(0))
	if uint64(aG) < 4294967296 {
		goto N
	}
	ar = 2
O:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ar
	as = aq
	goto M
N:
	ar = 1
	goto O
z:
	aH = -2243003720663040
	goto A
}
func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, B, i, f, C, D, E, F, g, G, H, I, J int32
	var K, L, d int32
	var c, j, k, l, N, O, P, Q, n, o, R, S, T, U, V, W int64
	var X, Y, Z, aa, p, q, ab, ac, ad, ae, r, s, af, ag, ah, ai int64
	var aj, ak, al, am, t, e, an, ao, ap int64
	var aq, ar, as, u, v, w, x, h float64
	y = m.G0
	b = y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+384)) < 131073 {
		goto e
	}
	Fn474(m, b+384)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	i = B + l1
	aq = *(*float64)(unsafe.Add(a, uint32(i)+248))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(i)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aq
	if j != 9 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto b
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ar) == 0) != 0 {
		goto b
	}
	if f|128 == 195 {
		goto b
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Fn660(m, l0, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn897(m, b+336, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn836(m, b+352, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(t+-1) {
		goto k
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto f
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
l:
	m.G0 = b + 2432
	return
a:
	return
h:
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn2110(m, b+336, b+224, 46184, 1253088)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g < 6 {
		goto c
	}
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(as) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	q = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	Fn660(m, b+320, b+208, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
m:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn897(m, b+304, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn1300(m, b+352, b+144, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
b:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto i
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	goto m
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680751841326137344
	goto l
k:
	if t == 0 {
		goto g
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	if e != 1 {
		goto n
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	x = float64(0)
	d = base.F64_gt(w, x) | base.F64_lt(w, x)
d:
	if d == 0 {
		goto g
	}
	goto f
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)))
	if e&-129 == 67 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(h))))
		d = base.B2i32(L != J)
		goto d
	}
	if e == 4 {
		d = base.F64_ne(h, float64(0))
		goto d
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(h) != 0)
	goto d
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, b, bX, bY, at, au, bZ, av, aw, X, j, b0, b1, b2, b3, k int32
	var b4, b5, l, ax, ay, az, aA, b6, aB, aC, Y, n, b7, b8, b9, ca int32
	var o, cb, cc, p, aD, aE, aF, aG, cd, aH, aI, Z, q, ce, cf, cg int32
	var ch, r, ci, cj, s, aJ, aK, aL, aM, ck, aN, aO, aa, t, cl, cm int32
	var cn, co, u, cp, cq, v, aP, aQ, aR, aS, cr, aT, aU, ab, w, cs int32
	var ct, cu, cv, x, cw, cx, y, aV, aW, aX, aY, cy, aZ, a0, ac, z int32
	var cz, cA, cB, cC, A, cD, cE, B, a1, a2, a3, C, d, cF, a4, a5 int32
	var a6, cG, cH, e, cI, g, ad, a7, ae, cJ, cK, cL, af, ag, ah, cM int32
	var cN, a8, a9, cO, ba, cP, bb, bc, ai, D, cQ, cR, cS, cT, E, cU int32
	var cV, F, bd, be, bf, bg, cW, bh, bi, aj, G, cX, cY, cZ, c0, H int32
	var c1, c2, I, bj, bk, bl, bm, c3, bn, bo, ak, J, c4, c5, c6, c7 int32
	var K, c8, c9, L, bp, bq, br, bs, da, bt, bu, al, N, db, dc, dd int32
	var de, O, df, dg, P, bv, bw, bx, by, dh, bz, bA, am, Q, di, dj int32
	var dk, dl, R, dm, dn, S, bB, bC, bD, do, bE, bF, an, T, dp, dq int32
	var dr, ds, U, dt, du, V, bG, bH, bI, c, dv, dw, dx, dy, bJ, dz int32
	var dA, f, dB, h, ao, bK, ap, dC, dD, dE, aq, ar, as, dF, dG, bL int32
	var bM, dH int32
	var W, dI, dJ, dK, dL, dM, dN, dO, dP, bN, bO, dQ, bP, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, i, bQ, bR, d0, bS, d1, d2, d3 int64
	var d4, d5, d6, bT, d7, d8, d9, ea, eb, bU, bV, ec, ed, ee, ef, eg float64
	var eh float64
	bW = m.G0
	b = bW - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bX-(b+128)) < 131073 {
		goto b
	}
	Fn474(m, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	d4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = b + 96
	bZ = 2
	av = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[5]))))
	X = av * 12
	j = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	b0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	if uint32(b0) <= uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = j + aw
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(j)>>4)))) = uint8(b2)
	k = j
d:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(k)
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = b5 + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bZ)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	ax = k + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto e
	}
	az = ay
f:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = az
	dL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aA = b + 96
	b6 = 2
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[5]))))
	Y = aB * 12
	n = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	if uint32(b7) <= uint32(n) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))) = n + aC
	b8 = *(*int32)(unsafe.Add(a, _consts[8]))
	b9 = 7
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(n)>>4)))) = uint8(b9)
	o = n
h:
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_convert_i32_u(o)
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	p = cc + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	aD = o + 16
	aE = 2147483647
	if uint32(aD) < uint32(aE) {
		goto i
	}
	aF = aE
j:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aF
	dM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aG = b + 96
	cd = 2
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[5]))))
	Z = aH * 12
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	if uint32(ce) <= uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6]))) = q + aI
	cf = *(*int32)(unsafe.Add(a, _consts[8]))
	cg = 7
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(q)>>4)))) = uint8(cg)
	r = q
l:
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_convert_i32_u(r)
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	s = cj + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cd)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	aJ = r + 16
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	aL = aK
n:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aL
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aM = b + 96
	ck = 2
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[5]))))
	aa = aN * 12
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	if uint32(cl) <= uint32(t) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6]))) = t + aO
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = 7
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(t)>>4)))) = uint8(cn)
	u = t
p:
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_convert_i32_u(u)
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	v = cq + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(ck)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	aP = u + 16
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto q
	}
	aR = aQ
r:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aR
	ea = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aS = b + 96
	cr = 2
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[5]))))
	ab = aT * 12
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	if uint32(cs) <= uint32(w) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6]))) = w + aU
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	cu = 7
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(w)>>4)))) = uint8(cu)
	x = w
t:
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_convert_i32_u(x)
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	y = cx + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(cr)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aV = x + 16
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto u
	}
	aX = aW
v:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aX
	eb = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aY = b + 112
	cy = 3
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[5]))))
	ac = aZ * 12
	z = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	if uint32(cz) <= uint32(z) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6]))) = z + a0
	cA = *(*int32)(unsafe.Add(a, _consts[8]))
	cB = 7
	*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(z)>>4)))) = uint8(cB)
	A = z
x:
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_convert_i32_u(A)
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	B = cE + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(cy)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cD)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	a1 = A + 16
	a2 = 2147483647
	if uint32(a1) < uint32(a2) {
		goto y
	}
	a3 = a2
z:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a3
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = C + base.I32_trunc_sat_f64_u(bU)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(dO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dN)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(dP)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = d9
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ea
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = eb
	cF = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cF)
	a4 = at | base.I32_trunc_sat_f64_u(bT)
	if a4 != 0 {
		goto A
	}
	bV = float64(0)
B:
	if a4 != 0 {
		goto C
	}
	a5 = -61
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	if a6 != 0 {
		goto E
	}
	cG = 0
	cH = m.G0
	e = cH - 32
	m.G0 = e
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[22])))
	ad = Fn2071(m, g, g)
	a = m.M
	a7 = g << 3
	if a7 == cG {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(ae+ad)+4))
	base.MemoryCopy(m, ae+cJ, ae+100408, a7)
F:
	if g < 1 {
		goto G
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	af = 100408
	ag = cK
	ah = cL
H:
	bN = *(*int64)(unsafe.Add(a, uint32(ah+af)))
	if bN&-8796093022208 != -1618481116086272 {
		a8 = ah
		goto I
	}
	cM = Fn2080(m, base.I32_wrap_i64(bN))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(cM)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bO
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dQ
	Fn2077(m, ad, ag, e)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = cN
I:
	a9 = ag + 1
	if g != a9 {
		af = af + 8
		ag = a9
		ah = a8
		goto H
	}
G:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(ad)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	dR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dT
	Fn1003(m, b+96, b+48, 1057248, b+32)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
J:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ba = b + 96
	cP = 2
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[5]))))
	ai = bb * 12
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	if uint32(cQ) <= uint32(D) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6]))) = D + bc
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	cS = 7
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(D)>>4)))) = uint8(cS)
	E = D
L:
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_convert_i32_u(E)
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	F = cV + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(cP)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(cU)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	bd = E + 16
	be = 2147483647
	if uint32(bd) < uint32(be) {
		goto M
	}
	bf = be
N:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bf
	ec = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bg = b + 96
	cW = 2
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[5]))))
	aj = bh * 12
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	if uint32(cX) <= uint32(G) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6]))) = G + bi
	cY = *(*int32)(unsafe.Add(a, _consts[8]))
	cZ = 7
	*(*uint8)(unsafe.Add(a, uint32(cY+int32(uint32(G)>>4)))) = uint8(cZ)
	H = G
P:
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_convert_i32_u(H)
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = c2 + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(cW)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(c1)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	bj = H + 16
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto Q
	}
	bl = bk
R:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bl
	ed = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bm = b + 96
	c3 = 2
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[5]))))
	ak = bn * 12
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	if uint32(c4) <= uint32(J) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6]))) = J + bo
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	c6 = 7
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(J)>>4)))) = uint8(c6)
	K = J
T:
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_convert_i32_u(K)
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = c9 + K
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(c3)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(c8)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 65536
	bp = K + 16
	bq = 2147483647
	if uint32(bp) < uint32(bq) {
		goto U
	}
	br = bq
V:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = br
	ee = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bs = b + 96
	da = 2
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[5]))))
	al = bt * 12
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	if uint32(db) <= uint32(N) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6]))) = N + bu
	dc = *(*int32)(unsafe.Add(a, _consts[8]))
	dd = 7
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(N)>>4)))) = uint8(dd)
	O = N
X:
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_convert_i32_u(O)
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	P = dg + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(da)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(df)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	bv = O + 16
	bw = 2147483647
	if uint32(bv) < uint32(bw) {
		goto Y
	}
	bx = bw
Z:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bx
	ef = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	by = b + 96
	dh = 2
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[5]))))
	am = bz * 12
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	di = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	if uint32(di) <= uint32(Q) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6]))) = Q + bA
	dj = *(*int32)(unsafe.Add(a, _consts[8]))
	dk = 7
	*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(Q)>>4)))) = uint8(dk)
	R = Q
ab:
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(by))) = base.F64_convert_i32_u(R)
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	S = dn + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(dh)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(dm)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bB = R + 16
	bC = 2147483647
	if uint32(bB) < uint32(bC) {
		goto ac
	}
	bD = bC
ad:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bD
	eg = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	do = 24
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[5]))))
	an = bE * 12
	T = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	dp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	if uint32(dp) <= uint32(T) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6]))) = T + bF
	dq = *(*int32)(unsafe.Add(a, _consts[8]))
	dr = 7
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(T)>>4)))) = uint8(dr)
	U = T
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(U)
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	V = du + U
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(do)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(dt)
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65536
	bG = U + 16
	bH = 2147483647
	if uint32(bG) < uint32(bH) {
		goto ag
	}
	bI = bH
ah:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bI
	eh = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = C + base.I32_trunc_sat_f64_u(eh)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = d4
	dv = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(dv)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d5
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dI)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = d6
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(dJ)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	dw = 513
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(dw)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = d7
	dx = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(dx)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = d8
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(dL)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(dM)
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(dU)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(dW)
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(dX)
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(dY)
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(dZ)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bU
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = ec
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = ed
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = ee
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = ef
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = eg
	dy = 17
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dy)
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	if bJ != 0 {
		goto ai
	}
	dz = 0
	dA = m.G0
	f = dA - 32
	m.G0 = f
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[21])))
	ao = Fn2071(m, h, h)
	a = m.M
	bK = h << 3
	if bK == dz {
		goto aj
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+dC, ap+100544, bK)
aj:
	if h < 1 {
		goto ak
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = 100544
	ar = dD
	as = dE
al:
	bQ = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if bQ&-8796093022208 != -1618481116086272 {
		bL = as
		goto am
	}
	dF = Fn2080(m, base.I32_wrap_i64(bQ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(dF)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bR
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bR
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = d0
	Fn2077(m, ao, ar, f)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = dG
am:
	bM = ar + 1
	if h != bM {
		aq = aq + 8
		ar = bM
		as = bL
		goto al
	}
ak:
	m.G0 = f + 32
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(ao)
	d1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn1003(m, b+96, b+16, 1057320, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
an:
	m.G0 = b + 2176
	return
a:
	return
c:
	b3 = Fn2003(m, aw, 7)
	a = m.M
	k = b3
	goto d
e:
	az = ax
	goto f
g:
	ca = Fn2003(m, aC, 7)
	a = m.M
	o = ca
	goto h
i:
	aF = aD
	goto j
k:
	ch = Fn2003(m, aI, 7)
	a = m.M
	r = ch
	goto l
m:
	aL = aJ
	goto n
o:
	co = Fn2003(m, aO, 7)
	a = m.M
	u = co
	goto p
q:
	aR = aP
	goto r
s:
	cv = Fn2003(m, aU, 7)
	a = m.M
	x = cv
	goto t
u:
	aX = aV
	goto v
w:
	cC = Fn2003(m, a0, 7)
	a = m.M
	A = cC
	goto x
y:
	a3 = a1
	goto z
A:
	bV = bT
	goto B
C:
	a5 = at
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(a6)
	goto J
K:
	cT = Fn2003(m, bc, 7)
	a = m.M
	E = cT
	goto L
M:
	bf = bd
	goto N
O:
	c0 = Fn2003(m, bi, 7)
	a = m.M
	H = c0
	goto P
Q:
	bl = bj
	goto R
S:
	c7 = Fn2003(m, bo, 7)
	a = m.M
	K = c7
	goto T
U:
	br = bp
	goto V
W:
	de = Fn2003(m, bu, 7)
	a = m.M
	O = de
	goto X
Y:
	bx = bv
	goto Z
aa:
	dl = Fn2003(m, bA, 7)
	a = m.M
	R = dl
	goto ab
ac:
	bD = bB
	goto ad
ae:
	ds = Fn2003(m, bF, 7)
	a = m.M
	U = ds
	goto af
ag:
	bI = bG
	goto ah
ai:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bJ)
	goto an
}
func Fn185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, c, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H int32
	var d, e, I, J, f, K, L, g, h, i, N, O, j, P, Q, R int64
	var S, k, T, l, n, o, U, V, p, W, X, Y, Z, aa, ab, q int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al float64
	r = m.G0
	b = r - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+320)) < 131073 {
		goto c
	}
	Fn474(m, b+320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	c = u + l1
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn2110(m, b+272, b+160, 75168, 1073952)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if J != 1 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto e
	}
d:
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn2110(m, b+272, b+144, 75168, 1074024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if L != 1 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(af, float64(-1)) != 0 {
		goto b
	}
e:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	if g == 0 {
		goto f
	}
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	Fn727(m, b+272, b+128, 75168, b+112, 1074096, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ah
	if j == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn727(m, b+192, b+96, 75184, b+80, 1074168, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn2110(m, b+192, b+64, 73776, 1074240)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if A != 0 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto b
	}
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ak = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	if l == 0 {
		goto h
	}
	n = 4679807360837877760
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn727(m, b+192, b+48, 73776, b+32, 1074312, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	al = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = al
	if p == 0 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn727(m, b+192, b+16, 4392, b, 1074384, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
k:
	m.G0 = b + 2368
	return
a:
	return
i:
	Fn2001(m, 42, 72808)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2001(m, 42, 72808)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2001(m, 42, 72808)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2001(m, 42, 72808)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto k
}
func Fn258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, b, ao, ap, k, C, D, e, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, E, F, G, t, l, aI int32
	var aJ, aK, i, n, H, aL, I, aM, u, J, K, aN, aO, L, aP, aQ int32
	var aR, aS, N, O, v, o, aT, aU, aV, aW, p, aX, aY, q, P, Q int32
	var R, h, aZ, a0, a1, S, a2, a3, f, a4, j, w, T, x, a5, a6 int32
	var a7, y, z, A, a8, a9, U, V, ba int32
	var W, X, Y, bb, bc, bd, be, Z, aa, ab, ac, ad, ae, af, r, ag int64
	var g, ah, ai, aj, bf, c, bg, bh, bi, bj, B, ak, al, bk, am, bl int64
	var bm, bn int64
	var s, d, bo float64
	an = m.G0
	b = an - 2480
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+400)) < 131073 {
		goto c
	}
	Fn474(m, b+400)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	C = k + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2384)))
	X = base.I64_extend_i32_u(D)
	Y = X & 255
	s = *(*float64)(unsafe.Add(a, uint32(C)+2376))
	if X&127 != 67 {
		goto g
	}
	e = base.I32_trunc_sat_f64_u(s)
	aq = *(*int32)(unsafe.Add(a, _consts[25]))
	if aq != e {
		goto h
	}
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ar
h:
	as = *(*int32)(unsafe.Add(a, _consts[27]))
	if as != e {
		goto i
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = at
i:
	au = *(*int32)(unsafe.Add(a, _consts[29]))
	if au != e {
		goto j
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = av
j:
	aw = *(*int32)(unsafe.Add(a, _consts[31]))
	if aw != e {
		goto k
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ax
k:
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
	if ay != e {
		goto l
	}
	az = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = az
l:
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	if aA != e {
		goto m
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aB
m:
	aC = *(*int32)(unsafe.Add(a, _consts[37]))
	if aC != e {
		goto n
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = aD
n:
	aE = *(*int32)(unsafe.Add(a, _consts[39]))
	if aE != e {
		goto o
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = aF
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = s
p:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	aG = Fn2105(m, b+208, b+192)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != -1 {
		goto d
	}
q:
	E = 72
	F = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	t = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(aI) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = l + G
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(l)>>4)))) = uint8(E)
	i = l
s:
	n = k + i
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	Z = 4644196378237468672
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	H = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(H)))
	ab = *(*int64)(unsafe.Add(a, uint32(H)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto b
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	ad = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ad) {
		goto u
	}
	ae = ad
v:
	r = ae
e:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aO + i
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	if r == 0 {
		goto w
	}
	ag = r
x:
	*(*int64)(unsafe.Add(a, uint32(L+aN)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	ah = 4644196378237468672
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(i)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	bf = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	Fn240(m, b+384, b+128, b+112, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	bg = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	Fn751(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	Fn1999(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aS = 3
	N = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[5]))))
	v = N * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(aT) <= uint32(o) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = o + O
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = 7
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(o)>>4)))) = uint8(aV)
	p = o
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aY + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aS)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aX)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	P = p + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto A
	}
	R = Q
B:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	bo = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = k + base.I32_trunc_sat_f64_u(bo)
	aZ = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aZ)
	a0 = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(a0)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = B
	a1 = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a1)
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if S != 0 {
		goto C
	}
	a2 = 0
	a3 = m.G0
	f = a3 - 32
	m.G0 = f
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
	w = Fn2071(m, j, j)
	a = m.M
	T = j << 3
	if T == a2 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+a5, x+99824, T)
D:
	if j < 1 {
		goto E
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 99824
	z = a6
	A = a7
F:
	ak = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ak&-8796093022208 != -1618481116086272 {
		U = A
		goto G
	}
	a8 = Fn2080(m, base.I32_wrap_i64(ak))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(a8)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = al
	bk = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = bk
	Fn2077(m, w, z, f)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = a9
G:
	V = z + 1
	if j != V {
		y = y + 8
		z = V
		A = U
		goto F
	}
E:
	m.G0 = f + 32
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(w)
	bl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn1003(m, b+2464, b+176, 1056744, b+160)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
H:
	m.G0 = b + 2480
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = s
	if D&255 != 1 {
		goto p
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto q
	}
	goto d
r:
	aK = Fn2003(m, G, E)
	a = m.M
	i = aK
	goto s
b:
	r = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
I:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
J:
	r = base.I64_extend_i32_u(K) | -2212217395085312
	goto e
u:
	ae = 9221120237041090560
	goto v
f:
	aL = 0
	I = Fn1981(m, aL, 4)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	u = I + aM
	af = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(d, float64(0))
	if uint64(af) < 4294967296 {
		goto K
	}
	J = 2
L:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	K = I
	goto J
K:
	J = 1
	goto L
w:
	ag = -2243003720663040
	goto x
y:
	aW = Fn2003(m, O, 7)
	a = m.M
	p = aW
	goto z
A:
	R = P
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(S)
	goto H
}
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, q, e, U, V, W, X, Y, Z, k, l, n, r int32
	var s, t, o, h, aa, ab, ac, g, i, u, ad, v, ae, p, w, x int32
	var af, ag, y, ah, ai, aj int32
	var z, ak, al, am, A, B, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, C, D, E, F, G, H, I, j, J, f int64
	var K, L, N, aD, c, aE, aF, aG, aH int64
	var aI, O, aJ, P, Q, aK, d float64
	R = m.G0
	b = R - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+512)) < 131073 {
		goto c
	}
	Fn474(m, b+512)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	e = q + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2496)))
	aI = *(*float64)(unsafe.Add(a, uint32(e)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	Fn2110(m, b+448, b+256, 99960, 1138896)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	Fn318(m, b+496, l1, b+240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	O = *(*float64)(unsafe.Add(a, uint32(e)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	if A != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto h
	}
g:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2704)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aJ
	if B != 1 {
		goto i
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	P = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Q = base.F64_add(P, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = Q
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2704)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(e)+2696)) = Q
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn92(m, b+464, b+208, b+192, P)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto k
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	k = b + 176
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto d
	}
	if l&2147483519 == 67 {
		goto d
	}
	aK = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aK) != 0) != 0 {
		n = k
		goto l
	}
d:
	n = b + 160
l:
	az = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
m:
	m.G0 = b + 2560
	return
a:
	return
h:
	r = 72
	s = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[5]))))
	o = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(aa) <= uint32(h) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = h + t
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(h)>>4)))) = uint8(r)
	g = h
o:
	i = q + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	C = 4645814859353554944
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	u = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(u)))
	E = *(*int64)(unsafe.Add(a, uint32(u)+8))
	F = E + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	G = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(G) {
		goto q
	}
	H = G
r:
	j = H
e:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ag + g
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	if j == 0 {
		goto s
	}
	J = j
t:
	*(*int64)(unsafe.Add(a, uint32(y+af)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	K = 4645814859353554944
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(g)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn240(m, b+480, b+128, b+112, b+96, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn751(m, b+336, b+64, b+48, b+32, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	Fn1999(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	Fn749(m, b+272, b+224)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
k:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto m
n:
	ac = Fn2003(m, t, r)
	a = m.M
	g = ac
	goto o
b:
	j = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
p:
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
u:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
v:
	j = base.I64_extend_i32_u(x) | -2212217395085312
	goto e
q:
	H = 9221120237041090560
	goto r
f:
	ad = 0
	v = Fn1981(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	p = v + ae
	I = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(I) < 4294967296 {
		goto w
	}
	w = 2
x:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	x = v
	goto v
w:
	w = 1
	goto x
s:
	J = -2243003720663040
	goto t
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x int32
	var c, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, d int64
	var ar float64
	e = m.G0
	b = e - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+416)) < 131073 {
		goto b
	}
	Fn474(m, b+416)
	a = m.M
	g = m.ExcPending
	if g != 0 {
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
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	Fn2110(m, b+320, b+304, 101184, 1149120)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if i != 7 {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto c
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	Fn2110(m, b+400, b+288, 101184, 1149192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	Fn2110(m, b+384, b+272, 101256, 1149264)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l != 1 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	Fn2110(m, b+352, b+256, 101184, 1149336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	Fn2110(m, b+336, b+240, 101256, 1149408)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn52(m, b+320, l1, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2464
	return
a:
	return
f:
	Fn2001(m, 42, 72808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn727(m, b+320, b+144, 101248, b+128, 1149480, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	Fn727(m, b+368, b+112, 101336, b+96, 1149552, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn2110(m, b+352, b+80, 101312, 1149624)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn48(m, b+320, l1, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn306(m, b+320, l1, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn727(m, b+336, b+16, 101312, b, 1216944, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, x, y, n, h, ah, ai, aj, ak, c, al, z, am int32
	var A, an, B, ao, C, D, o, i, ap, aq, ar, as, j, at, au, k int32
	var E, F, G, p, f, av, aw, H, ax, ay, d, az, g, q, I, r int32
	var aA, aB, aC, s, t, u, aD, aE, J, K, aF, L, aG, N, aH, O int32
	var P, aI, aJ, aK, aL, aM, Q, aN, R, aO, v, aP, aQ, aR int32
	var e, S, T, aS, U, aT, aU, aV, V, aW, aX, w, aY, l, W, X int64
	var Y, aZ, a0, a1, a2, a3, Z, a4, a5, aa, a6, a7, ab, ac, a8, a9 int64
	var ad, ba, bb float64
	ae = m.G0
	b = ae - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+352)) < 131073 {
		goto d
	}
	Fn474(m, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	x = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	n = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(ah) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = h + y
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = 37
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(aj)
	c = h
g:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al+c))) = 0
	z = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	A = am + c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(z)
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an+c)+4)) = 1
	B = b + 336
	ao = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[5]))))
	o = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(ap) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = i + D
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = 7
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(i)>>4)))) = uint8(ar)
	j = i
i:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(j)
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	k = au + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(ao)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	E = j + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto j
	}
	G = F
k:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+336))
	f = p + base.I32_trunc_sat_f64_u(ad)
	av = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4679791417919275008
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679790868163461120
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aw)
	H = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	if H != 0 {
		goto l
	}
	ax = 0
	ay = m.G0
	d = ay - 32
	m.G0 = d
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[46])))
	q = Fn2071(m, g, g)
	a = m.M
	I = g << 3
	if I == ax {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+aA, r+73600, I)
m:
	if g < 1 {
		goto n
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 73600
	t = aB
	u = aC
o:
	S = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if S&-8796093022208 != -1618481116086272 {
		J = u
		goto p
	}
	aD = Fn2080(m, base.I32_wrap_i64(S))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aD)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn2077(m, q, t, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aE
p:
	K = t + 1
	if g != K {
		s = s + 8
		t = K
		u = J
		goto o
	}
n:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(q)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	Fn1003(m, b+240, b+160, 1052712, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
q:
	L = p + c
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(L)+8)) = ad
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto b
	}
	aG = 0
	N = *(*int32)(unsafe.Add(a, _consts[43]))
	if N == aG {
		goto b
	}
	if uint32(c) < uint32(N) {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, _consts[45]))
	O = int32(uint32(c) >> 5)
	P = aH + O&134217472 + O&224
	aW = *(*int64)(unsafe.Add(a, uint32(P)))
	aX = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aX^-1) == 0 {
		goto b
	}
r:
	aI = *(*int32)(unsafe.Add(a, _consts[44]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>9)))) = uint8(aJ)
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	if w == 0 {
		goto e
	}
	if w != 7 {
		goto s
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto e
	}
s:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	W = 4679764479884394496
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	X = 4679799114500669440
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn695(m, b+320, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[47]))
	Q = Fn1981(m, aL, 6)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Q + aN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 23
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(Q)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn1312(m, b+288, b+96, b+80, b+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if v < 6 {
		goto c
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bb) == 0) != 0 {
		goto c
	}
	if v|128 == 195 {
		goto c
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	aa = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn660(m, b+272, b+48, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = 4679795266209972224
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn897(m, l0, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
f:
	ak = Fn2003(m, y, 37)
	a = m.M
	c = ak
	goto g
h:
	as = Fn2003(m, D, 7)
	a = m.M
	j = as
	goto i
j:
	G = E
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(H)
	goto q
e:
	Fn2001(m, 42, 73624)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	goto t
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aE, b, aF, aG, f, F, G, w, n, aH, aI, aJ, aK, c, aL, o int32
	var H, I, aM, J, aN, K, L, aO, g, aP, N, aQ, O, P, aR, aS int32
	var aT, Q, aU, R, S, aV, aW, aX, h, p, aY, aZ, a0, a1, T, a2 int32
	var U, V, a3, W, X, x, q, a4, a5, a6, a7, r, a8, a9, s, Y int32
	var Z, aa, j, ba, bb, ab, bc, bd, e, be, k, y, ac, z, bf, bg int32
	var bh, A, B, C, bi, bj, ad, ae, bk, af, ag, ah, D, t, bl, bm int32
	var bn, l, u, ai, bo, aj, bp, E, ak, al, bq, br, am, bs, bt, bu int32
	var bv, an, bw int32
	var i, ao, ap, bx, by, aq, bz, bA, ar, bB, bC, bD, bE, as, at, bF int64
	var au, bG, bH, bI, bJ, bK, av, aw, ax, ay, az, v, aA, aB, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, aC, bZ, b0, aD, b1, d, b2 float64
	aE = m.G0
	b = aE - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+256)) < 131073 {
		goto e
	}
	Fn474(m, b+256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	w = F * 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(aH) <= uint32(n) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = n + G
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = 37
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(n)>>4)))) = uint8(aJ)
	c = n
j:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aL+c))) = l1
	o = c + 32
	H = 0
k:
	I = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aM + o
	*(*uint8)(unsafe.Add(a, uint32(J+-16))) = uint8(I)
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(J+-24))) = ao
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aN + o
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(K+-8))) = ao
	L = H + 2
	if 2 != L {
		o = o + 32
		H = L
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aO+c)+4)) = 2
	g = f + c
	bX = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bX
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ap)
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto b
	}
	aP = 0
	N = *(*int32)(unsafe.Add(a, _consts[43]))
	if N == aP {
		goto b
	}
	if uint32(c) < uint32(N) {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[45]))
	O = int32(uint32(c) >> 5)
	P = aQ + O&134217472 + O&224
	bx = *(*int64)(unsafe.Add(a, uint32(P)))
	by = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(by^-1) == 0 {
		goto b
	}
l:
	aR = *(*int32)(unsafe.Add(a, _consts[44]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(c)>>9)))) = uint8(aS)
b:
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aq)
	bY = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bY
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto c
	}
	aT = 0
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	if Q == aT {
		goto c
	}
	if uint32(c) < uint32(Q) {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, _consts[45]))
	R = int32(uint32(c) >> 5)
	S = aU + R&134217472 + R&224
	bz = *(*int64)(unsafe.Add(a, uint32(S)))
	bA = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bA^-1) == 0 {
		goto c
	}
m:
	aV = *(*int32)(unsafe.Add(a, _consts[44]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(c)>>9)))) = uint8(aW)
c:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	h = f + aX
	aC = *(*float64)(unsafe.Add(a, uint32(h)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aC
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(p)
	if p == 0 {
		goto f
	}
	if p != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto f
	}
n:
	bZ = *(*float64)(unsafe.Add(a, uint32(h)+216))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(h)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = bZ
	if ar != 1 {
		goto o
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
p:
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+224)) = uint8(aZ)
	aD = base.F64_add(b0, float64(1))
	*(*float64)(unsafe.Add(a, uint32(h)+216)) = aD
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[47]))
	T = Fn1981(m, a0, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = T + a2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(U))) = a1 + 371
	V = b + 224
	a3 = 2
	W = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[5]))))
	x = W * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(a4) <= uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = q + X
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(q)>>4)))) = uint8(a6)
	r = q
r:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(r)
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = a9 + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a3)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(a8)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	Y = r + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto s
	}
	aa = Z
t:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aa
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	j = f + base.I32_trunc_sat_f64_u(b1)
	ba = 1537
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ba)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = aD
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bb)
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	if ab != 0 {
		goto u
	}
	bc = 0
	bd = m.G0
	e = bd - 32
	m.G0 = e
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[49])))
	y = Fn2071(m, k, k)
	a = m.M
	ac = k << 3
	if ac == bc {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(z+y)+4))
	base.MemoryCopy(m, z+bf, z+107392, ac)
v:
	if k < 1 {
		goto w
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	A = 107392
	B = bg
	C = bh
x:
	as = *(*int64)(unsafe.Add(a, uint32(C+A)))
	if as&-8796093022208 != -1618481116086272 {
		ad = C
		goto y
	}
	bi = Fn2080(m, base.I32_wrap_i64(as))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bi)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	bF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bF
	Fn2077(m, y, B, e)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bj
y:
	ae = B + 1
	if k != ae {
		A = A + 8
		B = ae
		C = ad
		goto x
	}
w:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(y)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	bG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	Fn1003(m, b+2304, b+128, 1064160, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
z:
	if p != 72 {
		goto A
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ag = 72
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[5]))))
	D = af * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	if uint32(bl) <= uint32(t) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))) = t + ah
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(t)>>4)))) = uint8(ag)
	l = t
C:
	u = f + l
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	ai = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(ai)))
	av = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto d
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	ax = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ax) {
		goto E
	}
	ay = ax
F:
	v = ay
g:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	am = br + l
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	if v == 0 {
		goto G
	}
	aA = v
H:
	*(*int64)(unsafe.Add(a, uint32(am+bq)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(l)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	bL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn669(m, b+2304, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
I:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	an = f + bv
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(an)+224)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	b2 = *(*float64)(unsafe.Add(a, uint32(an)+216))
	*(*float64)(unsafe.Add(a, uint32(l0))) = b2
	m.G0 = b + 2320
	return
a:
	return
i:
	aK = Fn2003(m, G, 37)
	a = m.M
	c = aK
	goto j
f:
	Fn2001(m, 42, 73624)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	Fn749(m, b+192, b+144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto p
q:
	a7 = Fn2003(m, X, 7)
	a = m.M
	r = a7
	goto r
s:
	aa = Y
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ab)
	goto z
A:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	Fn2110(m, b+208, b+96, 108584, 1270224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	Fn1300(m, b+2304, b+80, b+64, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto I
B:
	bn = Fn2003(m, ah, ag)
	a = m.M
	l = bn
	goto C
d:
	v = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
J:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	al = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
K:
	v = base.I64_extend_i32_u(al) | -2212217395085312
	goto g
E:
	ay = 9221120237041090560
	goto F
h:
	bo = 0
	aj = Fn1981(m, bo, 4)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aj + bp
	az = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(d, float64(0))
	if uint64(az) < 4294967296 {
		goto L
	}
	ak = 2
M:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ak
	al = aj
	goto K
L:
	ak = 1
	goto M
G:
	aA = -2243003720663040
	goto H
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, b, aE, aF, z, aG, A, aH, B, aI, C, D, E, s, j, aJ int32
	var aK, aL, g, k, F, aM, G, aN, t, H, I, aO, aP, J, K, aQ int32
	var L, aR, u, N, O, aS, P, aT, aU, Q, R, S, v, l, aV, aW int32
	var aX, h, n, T, aY, U, aZ, w, V, W, a0, a1, X, Y, a2, Z int32
	var a3, x, aa, ab, a4, ac, a5, a6, a7, a8 int32
	var i, y, a9, ba, ad, ae, af, ag, ah, o, ai, bb, bc, aj, ak, al int64
	var am, an, p, ao, ap, bd, be, bf, bg, bh, bi, bj, bk, bl, aq, ar int64
	var as, at, au, q, av, bm, bn, aw, ax, ay, az, aA, r, aB, aC, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, c, d, e, f float64
	aD = m.G0
	b = aD - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aE-(b+336)) < 131073 {
		goto f
	}
	Fn474(m, b+336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == i {
		goto g
	}
	if y != 7 {
		goto q
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto g
	}
q:
	z = 0
	aG = *(*int32)(unsafe.Add(a, _consts[47]))
	A = Fn1981(m, z, 6)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	B = A + aH
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B))) = aG + 394
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	switch base.I32_wrap_i64(y) + -72 {
	case 0:
		goto r
	default:
	case 9:
		goto s
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn2110(m, b+304, b+64, 108656, 1270440)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn1307(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
h:
	m.G0 = b + 2384
	return
a:
	return
g:
	Fn2001(m, 42, 73624)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	R = 72
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[5]))))
	v = Q * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(aV) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = l + S
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(l)>>4)))) = uint8(R)
	h = l
u:
	n = aU + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bk = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	T = b + 256
	e = *(*float64)(unsafe.Add(a, uint32(T)))
	aq = *(*int64)(unsafe.Add(a, uint32(T)+8))
	ar = aq + -1
	if 3 < uint64(ar) {
		goto b
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto v
	}
	as = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(as) {
		goto w
	}
	at = as
x:
	q = at
i:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = a1 + h
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	if q == 0 {
		goto y
	}
	av = q
z:
	*(*int64)(unsafe.Add(a, uint32(X+a0)+16)) = av
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	Y = b + 240
	f = *(*float64)(unsafe.Add(a, uint32(Y)))
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto c
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	ay = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ay) {
		goto B
	}
	az = ay
C:
	r = az
j:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = a4 + h
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	if r == 0 {
		goto D
	}
	aB = r
E:
	*(*int64)(unsafe.Add(a, uint32(ac+8)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(h)
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	bu = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	Fn1243(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
r:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[5]))))
	s = C * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(aJ) <= uint32(j) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = j + E
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(j)>>4)))) = uint8(D)
	g = j
G:
	k = aI + g
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	F = b + 160
	c = *(*float64)(unsafe.Add(a, uint32(F)))
	ad = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	af = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(af) {
		goto I
	}
	ag = af
J:
	o = ag
k:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aP + g
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	if o == 0 {
		goto K
	}
	ai = o
L:
	*(*int64)(unsafe.Add(a, uint32(J+aO)+16)) = ai
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	K = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(K)))
	aj = *(*int64)(unsafe.Add(a, uint32(K)+8))
	ak = aj + -1
	if 3 < uint64(ak) {
		goto e
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto M
	}
	al = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(al) {
		goto N
	}
	am = al
O:
	p = am
l:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aS + g
	*(*int32)(unsafe.Add(a, uint32(P))) = 2
	if p == 0 {
		goto P
	}
	ao = p
Q:
	*(*int64)(unsafe.Add(a, uint32(P+8)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(g)
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	bj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	Fn771(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
F:
	aL = Fn2003(m, E, D)
	a = m.M
	g = aL
	goto G
d:
	o = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto k
H:
	if base.F64_ge(c, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto d
	}
R:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
S:
	o = base.I64_extend_i32_u(I) | -2212217395085312
	goto k
I:
	ag = 9221120237041090560
	goto J
m:
	aM = 0
	G = Fn1981(m, aM, 4)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	t = G + aN
	ah = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(c, float64(0))
	if uint64(ah) < 4294967296 {
		goto T
	}
	H = 2
U:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	I = G
	goto S
T:
	H = 1
	goto U
K:
	ai = -2243003720663040
	goto L
e:
	p = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
M:
	if base.F64_ge(d, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
V:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
W:
	p = base.I64_extend_i32_u(O) | -2212217395085312
	goto l
N:
	am = 9221120237041090560
	goto O
n:
	aQ = 0
	L = Fn1981(m, aQ, 4)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	u = L + aR
	an = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(d, float64(0))
	if uint64(an) < 4294967296 {
		goto X
	}
	N = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	O = L
	goto W
X:
	N = 1
	goto Y
P:
	ao = -2243003720663040
	goto Q
t:
	aX = Fn2003(m, S, R)
	a = m.M
	h = aX
	goto u
b:
	q = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
v:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
Z:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aa:
	q = base.I64_extend_i32_u(W) | -2212217395085312
	goto i
w:
	at = 9221120237041090560
	goto x
o:
	aY = 0
	U = Fn1981(m, aY, 4)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	w = U + aZ
	au = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(e, float64(0))
	if uint64(au) < 4294967296 {
		goto ab
	}
	V = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = V
	W = U
	goto aa
ab:
	V = 1
	goto ac
y:
	av = -2243003720663040
	goto z
c:
	r = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
A:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
ad:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ae:
	r = base.I64_extend_i32_u(ab) | -2212217395085312
	goto j
B:
	az = 9221120237041090560
	goto C
p:
	a2 = 0
	Z = Fn1981(m, a2, 4)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Z + a3
	aA = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(f, float64(0))
	if uint64(aA) < 4294967296 {
		goto af
	}
	aa = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aa
	ab = Z
	goto ae
af:
	aa = 1
	goto ag
D:
	aB = -2243003720663040
	goto E
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, c, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H int32
	var d, e, I, J, f, K, L, g, h, i, N, O, j, P, Q, R int64
	var S, k, T, l, n, o, U, V, p, W, X, Y, Z, aa, ab, q int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al float64
	r = m.G0
	b = r - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+320)) < 131073 {
		goto c
	}
	Fn474(m, b+320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	c = u + l1
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn2110(m, b+272, b+160, 75168, 1074456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if J != 1 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto e
	}
d:
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn2110(m, b+272, b+144, 75168, 1074528)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if L != 1 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(af, float64(-1)) != 0 {
		goto b
	}
e:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	if g == 0 {
		goto f
	}
	h = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	Fn727(m, b+272, b+128, 75168, b+112, 1074600, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ah
	if j == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn727(m, b+192, b+96, 75184, b+80, 1074672, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn2110(m, b+192, b+64, 73776, 1074744)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if A != 0 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto b
	}
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ak = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	if l == 0 {
		goto h
	}
	n = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn727(m, b+192, b+48, 73776, b+32, 1074816, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	al = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = al
	if p == 0 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn727(m, b+192, b+16, 73824, b, 1074888, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
k:
	m.G0 = b + 2368
	return
a:
	return
i:
	Fn2001(m, 42, 72808)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2001(m, 42, 72808)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2001(m, 42, 72808)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2001(m, 42, 72808)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto k
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, o, p, K, e, L, N, q, i, r, O, d, P int32
	var Q, f, R, j, k, l int32
	var s, t, u, S, T, U, V, v, W, X, Y, Z, aa, w, ab, ac int64
	var ad, ae, x, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var y, z, A, n, g, ar, B, C, as, D, c, E, F, G, h, at float64
	_ = P
	H = m.G0
	b = H - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+192)) < 131073 {
		goto f
	}
	Fn474(m, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u != 1 {
		goto i
	}
	e = base.B2i32(t == 1) & base.F64_eq(y, z)
g:
	if e != 0 {
		goto j
	}
	c = base.F64_convert_i32_u(e)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	E = float64(0)
	if base.F64_gt(c, E)|base.F64_lt(c, E) != 0 {
		goto k
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if w != 1 {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(F, F) != 0 {
		goto c
	}
	h = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto h
	}
	if k&2147483519 == 67 {
		goto h
	}
	at = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != 0) != 0 {
		l = j
		goto n
	}
h:
	l = b
n:
	an = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
o:
	m.G0 = b + 2240
	return
a:
	return
i:
	o = base.I32_wrap_i64(t)
	p = base.I32_wrap_i64(u)
	if p&-129 != 67 {
		goto p
	}
	if o&-129 == 67 {
		S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
		U = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
		K = Fn2093(m, b+144, b+128)
		a = m.M
		e = K
		goto g
	}
p:
	if p != o {
		c = float64(0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(z))
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = float64(0)
	g = base.F64_convert_i32_u(base.B2i32(v != 1) | base.F64_ne(A, n))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	if base.F64_gt(g, n)|base.F64_lt(g, n) != 0 {
		c = g
		goto b
	}
	if v == 1 {
		B = A
		goto q
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn782(m, b+160, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+160))
	B = ar
q:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Y == 1 {
		q = l4
		goto r
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn782(m, b+160, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = b + 160
r:
	C = float64(1)
	as = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_eq(base.F64_div(float64(1), B), base.F64_div(C, as)) != 0 {
		goto s
	}
	D = float64(0)
t:
	c = D
	goto b
s:
	D = C
	goto t
c:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if x != 1 {
		goto u
	}
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = base.F64_ne(G, G)
e:
	h = base.F64_convert_i32_u(f)
	goto d
l:
	i = base.I32_wrap_i64(w)
	r = i & -129
	if r != 67 {
		goto v
	}
	if r == 67 {
		goto w
	}
v:
	if i != i {
		goto c
	}
	h = float64(0)
	goto d
w:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	O = Fn2093(m, b+80, b+64)
	a = m.M
	if O == 0 {
		goto c
	}
	h = float64(0)
	goto d
u:
	d = base.I32_wrap_i64(x)
	P = base.B2i32(d&-129 != 67)
	if d&-129 != 67 {
		goto x
	}
	if d&-129 == 67 {
		af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
		Q = Fn2093(m, b+48, b+32)
		a = m.M
		f = base.B2i32(Q == 0)
		goto e
	}
x:
	if d != d {
		f = 1
		goto e
	}
	f = 0
	goto e
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto o
}
func Fn424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var H, b, I, J, K, h, i, f, e, L, N, O, P, c, Q, j int32
	var R, k, S, l, T, n, U, o, p, V, W, X, q, r, Y, Z int32
	var aa, ab, ac, ad, ae, af, s, ag, t, ah, ai, aj int32
	var d, u, ak, al, am, an, v, w, ao, ap, aq, ar, as, at, x, au int64
	var av, y, z, A, aw, ax, ay, az, g, aA, B, aB, aC, aD, aE, aF int64
	var C int64
	var aG, D, E, F, G, aH float64
	H = m.G0
	b = H - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+256)) < 131073 {
		goto e
	}
	Fn474(m, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[5]))))
	f = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	if uint32(L) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))) = e + i
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = 37
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(e)>>4)))) = uint8(O)
	c = e
h:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q+c))) = l2
	j = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	k = R + c + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(j)
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S+c)+4)) = 1
	l = K + c
	aG = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = aG
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto d
	}
	T = 0
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	if n == T {
		goto d
	}
	if uint32(c) < uint32(n) {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[45]))
	o = int32(uint32(c) >> 5)
	p = U + o&134217472 + o&224
	ak = *(*int64)(unsafe.Add(a, uint32(p)))
	al = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ak&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(al^-1) == 0 {
		goto d
	}
i:
	V = *(*int32)(unsafe.Add(a, _consts[44]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(c)>>9)))) = uint8(W)
d:
	am = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn2110(m, b+240, b+144, 100816, 1224144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l5)))
	v = *(*int64)(unsafe.Add(a, uint32(b)+248))
	E = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_ne(D, E) != 0 {
		goto b
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == 0 {
		goto k
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
l:
	m.G0 = b + 2304
	return
a:
	return
g:
	P = Fn2003(m, i, 37)
	a = m.M
	c = P
	goto h
f:
	Fn2001(m, 42, 73624)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn2110(m, b+176, b+96, 89512, 1224216)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	F = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = F
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn2110(m, b+176, b+80, 89536, 1224288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+176))
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l5))) = G
	switch base.I32_wrap_i64(y) {
	case 0:
		goto m
	default:
	case 7:
		goto n
	}
o:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn727(m, b+208, b+64, 73776, b+48, 1224360, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	if base.I32_wrap_i64(x) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto c
	}
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn2110(m, b+176, b+32, 89480, 1224432)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	aA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	if g == 0 {
		goto f
	}
	if g != 7 {
		goto r
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto f
	}
r:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[47]))
	s = Fn1981(m, ae, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + ag
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 301
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(s)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Fn1324(m, b+176, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
j:
	q = base.I32_wrap_i64(v)
	r = base.I32_wrap_i64(w)
	if r&-129 != 67 {
		goto s
	}
	if q&-129 == 67 {
		goto t
	}
s:
	if r != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(E) {
		goto b
	}
	goto c
t:
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Y = Fn2093(m, b+128, b+112)
	a = m.M
	if Y != 0 {
		goto c
	}
	goto b
n:
	if base.I32_trunc_sat_f64_u(G) == 0 {
		goto p
	}
	goto o
m:
	Fn2001(m, 42, 72808)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto l
}
func Fn442(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	var Q, R, S, T, U, V, W, X, Y, A, g, Z, u, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, h, k, ak, al, am, an, ao, b, d int64
	var i, j, ap, B, C, D, aq, E, l, F, G, ar, as, at, au, e int64
	var av, aw, ax, ay, H, az, aA, aB int64
	var aC, aD, aE, aF, I, aG, aH, aI, aJ, J, aK, aL, aM, aN, v, w int32
	var K, aO, aP, aQ, o, c, L, aR, f, aS, x, aT, aU, aV, n, M int32
	var N, a, aW, aX, aY, aZ, p, a0, a1, a2, a3, q int32
	var a4, y, O, a5, z, a6, P, a7, a8, r, s, a9, ba, t float64
	Q = base.I64_reinterpret_f64(l0)
	aC = base.I32_wrap_i64(int64(uint64(Q) >> 52))
	aD = aC & 2047
	if aD != 0 {
		S = Q
		I = aD
		goto f
	}
	R = base.I64_reinterpret_f64(base.F64_mul(l0, float64(9.223372036854776e+18)))
	aE = base.I32_wrap_i64(int64(uint64(R)>>52)) & 2047
	if aE != 0 {
		goto g
	}
	aF = 2048
h:
	S = R
	I = aF
f:
	T = base.I64_reinterpret_f64(l1)
	aG = base.I32_wrap_i64(int64(uint64(T) >> 52))
	aH = aG & 2047
	if aH != 0 {
		V = T
		J = aH
		goto i
	}
	U = base.I64_reinterpret_f64(base.F64_mul(l1, float64(9.223372036854776e+18)))
	aI = base.I32_wrap_i64(int64(uint64(U)>>52)) & 2047
	if aI != 0 {
		goto j
	}
	aJ = 2048
k:
	V = U
	J = aJ
i:
	W = base.I64_reinterpret_f64(l2)
	aK = base.I32_wrap_i64(int64(uint64(W) >> 52))
	aL = aK & 2047
	if aL != 0 {
		v = aL
		Y = W
		goto l
	}
	X = base.I64_reinterpret_f64(base.F64_mul(l2, float64(9.223372036854776e+18)))
	aM = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if aM != 0 {
		goto m
	}
	aN = 2048
n:
	v = aN
	Y = X
l:
	if 2046 < I {
		goto o
	}
	if J < 2047 {
		goto p
	}
o:
	return base.F64_add(base.F64_mul(l0, l1), l2)
g:
	aF = aE + -63
	goto h
j:
	aJ = aI + -63
	goto k
m:
	aN = aM + -63
	goto n
p:
	w = v + -1076
	if v < 2047 {
		goto q
	}
	if w == 971 {
		goto r
	}
	a4 = base.F64_add(base.F64_mul(l0, l1), l2)
s:
	return a4
q:
	K = 2048
	aO = aC & K
	aP = aG & K
	aQ = aK & K
	A = 1
	g = Y<<(uint(A)%64)&9007199254740990 | 9007199254740992
	Z = V << (uint(A) % 64)
	u = 32
	aa = 2097151
	ab = 2097152
	ac = int64(uint64(Z)>>(uint(u)%64))&aa | ab
	ad = S << (uint(A) % 64)
	ae = 4294967294
	af = ad & ae
	ag = Z & ae
	ah = int64(uint64(ad)>>(uint(u)%64))&aa | ab
	ai = ac*af + ag*ah
	aj = ai << (uint(u) % 64)
	h = aj + ag*af
	k = int64(uint64(ai)>>(uint(u)%64)) + ac*ah + base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(aj)))
	o = I + J + -2152
	c = w - o
	if c < 1 {
		goto t
	}
	if 63 < uint32(c) {
		goto u
	}
	b = g << (uint(base.I64_extend_i32_u(c)) % 64)
	f = o
	d = h
	i = int64(uint64(g) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
	j = k
a:
	aS = aP ^ aO
	if aS != aQ {
		goto v
	}
	ap = b + d
	F = i + j + base.I64_extend_i32_u(base.B2i32(uint64(ap) < uint64(b)))
	aT = aQ
	G = ap
w:
	ar = base.I64_clz(F)
	aU = base.I32_wrap_i64(ar) + -1
	as = base.I64_extend_i32_u(aU)
	e = F<<(uint(as)%64) | int64(uint64(G)>>(uint(65-ar)%64)) | base.I64_extend_i32_u(base.B2i32(G<<(uint(as)%64) != 0))
	n = aT
	M = f + 64
	N = aU
e:
	if n != 0 {
		goto x
	}
	av = e
y:
	y = base.F64_convert_i64_s(av)
	a = M - N
	if -1085 < a {
		s = y
		goto d
	}
	if a != -1085 {
		goto z
	}
	if n != 0 {
		goto A
	}
	O = float64(9.223372036854776e+18)
B:
	if base.F64_eq(O, y) != 0 {
		goto C
	}
	if e&2047 == 0 {
		s = y
		goto d
	}
	aw = 1
	ax = e&aw | int64(uint64(e)>>(uint(aw)%64)) | 4611686018427387904
	if n != 0 {
		goto D
	}
	ay = ax
E:
	a5 = base.F64_convert_i64_s(ay)
	z = base.F64_sub(base.F64_add(a5, a5), O)
	a6 = base.F64_mul(z, float64(1.8928834978668395e-270))
	P = base.F64_add(base.F64_mul(base.F64_mul(a6, a6), base.F64_sub(z, z)), z)
	if a < 1024 {
		goto F
	}
	a7 = base.F64_mul(P, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto G
	}
	r = a7
	p = a + -1023
b:
	return base.F64_mul(r, base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023)<<52))
r:
	a4 = l2
	goto s
t:
	if w != o {
		goto H
	}
	b = g
	f = w
	d = h
	i = 0
	j = k
	goto a
u:
	L = v + -1140
	aR = c + -64
	if aR == 0 {
		b = 0
		f = L
		d = h
		i = g
		j = k
		goto a
	}
	if !(uint32(c) <= 127) {
		ak = 0
		b = ak
		f = L
		d = 1
		i = g
		j = ak
		goto a
	}
	al = 0
	am = base.I64_extend_i32_u(128 - c)
	an = base.I64_extend_i32_u(aR)
	b = al
	f = L
	d = k<<(uint(am)%64) | int64(uint64(h)>>(uint(an)%64)) | base.I64_extend_i32_u(base.B2i32(h<<(uint(am)%64) != al))
	i = g
	j = int64(uint64(k) >> (uint(an) % 64))
	goto a
H:
	if !(4294967233 <= uint32(c)) {
		b = 1
		f = o
		d = h
		i = 0
		j = k
		goto a
	}
	ao = 0
	b = int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-c))%64)) | base.I64_extend_i32_u(base.B2i32(g<<(uint(base.I64_extend_i32_u(c+64))%64) != ao))
	f = o
	d = h
	i = ao
	j = k
	goto a
I:
	if l == 0 {
		goto J
	}
	at = base.I64_clz(l)
	if at != 0 {
		goto K
	}
	au = 1
	e = int64(uint64(l)>>(uint(au)%64)) | l&au
	n = x
	M = f
	N = -1
	goto e
v:
	B = d - b
	C = j - i - base.I64_extend_i32_u(base.B2i32(uint64(d) < uint64(b)))
	if C <= -1 {
		goto L
	}
	E = C
	x = aS
	l = B
M:
	if E == 0 {
		goto I
	}
	F = E
	aT = x
	G = l
	goto w
L:
	D = 0
	if B != D {
		goto N
	}
	aq = D
O:
	E = aq - C
	x = base.B2i32(aO == aP)
	l = D - B
	goto M
N:
	aq = -1
	goto O
K:
	aV = base.I32_wrap_i64(at) + -1
	e = l << (uint(base.I64_extend_i32_u(aV)) % 64)
	n = x
	M = f
	N = aV
	goto e
J:
	return base.F64_add(base.F64_mul(l0, l1), l2)
x:
	av = 0 - e
	goto y
d:
	if a < 1024 {
		goto P
	}
	a9 = base.F64_mul(s, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto Q
	}
	t = a9
	q = a + -1023
c:
	return base.F64_mul(t, base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52))
z:
	H = 0
	if e&1023 == H {
		goto R
	}
	az = 1024
S:
	aA = az | e&-1024
	if n != 0 {
		goto T
	}
	aB = aA
U:
	s = base.F64_convert_i64_s(aB)
	goto d
C:
	return base.F64_mul(base.F64_promote_f32(base.F32_demote_f64(base.F64_mul(y, float64(1.2744734909236908e-57)))), float64(1.8928834978668395e-270))
A:
	O = float64(-9.223372036854776e+18)
	goto B
D:
	ay = 0 - ax
	goto E
F:
	if -1023 < a {
		r = P
		p = a
		goto b
	}
	a8 = base.F64_mul(P, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto V
	}
	r = a8
	p = a + 969
	goto b
G:
	aW = 3069
	if uint32(a) < uint32(aW) {
		goto W
	}
	aX = aW
X:
	r = base.F64_mul(a7, float64(8.98846567431158e+307))
	p = aX + -2046
	goto b
W:
	aX = a
	goto X
V:
	aY = -2960
	if uint32(aY) < uint32(a) {
		goto Y
	}
	aZ = aY
Z:
	r = base.F64_mul(a8, float64(2.004168360008973e-292))
	p = aZ + 1938
	goto b
Y:
	aZ = a
	goto Z
R:
	az = H
	goto S
T:
	aB = H - aA
	goto U
P:
	if -1023 < a {
		t = s
		q = a
		goto c
	}
	ba = base.F64_mul(s, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto aa
	}
	t = ba
	q = a + 969
	goto c
Q:
	a0 = 3069
	if uint32(a) < uint32(a0) {
		goto ab
	}
	a1 = a0
ac:
	t = base.F64_mul(a9, float64(8.98846567431158e+307))
	q = a1 + -2046
	goto c
ab:
	a1 = a
	goto ac
aa:
	a2 = -2960
	if uint32(a2) < uint32(a) {
		goto ad
	}
	a3 = a2
ae:
	t = base.F64_mul(ba, float64(2.004168360008973e-292))
	q = a3 + 1938
	goto c
ad:
	a3 = a
	goto ae
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, d, x, y, z, c, A, B, C, D int32
	var E, F, G, H, I, J, g, K, h, L, N, O int32
	var i, P, Q, R, S, T, U, V, W, X, Y, j, Z, aa, e, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, k, l int64
	var n, o, p, q, f, an, ao, ap float64
	_ = E
	r = m.G0
	b = r - 4352
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+256)) < 131073 {
		goto c
	}
	Fn474(m, b+256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if i != 5 {
		goto j
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn630(m, b+240, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn801(m, b+2304, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4352
	return
a:
	return
j:
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn488(m, b+2304, b+192, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(j+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn656(m, b+2304, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	E = base.B2i32(33030144 <= uint32(b+2304))
	if 33030144 <= uint32(b+2304) {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+2304)) < 131073 {
		goto g
	}
	Fn474(m, b+2304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, _consts[52])) = an
	*(*int64)(unsafe.Add(a, _consts[53])) = 6
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 33030144 <= uint32(b+2304) {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+2304)) < 131073 {
		goto h
	}
	Fn474(m, b+2304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	g = J + base.I32_trunc_sat_f64_u(ao)
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[54])) = K
	if i == 195 {
		goto l
	}
	h = 5
m:
	*(*int32)(unsafe.Add(a, _consts[55])) = h
	*(*float64)(unsafe.Add(a, _consts[56])) = base.F64_convert_i32_u(g + 4)
	ap = *(*float64)(unsafe.Add(a, _consts[57]))
	if 33030144 <= uint32(b+2304) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+2304)) < 131073 {
		goto i
	}
	Fn474(m, b+2304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(ap), int32(2))
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn482(m, b+2304, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn630(m, b+224, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn801(m, b+2304, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn486(m, b+2304, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
k:
	if j == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	d = b + 160
	e = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if e != 1 {
		goto n
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	q = float64(0)
	c = base.F64_gt(p, q) | base.F64_lt(p, q)
b:
	if c == 0 {
		goto f
	}
	goto e
n:
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	if e&-129 == 67 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		z = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(f))))
		c = base.B2i32(z != x)
		goto b
	}
	if e == 4 {
		c = base.F64_ne(f, float64(0))
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(f) != 0)
	goto b
l:
	h = 4
	goto m
}
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, T, U, u, v, o, h, V, W, X, Y, f, Z int32
	var w, i, x, aa, ab, ac, y, e, ad, ae, c, z, p, af, ag, ah int32
	var A, B, C, D, q, ai, r, s, aj, ak, g, al, am, an, ao, E int32
	var ap, F, aq, G, ar, as int32
	var j, at, au, av, aw, ax, ay, az, aA, aB, aC, H, d, I, J, aD int64
	var aE, aF, aG, aH, K, aI, aJ, aK, aL, L, k, aM, aN, aO, aP, aQ int64
	var l, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, N, n, a1, a2, a3 int64
	var a4, a5, a6, a7 int64
	var a8, a9, ba, O, P, t float64
	_ = ab
	Q = m.G0
	b = Q - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+560)) < 131073 {
		goto d
	}
	Fn474(m, b+560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	o = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(V) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = h + v
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(h)>>4)))) = uint8(X)
	f = h
g:
	Z = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	i = w + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	x = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	base.MemoryFill(m, w+x, int32(0), int32(32))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(U+f))) = aa
	at = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	ab = 8
	au = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = au
	av = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	Fn656(m, b+512, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y != 33 {
		goto h
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	e = b + 432
	ad = 0
	ae = m.G0
	c = ae - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(b+256)))
	p = z + base.I32_trunc_sat_f64_u(a8)
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if af == ad {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ag != 0 {
		goto j
	}
i:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
b:
	J = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	A = base.I32_wrap_i64(J)
	if A == 33 {
		goto k
	}
	if A != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
e:
	m.G0 = c + 48
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	B = b + 240
	C = 69528
	D = 8
	K = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if K&-129 == 67 {
		goto m
	}
	g = 0
c:
	P = base.F64_convert_i32_s(g)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = P
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	Fn1307(m, b+480, b+224, b+208, b+192, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	t = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = t
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	Fn1300(m, b+384, b+160, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn1186(m, b+448, b+112, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn1091(m, b+464, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = 0
	ap = *(*int32)(unsafe.Add(a, _consts[62]))
	F = Fn1981(m, E, 6)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	G = F + aq
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 35
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(F)
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = t
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	Fn582(m, b+336, b+64, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn1186(m, b+304, b+16, b)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2608
		return
	}
a:
	return
f:
	Y = Fn2003(m, v, 72)
	a = m.M
	f = Y
	goto g
h:
	if y == 6 {
		goto o
	}
	O = float64(0)
p:
	P = O
	goto n
j:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = *(*int64)(unsafe.Add(a, uint32(z+ah)))
	if d == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn1982(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto e
k:
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a9))
	goto e
m:
	ba = *(*float64)(unsafe.Add(a, uint32(B)))
	q = base.I32_trunc_sat_f64_u(ba)
	if C == q {
		g = 1
		goto c
	}
	ai = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + q
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if aj != D {
		goto q
	}
	if K == 195 {
		goto r
	}
	ak = Fn2091(m, C, q, D)
	a = m.M
	g = ak
	goto c
q:
	g = ai
	goto c
r:
	aI = *(*int64)(unsafe.Add(a, uint32(s+4)))
	aJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	aK = *(*int64)(unsafe.Add(a, uint32(s+4)))
	aL = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	g = base.B2i32(aI == aJ) & base.B2i32(aK == aL)
	goto c
o:
	O = float64(1)
	goto p
}
func Fn505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, y, z, l, i, ag, ah, ai, aj, d, ak int32
	var A, al, B, am, C, n, an, D, ao, E, F, ap, aq, g, ar, as int32
	var c, G, o, at, au, av, H, I, J, K, p, aw, q, r, ax, ay int32
	var h, az, s, aA, aB, aC, j, aD, t, aE, aF, aG, L, aH, N, aI int32
	var aJ, aK, e, aL int32
	var k, O, aM, aN, aO, aP, P, f, Q, R, aQ, aR, aS, aT, aU, S int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, T, a3, a4, u, a5, a6, a7, a8 int64
	var U, a9, ba, bb, bc, bd, v, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq int64
	var br, bs, bt, bu, V, W, w, X, Y, Z, aa, x, bv, bw float64
	ab = m.G0
	b = ab - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+336)) < 131073 {
		goto f
	}
	Fn474(m, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[5]))))
	l = y * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if uint32(ag) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = i + z
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = 37
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(i)>>4)))) = uint8(ai)
	d = i
l:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+d))) = ae
	A = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	B = al + d + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(A)
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am+d)+4)) = 1
	C = af + d
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = br
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(O)
	n = base.I32_wrap_i64(O)
	if uint32(n) < 3 {
		goto g
	}
	an = 0
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	if D == an {
		goto h
	}
	if uint32(d) < uint32(D) {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, _consts[45]))
	E = int32(uint32(d) >> 5)
	F = ao + E&134217472 + E&224
	aM = *(*int64)(unsafe.Add(a, uint32(F)))
	aN = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aN^-1) == 0 {
		goto h
	}
m:
	ap = *(*int32)(unsafe.Add(a, _consts[44]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>9)))) = uint8(aq)
h:
	if n != 33 {
		goto g
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	g = b + 272
	ar = 0
	as = m.G0
	c = as - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b+224)))
	o = G + base.I32_trunc_sat_f64_u(bs)
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at == ar {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if au != 0 {
		goto o
	}
n:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
c:
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	H = base.I32_wrap_i64(R)
	if H == 33 {
		goto p
	}
	if H != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
i:
	m.G0 = c + 48
	aT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	I = b + 208
	J = 69528
	K = 8
	S = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if S&-129 == 67 {
		goto r
	}
	h = 0
d:
	if h != 0 {
		goto s
	}
	V = float64(1)
t:
	w = V
u:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = w
	if base.F64_eq(w, float64(0)) != 0 {
		goto v
	}
	e = l1
b:
	bp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	m.G0 = b + 2384
	return
a:
	return
k:
	aj = Fn2003(m, z, 37)
	a = m.M
	d = aj
	goto l
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	if n != 6 {
		goto w
	}
	W = float64(0)
x:
	w = W
	goto u
o:
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(G+av)))
	if f == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn1982(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto i
p:
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aS
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	bt = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bt))
	goto i
r:
	bu = *(*float64)(unsafe.Add(a, uint32(I)))
	p = base.I32_trunc_sat_f64_u(bu)
	if J == p {
		h = 1
		goto d
	}
	aw = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + p
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if ax != K {
		goto y
	}
	if S == 195 {
		goto z
	}
	ay = Fn2091(m, J, p, K)
	a = m.M
	h = ay
	goto d
y:
	h = aw
	goto d
z:
	aV = *(*int64)(unsafe.Add(a, uint32(r+4)))
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	aX = *(*int64)(unsafe.Add(a, uint32(r+4)))
	aY = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	h = base.B2i32(aV == aW) & base.B2i32(aX == aY)
	goto d
s:
	V = float64(0)
	goto t
w:
	W = float64(1)
	goto x
j:
	Fn2001(m, 42, 69928)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aZ = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	Fn1304(m, b+256, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(T+-1) {
		goto A
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+256))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		e = l1
		goto b
	}
B:
	a5 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	Fn1298(m, b+304, b+144, b+128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = b + 304
	aE = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aE != 0 {
		e = t
		goto b
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		e = t
		goto b
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[62]))
	L = Fn1981(m, aF, 6)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + aH
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 39
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	a9 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn1305(m, b+240, b+112, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	be = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	if v == 0 {
		goto j
	}
	if v != 7 {
		goto C
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(bw) == 0 {
		goto j
	}
C:
	bf = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	Fn1298(m, b+288, b+64, b+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	Fn1305(m, b+240, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = t
	goto b
A:
	if base.B2i32(T == 0) != 0 {
		e = l1
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	s = b + 160
	u = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if u != 1 {
		goto D
	}
	Z = *(*float64)(unsafe.Add(a, uint32(s)))
	aa = float64(0)
	j = base.F64_gt(Z, aa) | base.F64_lt(Z, aa)
e:
	if j != 0 {
		goto B
	}
	e = l1
	goto b
D:
	x = *(*float64)(unsafe.Add(a, uint32(s)))
	if u&-129 == 67 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[0]))
		aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(x))))
		j = base.B2i32(aC != aA)
		goto e
	}
	if u == 4 {
		j = base.F64_ne(x, float64(0))
		goto e
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto e
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, q, Y, Z, aa, ab, ac, e, ad, r, ae, j, af, ag, ah int32
	var f, s, ai, t, aj, u, v, ak, w, x, k, g, al, am, an, ao int32
	var h, ap, aq, i, y, z, A, ar, as, at, au, av, B, aw, ax, C int32
	var ay, l, D, E, az, aA, aB, aC int32
	var F, G, d, aD, aE, aF, aG, H, aH, aI, n, I, aJ, aK, aL, aM int64
	var aN, aO, J, K, L, N, aP, aQ, aR, aS, aT, aU, O, P, Q, R int64
	var S, o, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, T, U, V, W, p, a3, c float64
	_ = az
	X = m.G0
	b = X - 4368
	m.G0 = b
	q = 33030144
	if uint32(q) <= uint32(b+256) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+256)) < 131073 {
		goto e
	}
	Fn474(m, b+256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(q) <= uint32(b+2320) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+2320)) < 131073 {
		goto f
	}
	Fn474(m, b+2320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	ac = *(*int32)(unsafe.Add(a, _consts[68]))
	e = base.I32_trunc_sat_f64_u(a1)
	if uint32(ac) <= uint32(e) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[69]))
	d = *(*int64)(unsafe.Add(a, uint32(ad+e<<3)))
	if d == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(d) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
h:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
g:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae != 0 {
		goto b
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(H+-1) {
		goto p
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto i
	}
j:
	v = b + 2320
	ak = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	k = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	if uint32(al) <= uint32(g) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))) = g + x
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = 7
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(an)
	h = g
r:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(h)
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aq + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ak)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ap)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	y = h + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto s
	}
	A = z
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	I = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a3
	if base.I32_wrap_i64(I) != 0 {
		goto k
	}
	Fn2001(m, 42, 69368)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	if d&4398046511104 != 0 {
		r = b + 2304
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto h
b:
	m.G0 = b + 4368
	return
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn659(m, b+2320, b+160, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 4678806805256601600
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	aP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn844(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2320) {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+2320)) < 131073 {
		goto l
	}
	Fn474(m, b+2320)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	B = b + 48
	aw = 0
	Fn2126(m, e)
	a = m.M
	c = *(*float64)(unsafe.Add(a, uint32(B)))
	O = *(*int64)(unsafe.Add(a, uint32(B)+8))
	P = O + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto v
	}
	R = Q
w:
	o = R
m:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(aA+e<<3))) = o
	aB = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*uint8)(unsafe.Add(a, uint32(aB+e))) = uint8(aw)
	aV = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn1305(m, b+2320, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
i:
	s = 0
	ai = *(*int32)(unsafe.Add(a, _consts[62]))
	t = Fn1981(m, s, 6)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + aj
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 47
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(t)
	goto k
p:
	if H == 0 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	j = b + 176
	n = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if n != 1 {
		goto x
	}
	V = *(*float64)(unsafe.Add(a, uint32(j)))
	W = float64(0)
	f = base.F64_gt(V, W) | base.F64_lt(V, W)
d:
	if f == 0 {
		goto j
	}
	goto i
x:
	p = *(*float64)(unsafe.Add(a, uint32(j)))
	if n&-129 == 67 {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[0]))
		ah = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(p))))
		f = base.B2i32(ah != af)
		goto d
	}
	if n == 4 {
		f = base.F64_ne(p, float64(0))
		goto d
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto d
q:
	ao = Fn2003(m, x, 7)
	a = m.M
	h = ao
	goto r
s:
	A = y
	goto t
c:
	o = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	E = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
z:
	o = base.I64_extend_i32_u(E) | -2212217395085312
	goto m
v:
	R = 9221120237041090560
	goto w
n:
	ax = 0
	C = Fn1981(m, ax, 4)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	l = C + ay
	S = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(c, float64(0))
	if uint64(S) < 4294967296 {
		goto A
	}
	D = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	E = C
	goto z
A:
	D = 1
	goto B
}
func Fn523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, O, b, v, i, w, P, Q, R, o, S, T, x, y, U, V int32
	var z, p, q, c, A, W, X, B, Y, C, Z, D, E, d, F, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, G, H, r, I, J, aj, s, ak int32
	var al int32
	var e, K, am, an, j, ao, ap, aq, k, f, l, ar, as, at, au, av int64
	var aw, ax, ay, L, az, aA, aB, aC, aD, aE, aF, N int64
	var g, t, aG, n, h, aH, aI float64
	_, _, _, _, _, _ = T, V, W, ab, ad, af
	u = 0
	O = m.G0
	b = O - 2336
	m.G0 = b
	v = -1
	e = 0
	g = float64(0)
	i = u
	w = u
f:
	if v != 1 {
		goto g
	}
	f = e
	h = g
	d = i
	F = w
h:
	if F != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn1300(m, b+192, b+40, b+24, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ac + -1
j:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2336
	return
a:
	ai = int32(m.ExcTag)
	aE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ai == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
g:
	if 33030144 <= uint32(b+256) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+256)) < 131073 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = i
	Fn474(m, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = i
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	am = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn2110(m, b+240, b+136, 70288, 1051552)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = b + 248
	j = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if j == 0 {
		goto m
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if j != 7 {
		k = j
		n = t
		goto c
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		k = j
		n = t
		goto c
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = o
	ao = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn2110(m, b+224, b+120, 70304, 1051624)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = aq
	n = aG
c:
	T = 0
	x = *(*int32)(unsafe.Add(a, _consts[73]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[73])) = y
	U = *(*int32)(unsafe.Add(a, _consts[76]))
	if x < U {
		C = y
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = o
	V = 0
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	if z <= p {
		A = p
		goto n
	}
	q = p
o:
	if q != 0 {
		goto p
	}
	c = 8
q:
	if c < z {
		q = c
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = c
	A = c
n:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	B = Fn470(m, X, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[77])) = B
	if B != 0 {
		goto r
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	D = Z + C*164 + -164
	E = b + 156
	if E == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	f = k
	h = n
	d = o
	F = 0
	goto h
r:
	Y = *(*int32)(unsafe.Add(a, _consts[73]))
	C = Y
	goto d
p:
	c = q << 1
	goto q
s:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ae + -1
	av = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	af = 8
	aw = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	ax = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn2110(m, b+176, b+104, 70304, 1051696)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	aH = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn1300(m, b+160, b+88, b+72, b+56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
k:
	G = int32(aE)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 156
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if J == 0 {
		goto e
	}
	if I == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj == I {
		goto t
	}
	s = 0
u:
	if s != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+2332))
		aI = *(*float64)(unsafe.Add(a, uint32(b)+2320))
		aF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
		v = s
		e = aF
		g = aI
		i = ak
		w = H
		goto f
	}
	Fn23(m, r, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = J
	goto u
}
func Fn541(m *base.Module) {
	a := m.M
	var q, aQ, b, aR, r, c, k, l, s, G, d, aS, U, V, W, X int32
	var Y, aT, aU, Z, aa, aV, aW, aX, ab, aY, aZ, ac, a0, a1, ad, t int32
	var ae, a2, a3, H, af, ag, a4, ah, I, u, v, w, x, ai, a5, J int32
	var aj, y, z, a6, A, ak, a7, al, am, g, an, K, L, ao, ap, aq int32
	var N, ar, as, at, O, a8, a9, ba, bb, au, av, aw, bc, bd, be, P int32
	var h, n, B, Q, i, bf, ax, ay, az, aA, bg, bh, aB, bi, aC, bj int32
	var aD, R, S, j, o, aE, bk, p, bl, aF, C, T, aG, aH, bm, aI int32
	var aJ, aK, bn int32
	var e, bo, bp, bq, D, br, bs, bt, bu, aL, f, bv, bw, aM, aN int64
	var E, aO, F, aP float64
	_ = ba
	q = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(aR) < 2 {
		J = q
		aj = q
		y = q
		z = q
		goto j
	}
	r = 0
	c = r
	k = r
	l = r
	s = r
	G = 8
	d = 1
k:
	aS = *(*int32)(unsafe.Add(a, _consts[69]))
	e = *(*int64)(unsafe.Add(a, uint32(aS+G)))
	if e == 0 {
		u = c
		v = k
		w = l
		x = s
		goto a
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
b:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	V = b + 16
	E = *(*float64)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W != 4 {
		aO = E
		goto m
	}
	if base.F64_lt(E, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	aO = base.F64_add(E, float64(-2.251799813685248e+15))
m:
	X = 1
	Y = base.I32_trunc_sat_f64_s(aO)
	if Y < X {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(Y) < uint32(aT) {
		Z = X
		goto n
	}
c:
	aU = Fn2039(m, E, W)
	a = m.M
	Z = aU
n:
	if Z != 0 {
		goto o
	}
	aa = 0
	aV = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(aV+d<<3))) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*uint8)(unsafe.Add(a, uint32(aW+d))) = uint8(aa)
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	ab = aX + d<<2
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aY == aa {
		goto p
	}
	aZ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[81]))
	if ac == aZ {
		goto q
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[82]))
	ad = ac
	t = a1
	ae = a0
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a2 != d {
		H = ad
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	a3 = *(*int32)(unsafe.Add(a, _consts[81]))
	H = a3
s:
	af = ae + 1
	if uint32(af) < uint32(H) {
		ad = H
		t = t + 4
		ae = af
		goto r
	}
q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
p:
	if c != k {
		ah = k
		I = l
		goto t
	}
	ag = c<<1 + 64
	a4 = Fn470(m, l, ag<<2)
	a = m.M
	ah = ag
	I = a4
t:
	*(*int32)(unsafe.Add(a, uint32(I+c<<2))) = d
	u = c + 1
	v = ah
	w = I
	x = s
a:
	ai = d + 1
	a5 = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(ai) < uint32(a5) {
		c = u
		k = v
		l = w
		s = x
		G = G + 8
		d = ai
		goto k
	}
	J = u
	aj = v
	y = w
	z = x
j:
	a6 = 0
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	if A == a6 {
		O = z
		goto d
	}
	ak = A & 3
	a7 = 0
	al = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(A) < 4 {
		ao = z
		ap = a7
		goto u
	}
	am = z
	g = al
	an = 0
v:
	bq = *(*int64)(unsafe.Add(a, uint32(g)))
	D = 0
	br = *(*int64)(unsafe.Add(a, uint32(g+8)))
	bs = *(*int64)(unsafe.Add(a, uint32(g+16)))
	bt = *(*int64)(unsafe.Add(a, uint32(g+24)))
	K = am + base.B2i32(bq != D) + base.B2i32(br != D) + base.B2i32(bs != D) + base.B2i32(bt != D)
	L = an + 4
	if A&-4 != L {
		am = K
		g = g + 32
		an = L
		goto v
	}
	if ak == 0 {
		O = K
		goto d
	}
	ao = K
	ap = L
u:
	aq = ao
	N = al + ap<<3
	ar = ak
w:
	bu = *(*int64)(unsafe.Add(a, uint32(N)))
	as = aq + base.B2i32(bu != 0)
	at = ar + -1
	if at != 0 {
		aq = as
		N = N + 8
		ar = at
		goto w
	}
	O = as
d:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a9 == a8 {
		goto x
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	au = (O - bb) << 1
	av = 512
	if uint32(av) < uint32(au) {
		goto y
	}
	aw = av
z:
	*(*int32)(unsafe.Add(a, _consts[86])) = aw
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bc
x:
	if J == 0 {
		goto A
	}
	aL = 3
	*(*int64)(unsafe.Add(a, _consts[55])) = aL
	*(*int64)(unsafe.Add(a, _consts[53])) = aL
	*(*float64)(unsafe.Add(a, _consts[56])) = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[52])) = base.F64_convert_i32_u(y)
	m.Host.Op(m, int32(12), int32(2))
	a = m.M
A:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[87]))
	if be == bd {
		p = y
		goto e
	}
	P = 0
	h = aj
	n = y
	B = P
	Q = P
	i = P
B:
	bf = *(*int32)(unsafe.Add(a, _consts[88]))
	f = *(*int64)(unsafe.Add(a, uint32(bf+B)))
	if f == 0 {
		S = h
		j = n
		o = i
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
g:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay != 4 {
		aP = F
		goto D
	}
	if base.F64_lt(F, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aP = base.F64_add(F, float64(-2.251799813685248e+15))
D:
	az = 1
	aA = base.I32_trunc_sat_f64_s(aP)
	if aA < az {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(aA) < uint32(bg) {
		aB = az
		goto E
	}
h:
	bh = Fn2039(m, F, ay)
	a = m.M
	aB = bh
E:
	if aB != 0 {
		S = h
		j = n
		o = i
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(bi+B))) = 0
	if i != h {
		aD = h
		R = n
		goto F
	}
	aC = h<<1 + 64
	bj = Fn470(m, n, aC<<2)
	a = m.M
	aD = aC
	R = bj
F:
	*(*int32)(unsafe.Add(a, uint32(R+i<<2))) = Q
	S = aD
	j = R
	o = i + 1
f:
	aE = Q + 1
	bk = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(aE) < uint32(bk) {
		h = S
		n = j
		B = B + 8
		Q = aE
		i = o
		goto B
	}
	if o == 0 {
		p = j
		goto e
	}
	aM = 3
	*(*int64)(unsafe.Add(a, _consts[55])) = aM
	*(*int64)(unsafe.Add(a, _consts[53])) = aM
	*(*float64)(unsafe.Add(a, _consts[56])) = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, _consts[52])) = base.F64_convert_i32_u(j)
	m.Host.Op(m, int32(17), int32(2))
	a = m.M
	p = j
e:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	if p == bl {
		goto i
	}
	aN = *(*int64)(unsafe.Add(a, uint32(p+-8)))
	aF = int32(1) << (uint(base.I32_wrap_i64(aN)) % 32)
	C = p - aF
	T = int32(int64(base.I32_wrap_i64(int64(uint64(aN)>>5))) + int64(aF))
	if 32768 < uint32(T+4) {
		goto G
	}
	aG = 32 - base.I32_clz(T+3)
	aH = aG & 65535 << 2
	bm = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))+-4))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[90]))) = C
H:
	m.G0 = b + 48
	return
l:
	if e&4398046511104 != 0 {
		U = b + 32
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
o:
	u = c
	v = k
	w = l
	x = s + 1
	goto a
y:
	aw = au
	goto z
C:
	if f&4398046511104 != 0 {
		ax = b + 32
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
i:
	goto H
G:
	aI = 16
	aJ = 32 - base.I32_clz(int32(uint32(T+65543)>>(uint(aI)%32))+-1)
	aK = aJ & 65535 << 2
	bn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aJ)&65535)%64))<<(uint(aI)%32)+-4))) = bn
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[91]))) = C
	goto i
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aP, b, U, aQ, aR, aS, c, aT, w, f, V, W, X, aU, g, k int32
	var aV, aW, aX, x, aY, Y, y, n, aZ, a0, Z, a1, a2, a3, a4, aa int32
	var ab, z, o, a5, a6, a7, ac, a8, h, l, a9, ba, bb, A, bc, ad int32
	var B, p, bd, be, ae, bf, bg, bh, bi, i, af, ag, C, D, q, r int32
	var s, bj, ah, bk, ai, bl, bm, E, F, aj, G, H, ak, bn, al, t int32
	var I, am, bo, an, ao, bp, bq, br, bs int32
	var bt, bu, ap, J, d, aq, K, ar, as, bv, bw, j, L, at, au, e float64
	var av, aw, N float64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, ax, O, bG, bH, ay, az, P int64
	var aA, Q, aB, aC, u, aD, aE, aF, bI, bJ, bK, aG, R, bL, bM, aH int64
	var aI, S, aJ, T, aK, aL, v, aM, aN, aO, bN, bO, bP int64
	_, _, _, _, _, _ = aW, a1, a4, ba, bf, bi
	aP = m.G0
	b = aP - 48
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch U {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto n
	default:
	}
	if U != 67 {
		goto b
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bt
	t = aQ
f:
	I = base.I32_trunc_sat_f64_u(J)
	am = *(*int32)(unsafe.Add(a, uint32(t+I)))
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo != 1 {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	if base.F64_lt(d, base.F64_convert_i32_s(am)) == 0 {
		goto c
	}
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
p:
	as = base.F64_convert_i32_s(ao)
	aw = base.F64_add(base.F64_add(as, as), base.F64_convert_i32_u(I))
q:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(aw))+4)))
	N = base.F64_convert_i32_u(br)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 48
	return
r:
	Fn2001(m, 42, 30600)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx&4294967167 != 67 {
		goto s
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
t:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bD
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT != 195 {
		J = ap
		t = c
		goto f
	}
	w = base.I32_trunc_sat_f64_u(ap)
	f = *(*int32)(unsafe.Add(a, uint32(c+w)))
	V = f << 1
	W = V + 6
	if uint32(W) < 8193 {
		goto u
	}
	X = 67
	aU = m.G0
	g = aU - 32
	m.G0 = g
	k = W
h:
	aV = *(*int32)(unsafe.Add(a, _consts[43]))
	if aV != 0 {
		goto v
	}
	Fn2005(m)
	a = m.M
	goto h
n:
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto r
	}
	goto b
m:
	Fn2001(m, 42, 30600)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	Fn575(m, b+32, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(c+i))) = f
	if f == 0 {
		goto i
	}
	af = f & 3
	if uint32(f) < 4 {
		F = 0
		goto w
	}
	ag = 0
	C = i
	D = w
x:
	q = c + C
	r = 4
	s = c + D
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	*(*uint16)(unsafe.Add(a, uint32(q+r))) = uint16(bj)
	ah = 6
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+ah))) = uint16(bk)
	ai = 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s+ah))))
	*(*uint16)(unsafe.Add(a, uint32(q+ai))) = uint16(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(bm)
	E = ag + r
	if f&-4 != E {
		ag = E
		C = C + ai
		D = D + r
		goto x
	}
	if af == 0 {
		goto i
	}
	F = E
w:
	aj = 4
	G = F + w + c + aj
	H = i + F<<1 + c + aj
	ak = af
y:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bn)
	al = ak + -1
	if al != 0 {
		G = G + 1
		H = H + 2
		ak = al
		goto y
	}
i:
	J = base.F64_convert_i32_u(i)
	t = c
	goto f
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+13)>>3))+uint32(_consts[92]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[5]))))
	z = aa * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(a5) <= uint32(o) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = o + ab
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	a7 = 67
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(o)>>4)))) = uint8(a7)
	i = o
	goto d
A:
	i = Z
	goto d
B:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a2
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bI = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bI) >> 20)
	a3 = *(*int32)(unsafe.Add(a, _consts[95]))
	a4 = Fn1975(m, a3, 33561946, g)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = n + Y
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(n)>>4)))) = uint8(X)
	Z = n
	goto j
v:
	aW = 0
	bE = *(*int64)(unsafe.Add(a, _consts[96]))
	bF = *(*int64)(unsafe.Add(a, _consts[97]))
	ax = bE + bF
	O = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	bG = *(*int64)(unsafe.Add(a, _consts[99]))
	if bG < 51 {
		Q = O
		goto D
	}
	bH = *(*int64)(unsafe.Add(a, _consts[100]))
	ay = bH << 1
	az = 134217728
	if ay < az {
		goto E
	}
	P = az
F:
	if O < P {
		goto G
	}
	aA = O
H:
	Q = aA
D:
	aB = 134217728
	aC = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(aC) < uint64(aB) {
		goto I
	}
	u = 0
J:
	aD = 1048576
	if uint64(aD) < uint64(u) {
		goto K
	}
	aE = aD
L:
	if uint64(u) < uint64(Q) {
		goto M
	}
	aF = Q
N:
	if ax < aF {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, ax)
	a = m.M
O:
	if uint32(k) < 8193 {
		goto P
	}
	aX = Fn2025(m, k, X)
	a = m.M
	Z = aX
	goto j
E:
	P = ay
	goto F
G:
	aA = P
	goto H
I:
	u = int64(uint64(aB-aC) >> 2)
	goto J
K:
	aE = u
	goto L
M:
	aF = aE
	goto N
P:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[92]))))
	aY = Fn2023(m, x)
	a = m.M
	if aY == 0 {
		goto B
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	y = x * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(aZ) <= uint32(n) {
		k = Y
		goto h
	}
	goto C
z:
	ac = 67
	a8 = m.G0
	h = a8 - 32
	m.G0 = h
	l = ab
k:
	a9 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a9 != 0 {
		goto Q
	}
	Fn2005(m)
	a = m.M
	goto k
R:
	i = ae
	goto d
S:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bg
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bN = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bN) >> 20)
	bh = *(*int32)(unsafe.Add(a, _consts[95]))
	bi = Fn1975(m, bh, 33561946, h)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = h + 32
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = p + ad
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(p)>>4)))) = uint8(ac)
	ae = p
	goto l
Q:
	ba = 0
	bJ = *(*int64)(unsafe.Add(a, _consts[96]))
	bK = *(*int64)(unsafe.Add(a, _consts[97]))
	aG = bJ + bK
	R = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	bL = *(*int64)(unsafe.Add(a, _consts[99]))
	if bL < 51 {
		T = R
		goto U
	}
	bM = *(*int64)(unsafe.Add(a, _consts[100]))
	aH = bM << 1
	aI = 134217728
	if aH < aI {
		goto V
	}
	S = aI
W:
	if R < S {
		goto X
	}
	aJ = R
Y:
	T = aJ
U:
	aK = 134217728
	aL = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(aL) < uint64(aK) {
		goto Z
	}
	v = 0
aa:
	aM = 1048576
	if uint64(aM) < uint64(v) {
		goto ab
	}
	aN = aM
ac:
	if uint64(v) < uint64(T) {
		goto ad
	}
	aO = T
ae:
	if aG < aO {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, aG)
	a = m.M
af:
	if uint32(l) < 8193 {
		goto ag
	}
	bb = Fn2025(m, l, ac)
	a = m.M
	ae = bb
	goto l
V:
	S = aH
	goto W
X:
	aJ = S
	goto Y
Z:
	v = int64(uint64(aK-aL) >> 2)
	goto aa
ab:
	aN = v
	goto ac
ad:
	aO = aN
	goto ae
ag:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[92]))))
	bc = Fn2023(m, A)
	a = m.M
	if bc == 0 {
		goto S
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[5]))))
	B = A * 12
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if uint32(bd) <= uint32(p) {
		l = ad
		goto k
	}
	goto T
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp != 1 {
		goto ah
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = bv
ai:
	L = float64(0)
	if base.F64_gt(j, L)|base.F64_lt(j, L) != 1 {
		e = L
		goto e
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aj
	}
	e = j
e:
	av = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(e, float64(0)) != 0 {
		N = av
		goto g
	}
	if base.F64_ge(e, base.F64_convert_i32_s(am)) != 0 {
		N = av
		goto g
	}
	aw = base.F64_add(base.F64_add(e, e), base.F64_convert_i32_u(I))
	goto q
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		an = 0
		goto ak
	}
	aq = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aq)), d)
	if base.F64_lt(K, float64(0)) != 0 {
		goto al
	}
	ar = K
am:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
ak:
	ao = an
	goto p
al:
	ar = base.F64_add(K, aq)
	goto am
ah:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn749(m, b+32, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+32))
	j = bw
	goto ai
aj:
	at = float64(0)
	au = base.F64_trunc(j)
	if base.F64_eq(au, at) != 0 {
		e = at
		goto e
	}
	e = au
	goto e
}
func Fn586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, F, G, H, I, h, c, J, K, L, N, r, s, t, u int64
	var O, P, v, w, Q, R, S, x, T, U, V, y, W, X, Y, Z int64
	var aa int64
	var ab, b, ac, z, i, f, A, e, ad, ae, af, B, g, j, k, l int32
	var C, D, ag, ah, n, o, ai, aj, ak, al, am, an, ao int32
	var ap, aq, E, p float64
	q = 0
	ab = m.G0
	b = ab - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 72 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(ap)
	f = z + i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A < 1 {
		goto b
	}
	e = A + -1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ad) <= uint32(e) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(z+ae+e<<3)))
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if af != 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	j = g + i
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(k) <= uint32(e) {
		n = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(l) <= uint32(e) {
		n = g
		goto d
	}
	if uint32(k) < uint32(l) {
		goto i
	}
	C = l
j:
	D = (C - e) << 3
	if D == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryFill(m, g+ag+e<<3, int32(0), D)
k:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ah
d:
	*(*int32)(unsafe.Add(a, uint32(n+i))) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
e:
	m.G0 = b + 288
	return
f:
	Fn2001(m, 42, 5024)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto f
	}
	if h != 7 {
		goto l
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto f
	}
l:
	o = base.I32_wrap_i64(h)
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	Fn1133(m, b+208, b+176, b+160, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn704(m, b+272, b+128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(E, float64(0)) != 0 {
		goto o
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn587(m, b+272, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto e
h:
	if d&4398046511104 != 0 {
		B = b + 256
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
i:
	C = k
	goto j
m:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	goto n
a:
	return
o:
	p = base.F64_add(E, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn657(m, b+240, b+112, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn800(m, b+256, b+80, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = p
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn587(m, b+256, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto e
}
func Fn624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bw, g, b, W, B, aB, bx, C, D, t, aC, aD, u, X, aE, aF int32
	var Y, aG, aH, aI, f, aJ, Z, aa, E, ab, aK, by, ac, aL, aM, aN int32
	var bz, aO, F, ad, k, bA, bB, bC, bD, bE, v, aP, G, H, aQ, aR int32
	var l, I, n, ae, aS, bF, aT, aU, bG, aV, J, h, aW, af, aX, o int32
	var p, K, aY, L, c, ag, i, ah, w, bH, bI, d, bJ, ai, N, aj int32
	var aZ, bK, ak, a0, a1, a2, bL, a3, O, al, q, bM, bN, bO, bP, bQ int32
	var x, a4, P, Q, a5, a6, am, a7, bR, a8, j, a9, y, ba, bb, bc int32
	var bS, bd, R, an, r, bT, bU, bV, bW, bX, z, be, A, ao, bf, bg int32
	var ap, aq, bh, S, bi, T, bY, bj, bZ, b0, b1, bk, ar, as, bl, at int32
	var au, bm, b2, bn, av, bo, bp, bq, br, bs, aw, ax, ay, bt, az, U int32
	var bu, aA, b3, b4 int32
	var b5, V, s, e, b6 float64
	var bv, b7, b8 int64
	bw = m.G0
	g = bw - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(b5)
	B = b + W
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB != -1 {
		f = aB
		goto h
	}
	V = float64(0)
	bx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b+(bx-C)+-4)))
	if D < 0 {
		e = V
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= t {
		goto q
	}
	u = 1
c:
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < X {
		goto r
	}
	if D < C {
		e = V
		goto a
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(u)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto i
	}
	Y = base.I32_trunc_sat_f64_s(s)
s:
	if Y < 0 {
		e = V
		goto a
	}
	aG = Y
t:
	e = base.F64_convert_i32_u(aG)
a:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_s(e)
h:
	aJ = 2147483647
	if uint32(W) < uint32(aJ) {
		goto u
	}
	Z = aJ
v:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aa + l0
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = ab + (f + 2)
	by = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aK <= by {
		l = l0
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aL = aK << 1
	aM = aL << (uint(ac) % 32)
	aN = int32(int64(aM) + int64(int32(12)))
	if uint32(aN) < 8193 {
		goto w
	}
	bz = Fn2003(m, aN, 0)
	a = m.M
	v = bz
d:
	aP = 2147483647
	if uint32(v) < uint32(aP) {
		goto x
	}
	G = aP
y:
	H = aa + G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	aQ = ab << (uint(ac&31) % 32)
	if aQ == 0 {
		l = G
		goto k
	}
	aR = 12
	base.MemoryCopy(m, H+aR, E+aR, aQ)
	l = G
k:
	I = b + l
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ae == 0 {
		goto z
	}
	aS = 1
	bF = 34
	*(*uint16)(unsafe.Add(a, uint32(I+n<<(uint(aS)%32))+12)) = uint16(bF)
	aT = n + aS
	if aT < n {
		goto A
	}
	aU = aT
B:
	p = 0
	K = aU
l:
	if f <= p {
		az = l
		U = K
		bu = ae
		goto C
	}
	aY = Z + b + 4
	L = p
	c = l
	ag = f - p + 6
	i = K
	ah = p << 1
	w = ae
D:
	if bv != 67 {
		goto E
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aY+ah))))
	d = bH
F:
	if uint32(d) < 32 {
		goto e
	}
	if d == 34 {
		goto e
	}
	if d == 92 {
		goto e
	}
	if uint32(d+-57344) <= 4294965247 {
		goto m
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b8
	Fn620(m, g+16, g, L, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto G
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_eq(b6, float64(0)) != 0 {
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b+c))) = i
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	N = ai + c
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	aZ = aj + ag
	bK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aZ <= bK {
		am = c
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a0 = aZ << 1
	a1 = a0 << (uint(ak) % 32)
	a2 = int32(int64(a1) + int64(int32(12)))
	if uint32(a2) < 8193 {
		goto H
	}
	bL = Fn2003(m, a2, 0)
	a = m.M
	x = bL
f:
	a4 = 2147483647
	if uint32(x) < uint32(a4) {
		goto I
	}
	P = a4
J:
	Q = ai + P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj
	a5 = aj << (uint(ak&31) % 32)
	if a5 == 0 {
		am = P
		goto n
	}
	a6 = 12
	base.MemoryCopy(m, Q+a6, N+a6, a5)
	am = P
n:
	a7 = Fn625(m, am, d)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b+a7)))
	aw = a7
	ax = bR
	ay = w
K:
	bt = ag + -1
	if bt != 6 {
		L = L + 1
		c = aw
		ag = bt
		i = ax
		ah = ah + 2
		w = ay
		goto D
	}
	az = aw
	U = ax
	bu = ay
C:
	aA = b + az
	if bu == 0 {
		goto L
	}
	b3 = 34
	*(*uint16)(unsafe.Add(a, uint32(aA+U<<1)+12)) = uint16(b3)
M:
	*(*int32)(unsafe.Add(a, uint32(aA))) = U + 1
	m.G0 = g + 32
	return az
q:
	if !(85 <= uint32(t)) {
		u = 2
		goto c
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto c
	}
	if t == 90 {
		goto N
	}
	aC = 8
O:
	if t == 89 {
		goto P
	}
	aD = aC
Q:
	u = aD
	goto c
N:
	aC = 4
	goto O
P:
	aD = 2
	goto Q
i:
	if base.F64_lt(s, float64(0)) != 0 {
		goto R
	}
	aE = 2147483647
S:
	if base.F64_ne(s, s) != 0 {
		goto T
	}
	aF = aE
U:
	Y = aF
	goto s
r:
	if X*u+C <= D {
		aG = X
		goto t
	}
	e = V
	goto a
R:
	aE = -2147483648
	goto S
T:
	aF = 0
	goto U
j:
	if base.F64_lt(e, float64(0)) != 0 {
		goto V
	}
	aH = 2147483647
W:
	if base.F64_ne(e, e) != 0 {
		goto X
	}
	aI = aH
Y:
	f = aI
	goto h
V:
	aH = -2147483648
	goto W
X:
	aI = 0
	goto Y
u:
	Z = W
	goto v
w:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aM)+int64(int32(19))))>>3))+uint32(_consts[92]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[5]))))
	ad = aO * 12
	k = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[6])))
	bA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	if uint32(bA) <= uint32(k) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[6]))) = k + F
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	bD = 254
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(k)>>4)))) = uint8(bD)
	if F == bB {
		v = k
		goto d
	}
	base.MemoryFill(m, aa+k, int32(0), F)
	v = k
	goto d
Z:
	bE = Fn2003(m, F, 0)
	a = m.M
	v = bE
	goto d
x:
	G = v
	goto y
z:
	bG = 34
	*(*uint8)(unsafe.Add(a, uint32(I+n)+12)) = uint8(bG)
	aV = n + 1
	if aV < n {
		goto aa
	}
	J = aV
ab:
	if bv == 67 {
		p = 0
		K = J
		goto l
	}
	if 1 <= f {
		goto ac
	}
	o = 0
b:
	p = o
	K = o + J
	goto l
A:
	aU = 2147483647
	goto B
aa:
	J = 2147483647
	goto ab
ac:
	h = 0
ad:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b+4+h))))
	af = aW & 255
	if uint32(af) < 32 {
		o = h
		goto b
	}
	if af == 34 {
		o = h
		goto b
	}
	if af == 92 {
		o = h
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(J+l+b+12+h))) = uint8(aW)
	aX = h + 1
	if f != aX {
		h = aX
		goto ad
	}
	o = f
	goto b
E:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aY+L))))
	d = bI
	goto F
m:
	if w != 0 {
		goto o
	}
	if uint32(d) < 256 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+c))) = i
	a8 = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = j + c
	y = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	bb = ba << (uint(a8) % 32)
	bc = bb + 12
	if uint32(bc) < 8193 {
		goto ae
	}
	bS = Fn2003(m, bc, 0)
	a = m.M
	z = bS
g:
	be = 2147483647
	if uint32(z) < uint32(be) {
		goto af
	}
	A = be
ag:
	ao = j + A
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ao))) = y
	if y < bf {
		goto p
	}
	bg = y & 3
	if uint32(y) < 4 {
		as = 0
		goto ah
	}
	ap = A
	aq = c
	bh = 0
ai:
	S = j + ap
	bi = 12
	T = j + aq
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(T+bi))))
	*(*uint16)(unsafe.Add(a, uint32(S+bi))) = uint16(bY)
	bj = 14
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+13))))
	*(*uint16)(unsafe.Add(a, uint32(S+bj))) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+bj))))
	*(*uint16)(unsafe.Add(a, uint32(S+16))) = uint16(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+15))))
	*(*uint16)(unsafe.Add(a, uint32(S+18))) = uint16(b1)
	bk = 4
	ar = bh + bk
	if y&2147483644 != ar {
		ap = ap + 8
		aq = aq + bk
		bh = ar
		goto ai
	}
	if bg == 0 {
		goto p
	}
	as = ar
ah:
	bl = 12
	at = A + as<<1 + j + bl
	au = as + c + j + bl
	bm = bg
aj:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(b2)
	bn = bm + -1
	if bn != 0 {
		at = at + 2
		au = au + 1
		bm = bn
		goto aj
	}
p:
	av = A
	bo = a8
ak:
	*(*uint16)(unsafe.Add(a, uint32(b+av+i<<1)+12)) = uint16(d)
	bp = av
	bq = bo
al:
	br = i + 1
	if br < i {
		goto am
	}
	bs = br
an:
	aw = bp
	ax = bs
	ay = bq
	goto K
G:
	return 0
H:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(a1)+int64(int32(19))))>>3))+uint32(_consts[92]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[5]))))
	al = a3 * 12
	q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	if uint32(bM) <= uint32(q) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6]))) = q + O
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	bP = 254
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(q)>>4)))) = uint8(bP)
	if O == bN {
		x = q
		goto f
	}
	base.MemoryFill(m, ai+q, int32(0), O)
	x = q
	goto f
ao:
	bQ = Fn2003(m, O, 0)
	a = m.M
	x = bQ
	goto f
I:
	P = x
	goto J
ap:
	*(*uint8)(unsafe.Add(a, uint32(b+c+i)+12)) = uint8(d)
	bp = c
	bq = 0
	goto al
o:
	if w == 0 {
		goto ap
	}
	av = c
	bo = w
	goto ak
ae:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb+19)>>3))+uint32(_consts[92]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[5]))))
	an = bd * 12
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	bT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	if uint32(bT) <= uint32(r) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6]))) = r + R
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	bW = 254
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(r)>>4)))) = uint8(bW)
	if R == bU {
		z = r
		goto g
	}
	base.MemoryFill(m, j+r, int32(0), R)
	z = r
	goto g
aq:
	bX = Fn2003(m, R, 0)
	a = m.M
	z = bX
	goto g
af:
	A = z
	goto ag
am:
	bs = 2147483647
	goto an
L:
	b4 = 34
	*(*uint8)(unsafe.Add(a, uint32(aA+U)+12)) = uint8(b4)
	goto M
}
func Fn652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, g, i int32
	var A, B, o int64
	var k, d, p, q, r, s, l, f, t, u, j, e, v, w, x, y float64
	var n, h, b, c float64
	z = m.G0
	g = z - 32
	m.G0 = g
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	i = g + 16
	o = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(i))) = o
	k = *(*float64)(unsafe.Add(a, uint32(g)))
	d = base.F64_add(base.F64_floor(base.F64_div(k, float64(3.1556952e+10))), float64(1970))
	p = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(p, k) == 0 {
		goto g
	}
	f = base.F64_add(d, float64(-1))
b:
	t = float64(400)
	if base.F64_eq(base.F64_sub(f, base.F64_mul(base.F64_floor(base.F64_div(f, t)), t)), float64(0)) != 0 {
		goto h
	}
	u = float64(100)
	if base.F64_eq(base.F64_sub(f, base.F64_mul(base.F64_floor(base.F64_div(f, u)), u)), float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_add(f, base.F64_mul(base.F64_floor(base.F64_mul(f, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(i))) = 4607182418800017408
c:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	v = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(e, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(e, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(e, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(e, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(v, j) == 0 {
		goto i
	}
	h = base.F64_add(e, float64(-1))
d:
	b = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))))
	if base.F64_lt(b, float64(31)) != 0 {
		goto j
	}
	c = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_lt(b, base.F64_add(c, float64(59))) != 0 {
		goto k
	}
	if base.F64_lt(b, base.F64_add(c, float64(90))) != 0 {
		goto l
	}
	if base.F64_lt(b, base.F64_add(c, float64(120))) != 0 {
		goto m
	}
	if base.F64_lt(b, base.F64_add(c, float64(151))) != 0 {
		goto n
	}
	if base.F64_lt(b, base.F64_add(c, float64(181))) != 0 {
		goto o
	}
	if base.F64_lt(b, base.F64_add(c, float64(212))) != 0 {
		goto p
	}
	if base.F64_lt(b, base.F64_add(c, float64(243))) != 0 {
		goto q
	}
	if base.F64_lt(b, base.F64_add(c, float64(273))) != 0 {
		goto r
	}
	if base.F64_lt(b, base.F64_add(c, float64(304))) != 0 {
		goto s
	}
	if base.F64_lt(b, base.F64_add(c, float64(334))) == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-303)), c)
a:
	m.G0 = g + 32
	return
g:
	q = float64(366)
	r = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, r)), r)), float64(0)) != 0 {
		l = q
		goto e
	}
	s = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, s)), s)), float64(0)) != 0 {
		goto u
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		l = q
		goto e
	}
u:
	l = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(l, float64(8.64e+07)), p), k) == 0 {
		f = d
		goto b
	}
	f = base.F64_add(d, float64(1))
	goto b
i:
	w = float64(366)
	x = float64(400)
	if base.F64_eq(base.F64_sub(e, base.F64_mul(base.F64_floor(base.F64_div(e, x)), x)), float64(0)) != 0 {
		n = w
		goto f
	}
	y = float64(100)
	if base.F64_eq(base.F64_sub(e, base.F64_mul(base.F64_floor(base.F64_div(e, y)), y)), float64(0)) != 0 {
		goto v
	}
	if base.F64_eq(base.F64_add(e, base.F64_mul(base.F64_floor(base.F64_mul(e, float64(0.25))), float64(-4))), float64(0)) != 0 {
		n = w
		goto f
	}
v:
	n = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(n, float64(8.64e+07)), v), j) == 0 {
		h = e
		goto d
	}
	h = base.F64_add(e, float64(1))
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-333)), c)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-272)), c)
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-242)), c)
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-211)), c)
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-180)), c)
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-150)), c)
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-119)), c)
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-89)), c)
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-58)), c)
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b, float64(-30))
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b, float64(1))
	goto a
}
func Fn654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, g, i int32
	var j, b, o, p, q, r, k, h, l, c, s, t, u, v, n, f float64
	var w, x, d, e float64
	var A, B, y int64
	z = m.G0
	g = z - 32
	m.G0 = g
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	o = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(b, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(b, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(b, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(b, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(o, j) == 0 {
		goto g
	}
	h = base.F64_add(b, float64(-1))
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	i = g + 16
	y = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(i))) = y
	l = *(*float64)(unsafe.Add(a, uint32(g)))
	c = base.F64_add(base.F64_floor(base.F64_div(l, float64(3.1556952e+10))), float64(1970))
	s = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(c, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(c, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(c, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(c, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(s, l) == 0 {
		goto h
	}
	f = base.F64_add(c, float64(-1))
c:
	w = float64(400)
	if base.F64_eq(base.F64_sub(f, base.F64_mul(base.F64_floor(base.F64_div(f, w)), w)), float64(0)) != 0 {
		goto i
	}
	x = float64(100)
	if base.F64_eq(base.F64_sub(f, base.F64_mul(base.F64_floor(base.F64_div(f, x)), x)), float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_add(f, base.F64_mul(base.F64_floor(base.F64_mul(f, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto d
	}
i:
	*(*int64)(unsafe.Add(a, uint32(i))) = 4607182418800017408
d:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	d = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))))
	if base.F64_lt(d, float64(31)) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = g + 32
	return
g:
	p = float64(366)
	q = float64(400)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, q)), q)), float64(0)) != 0 {
		k = p
		goto e
	}
	r = float64(100)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, r)), r)), float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(base.F64_add(b, base.F64_mul(base.F64_floor(base.F64_mul(b, float64(0.25))), float64(-4))), float64(0)) != 0 {
		k = p
		goto e
	}
k:
	k = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(k, float64(8.64e+07)), o), j) == 0 {
		h = b
		goto b
	}
	h = base.F64_add(b, float64(1))
	goto b
h:
	t = float64(366)
	u = float64(400)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, u)), u)), float64(0)) != 0 {
		n = t
		goto f
	}
	v = float64(100)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, v)), v)), float64(0)) != 0 {
		goto l
	}
	if base.F64_eq(base.F64_add(c, base.F64_mul(base.F64_floor(base.F64_mul(c, float64(0.25))), float64(-4))), float64(0)) != 0 {
		n = t
		goto f
	}
l:
	n = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(n, float64(8.64e+07)), s), l) == 0 {
		f = c
		goto c
	}
	f = base.F64_add(c, float64(1))
	goto c
j:
	e = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_lt(d, base.F64_add(e, float64(59))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(90))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(120))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4613937818241073152
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(151))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4616189618054758400
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(181))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4617315517961601024
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(212))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4618441417868443648
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(243))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4619567317775286272
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(273))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(304))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621256167635550208
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(334))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621819117588971520
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4622382067542392832
	goto a
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, N, O, P, Q, R, S, T, U, s, V, W, X, Y, t, Z int64
	var aa, ab, ac, ad, u int64
	var ae, b, v, af, ag, ah, ai, i, aj, l, c, e, ak, al, am, an int32
	var ao, ap, aq, ar, as, w, x, g, at, y, z, A, au, av, f, B int32
	var n, aw, ax, ay, h, az, C, j, k, D, E, F, aA, G, H, aB int32
	var I, J, aC, aD, aE, K, aF, aG, o, aH, aI, aJ, p, aK, aL, L int32
	var aM, aN, aO int32
	var aP, aQ, aR, aS, q, d float64
	_ = ar
	r = 0
	ae = m.G0
	b = ae - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto f
	}
	if v != 33 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn683(m, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ne(aP, float64(0)) != 0 {
		goto a
	}
	Fn2001(m, 42, 50864)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 144
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = base.I32_wrap_i64(s)
	if i < 6 {
		goto a
	}
	if i&-129 == 67 {
		goto a
	}
	aj = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aQ)
	e = l + c
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ak&2 == aj {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = Fn975(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn975(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if al == c {
		goto d
	}
	if an == base.I32_trunc_sat_f64_u(aR) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
d:
	if i != 36 {
		goto k
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1046(m, b+112, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aq&16 == 0 {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = as + 1
l:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if w != 0 {
		goto m
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aS
g:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_s(d)
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if c == 0 {
		goto a
	}
	aA = 0
	G = *(*int32)(unsafe.Add(a, _consts[43]))
	if G == aA {
		goto a
	}
	H = int32(uint32(c) >> 4)
	if uint32(c) < uint32(G) {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, _consts[45]))
	I = int32(uint32(c) >> 5)
	J = aB + I&134217472 + I&224
	ac = *(*int64)(unsafe.Add(a, uint32(J)))
	ad = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(H))%64))&(ad^-1) == 0 {
		goto p
	}
o:
	aC = *(*int32)(unsafe.Add(a, _consts[44]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
p:
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aE+H))))
	if K == 7 {
		goto a
	}
	if K == 246 {
		goto a
	}
	aF = 7
	aG = *(*int32)(unsafe.Add(a, _consts[103]))
	o = int32(uint32(c) >> 13)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+o))))
	switch aH + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	goto a
j:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn662(m, b+112, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 7 {
		goto a
	}
	goto f
b:
	return
m:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	if i == 7 {
		goto s
	}
	x = 3
t:
	g = Fn684(m, x, b+32, base.I32_trunc_sat_f64_u(q), 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	y = 0
	z = base.B2i32(g == y)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if A == y {
		j = g
		k = z
		goto e
	}
	if g == 0 {
		j = g
		k = z
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[104]))
	av = *(*int32)(unsafe.Add(a, uint32(l+au+w*24)+8))
	f = l + av + 8
	B = g
	n = 1
u:
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(aw)
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	h = Fn684(m, B, b+16, ay, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	C = base.B2i32(h == 0)
	if uint32(A) <= uint32(n) {
		j = h
		k = C
		goto e
	}
	if h != 0 {
		f = f + 12
		B = h
		n = n + 1
		goto u
	}
	j = h
	k = C
e:
	if k == 0 {
		goto v
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn721(m, b+112, b)
	a = m.M
	d = q
	goto g
s:
	x = 2
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	d = q
	goto g
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto w
	}
	D = 2147483647
x:
	if base.F64_ne(d, d) != 0 {
		goto y
	}
	E = D
z:
	F = E
	goto n
w:
	D = -2147483648
	goto x
y:
	E = 0
	goto z
i:
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>4)))) = uint8(aF)
	goto c
r:
	if c&8191 != 0 {
		goto c
	}
	goto i
q:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[105]))
	p = aJ + o*12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aK&8 == aI {
		L = o
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	L = aL
A:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aN = base.I32_rem_u_s(c-L<<13, aM)
	if aN == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, d, v, w, x, i, y, p, R, S, T, z, j, A, U int32
	var k, l, B, C, g, q, D, E, r, F, G, H, s, V, I, W int32
	var X int32
	var Y, e, Z, aa, ab, n, f, c, J, t, ac, o float64
	var ad, K, ae, af, ag, u, L, N, ah, ai, aj, h, ak, al, am, an int64
	var O, P, ao, ap int64
	Q = m.G0
	b = Q - 144
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto m
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(Y)
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	i = base.I32_trunc_sat_f64_s(e)
n:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	p = y + v
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(R) <= uint32(i) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(S) <= uint32(i) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(y+T+i<<3)))
	if ad == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 144
	return
h:
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(u) != 7 {
		o = t
		h = u
		goto i
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		o = t
		h = u
		goto i
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn660(m, b+112, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+112))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	o = ac
	h = aj
i:
	I = base.I32_wrap_i64(h)
	if I != 5 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn613(m, l0, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	goto c
m:
	if 11 < uint32(d+-80) {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	aa = *(*float64)(unsafe.Add(a, uint32(b)+96))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = z + base.I32_trunc_sat_f64_u(ab)
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A != -1 {
		s = A
		goto j
	}
	n = float64(0)
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(z+(U-k)+-4)))
	if l < 0 {
		c = n
		goto a
	}
	if 83 <= uint32(d) {
		goto p
	}
	g = 1
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < q {
		goto q
	}
	if l < k {
		c = n
		goto a
	}
	f = base.F64_floor(base.F64_div(base.F64_convert_i32_s(l-k), base.F64_convert_i32_u(g)))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto k
	}
	r = base.I32_trunc_sat_f64_s(f)
r:
	if r < 0 {
		c = n
		goto a
	}
	F = r
s:
	c = base.F64_convert_i32_u(F)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	s = base.I32_trunc_sat_f64_s(c)
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.F64_lt(aa, base.F64_convert_i32_s(s)) != 0 {
		goto t
	}
	J = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto c
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	w = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	x = w
y:
	i = x
	goto n
v:
	w = -2147483648
	goto w
x:
	x = 0
	goto y
b:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(v)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn667(m, b+128, b+80)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
p:
	if !(85 <= uint32(d)) {
		g = 2
		goto f
	}
	if !(87 <= uint32(d)) {
		g = 4
		goto f
	}
	if d == 90 {
		goto z
	}
	B = 8
A:
	if d == 89 {
		goto B
	}
	C = B
C:
	g = C
	goto f
z:
	B = 4
	goto A
B:
	C = 2
	goto C
k:
	if base.F64_lt(f, float64(0)) != 0 {
		goto D
	}
	D = 2147483647
E:
	if base.F64_ne(f, f) != 0 {
		goto F
	}
	E = D
G:
	r = E
	goto r
q:
	if q*g+k <= l {
		F = q
		goto s
	}
	c = n
	goto a
D:
	D = -2147483648
	goto E
F:
	E = 0
	goto G
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto H
	}
	G = 2147483647
I:
	if base.F64_ne(c, c) != 0 {
		goto J
	}
	H = G
K:
	s = H
	goto j
H:
	G = -2147483648
	goto I
J:
	H = 0
	goto K
t:
	J = float64(1)
	goto u
d:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	if I&-129 == 67 {
		ak = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn575(m, b+112, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bB, b, bC, bD, N, g, ap, bE, bF, aq, ar, c, as, h, at, au int32
	var bG, i, o, bH, bI, bJ, O, bK, av, P, w, bL, bM, aw, bN, bO int32
	var bP, bQ, ax, ay, Q, x, bR, bS, bT, az, bU, j, p, bV, bW, bX int32
	var R, bY, aA, S, y, bZ, b0, aB, b1, b2, b3, b4, q, aC, T, U int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, b5, aL, z, b6, A, B, aM, r int32
	var aN, aO, s, V, b7, W, X, b8, aP, Y, aQ, aR, b9, aS, C, ca int32
	var D, E, aT, t, aU, aV, u, Z, cb, aa, ab, cc, aW, k, aX, aY int32
	var ac, aZ, a0, cd, ad, a1, ae, F, a2, ce, a3, l, af, ag, a4, cf int32
	var cg, a5, a6, a7, a8, a9, v int32
	var ba, ch, ci, cj, ck, cl, cm, bb, cn, co, bc, ah, cp, cq, bd, be int64
	var ai, bf, aj, bg, bh, G, bi, bj, bk, cr, cs, ct, bl, ak, cu, cv int64
	var bm, bn, al, bo, am, bp, bq, H, br, bs, bt, cw, an, bu, cx, cy int64
	var cz, cA, cB, cC int64
	var cD, cE, cF, n, bv, bw, d, bx, ao, by, cG, cH, I, cI, J, e float64
	var K, cJ, L, f, bz, bA float64
	_, _, _, _, _, _ = bI, bN, bQ, bW, b1, b4
	bB = m.G0
	b = bB - 80
	m.G0 = b
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC != 0 {
		goto x
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
x:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	Fn775(m, b+64, b+48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto i
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ck
	N = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cD))))
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE != 1 {
		goto y
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = cE
z:
	bv = float64(0)
	if base.F64_gt(n, bv)|base.F64_lt(n, bv) != 1 {
		c = N
		goto a
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d = n
		goto A
	}
	bw = base.F64_trunc(n)
	if base.F64_eq(bw, float64(0)) != 0 {
		c = N
		goto a
	}
	d = bw
A:
	if base.F64_le(d, float64(0)) != 0 {
		c = N
		goto a
	}
	if base.F64_ge(d, base.F64_convert_i32_s(ap)) != 0 {
		c = ap
		goto a
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_s(d)
a:
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bb == 195 {
		by = bx
		bu = bb
		goto k
	}
	as = g + base.I32_trunc_sat_f64_u(bx)
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = h + 6
	if uint32(at) < 8193 {
		goto B
	}
	au = 195
	bG = m.G0
	i = bG - 32
	m.G0 = i
	o = at
l:
	bH = *(*int32)(unsafe.Add(a, _consts[43]))
	if bH != 0 {
		goto C
	}
	Fn2005(m)
	a = m.M
	goto l
i:
	return
y:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	Fn749(m, b+64, b+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto i
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+64))
	n = cF
	goto z
j:
	if base.F64_lt(d, float64(0)) != 0 {
		goto D
	}
	aq = 2147483647
E:
	if base.F64_ne(d, d) != 0 {
		goto F
	}
	ar = aq
G:
	c = ar
	goto a
D:
	aq = -2147483648
	goto E
F:
	ar = 0
	goto G
k:
	if base.I32_wrap_i64(bu) != 0 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(by) == 0 {
		bA = float64(0)
		goto I
	}
H:
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = g + base.I32_trunc_sat_f64_u(cH)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != -1 {
		Y = aJ
		goto J
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	aK = b + 16
	I = float64(0)
	b5 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*float64)(unsafe.Add(a, uint32(aK)))
	z = aL + base.I32_trunc_sat_f64_u(cI)
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aL+(b6-A)+-4)))
	if B < b5 {
		e = I
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if -1 < aM {
		X = aM
		goto m
	}
	cz = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	r = base.I32_wrap_i64(cz)
	if 83 <= r {
		goto K
	}
	s = 1
e:
	V = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if -1 < V {
		goto L
	}
	if B < A {
		e = I
		goto b
	}
	J = base.F64_floor(base.F64_div(base.F64_convert_i32_s(B-A), base.F64_convert_i32_u(s)))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto n
	}
	W = base.I32_trunc_sat_f64_s(J)
M:
	if W < 0 {
		e = I
		goto b
	}
	X = W
m:
	e = base.F64_convert_i32_u(X)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aP = base.I32_trunc_sat_f64_s(e)
N:
	Y = aP
J:
	aQ = g + base.I32_trunc_sat_f64_u(cG)
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != -1 {
		k = aR
		goto O
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	K = float64(0)
	b9 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)))
	C = aS + base.I32_trunc_sat_f64_u(cJ)
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aS+(ca-D)+-4)))
	if E < b9 {
		f = K
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < aT {
		ab = aT
		goto p
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	t = base.I32_wrap_i64(cC)
	if 83 <= t {
		goto P
	}
	u = 1
f:
	Z = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 < Z {
		goto Q
	}
	if E < D {
		f = K
		goto c
	}
	L = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(u)))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aa = base.I32_trunc_sat_f64_s(L)
R:
	if aa < 0 {
		f = K
		goto c
	}
	ab = aa
p:
	f = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aW = base.I32_trunc_sat_f64_s(f)
S:
	k = aW
O:
	if Y-c < k {
		v = -1
		goto d
	}
	if k != 0 {
		goto T
	}
	v = c
d:
	if v != -1 {
		goto U
	}
	bz = float64(0)
V:
	bA = bz
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = bA
	m.G0 = b + 80
	return
g:
	if h < 1 {
		goto s
	}
	aC = 4
	T = as + aC
	U = q + g + aC
	aD = h
W:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(aE) <= 255 {
		goto X
	}
	ao = float64(0)
	an = 0
Y:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	*(*float64)(unsafe.Add(a, uint32(l2))) = ao
	by = ao
	bu = an
	goto k
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[92]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[5]))))
	Q = ax * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if uint32(bR) <= uint32(x) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))) = x + ay
	bS = *(*int32)(unsafe.Add(a, _consts[8]))
	bT = 195
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(x)>>4)))) = uint8(bT)
	q = x
	goto g
aa:
	q = aw
	goto g
ab:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bO
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	cr = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cr) >> 20)
	bP = *(*int32)(unsafe.Add(a, _consts[95]))
	bQ = Fn1975(m, bP, 33561946, i)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = i + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = w + av
	bM = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(w)>>4)))) = uint8(au)
	aw = w
	goto t
C:
	bI = 0
	cn = *(*int64)(unsafe.Add(a, _consts[96]))
	co = *(*int64)(unsafe.Add(a, _consts[97]))
	bc = cn + co
	ah = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cp = *(*int64)(unsafe.Add(a, _consts[99]))
	if cp < 51 {
		aj = ah
		goto ad
	}
	cq = *(*int64)(unsafe.Add(a, _consts[100]))
	bd = cq << 1
	be = 134217728
	if bd < be {
		goto ae
	}
	ai = be
af:
	if ah < ai {
		goto ag
	}
	bf = ah
ah:
	aj = bf
ad:
	bg = 134217728
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bh) < uint64(bg) {
		goto ai
	}
	G = 0
aj:
	bi = 1048576
	if uint64(bi) < uint64(G) {
		goto ak
	}
	bj = bi
al:
	if uint64(G) < uint64(aj) {
		goto am
	}
	bk = aj
an:
	if bc < bk {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, bc)
	a = m.M
ao:
	if uint32(o) < 8193 {
		goto ap
	}
	bJ = Fn2025(m, o, au)
	a = m.M
	aw = bJ
	goto t
ae:
	ai = bd
	goto af
ag:
	bf = ai
	goto ah
ai:
	G = int64(uint64(bg-bh) >> 2)
	goto aj
ak:
	bj = G
	goto al
am:
	bk = bj
	goto an
ap:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[92]))))
	bK = Fn2023(m, O)
	a = m.M
	if bK == 0 {
		goto ab
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[5]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	bL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(bL) <= uint32(w) {
		o = av
		goto l
	}
	goto ac
Z:
	az = 195
	bU = m.G0
	j = bU - 32
	m.G0 = j
	p = ay
u:
	bV = *(*int32)(unsafe.Add(a, _consts[43]))
	if bV != 0 {
		goto aq
	}
	Fn2005(m)
	a = m.M
	goto u
ar:
	q = aB
	goto g
as:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	cw = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cw) >> 20)
	b3 = *(*int32)(unsafe.Add(a, _consts[95]))
	b4 = Fn1975(m, b3, 33561946, j)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = j + 32
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = y + aA
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(y)>>4)))) = uint8(az)
	aB = y
	goto v
aq:
	bW = 0
	cs = *(*int64)(unsafe.Add(a, _consts[96]))
	ct = *(*int64)(unsafe.Add(a, _consts[97]))
	bl = cs + ct
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cu = *(*int64)(unsafe.Add(a, _consts[99]))
	if cu < 51 {
		am = ak
		goto au
	}
	cv = *(*int64)(unsafe.Add(a, _consts[100]))
	bm = cv << 1
	bn = 134217728
	if bm < bn {
		goto av
	}
	al = bn
aw:
	if ak < al {
		goto ax
	}
	bo = ak
ay:
	am = bo
au:
	bp = 134217728
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bq) < uint64(bp) {
		goto az
	}
	H = 0
aA:
	br = 1048576
	if uint64(br) < uint64(H) {
		goto aB
	}
	bs = br
aC:
	if uint64(H) < uint64(am) {
		goto aD
	}
	bt = am
aE:
	if bl < bt {
		goto aF
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, bl)
	a = m.M
aF:
	if uint32(p) < 8193 {
		goto aG
	}
	bX = Fn2025(m, p, az)
	a = m.M
	aB = bX
	goto v
av:
	al = bm
	goto aw
ax:
	bo = al
	goto ay
az:
	H = int64(uint64(bp-bq) >> 2)
	goto aA
aB:
	bs = H
	goto aC
aD:
	bt = bs
	goto aE
aG:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[92]))))
	bY = Fn2023(m, R)
	a = m.M
	if bY == 0 {
		goto as
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(bZ) <= uint32(y) {
		p = aA
		goto u
	}
	goto at
s:
	aG = 0
	if aG < h {
		goto aH
	}
	aH = aG
aI:
	*(*int32)(unsafe.Add(a, uint32(g+q))) = aH
	ao = base.F64_convert_i32_u(q)
	an = 195
	goto Y
X:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aE)
	aF = aD + -1
	if aF != 0 {
		T = T + 2
		U = U + 1
		aD = aF
		goto W
	}
	goto s
aH:
	aH = h
	goto aI
K:
	if !(85 <= uint32(r)) {
		s = 2
		goto e
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto e
	}
	if r == 90 {
		goto aJ
	}
	aN = 8
aK:
	if r == 89 {
		goto aL
	}
	aO = aN
aM:
	s = aO
	goto e
aJ:
	aN = 4
	goto aK
aL:
	aO = 2
	goto aM
n:
	b7 = Fn1990(m, J)
	a = m.M
	W = b7
	goto M
L:
	if V*s+A <= B {
		X = V
		goto m
	}
	e = I
	goto b
o:
	b8 = Fn1990(m, e)
	a = m.M
	aP = b8
	goto N
P:
	if !(85 <= uint32(t)) {
		u = 2
		goto f
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto f
	}
	if t == 90 {
		goto aN
	}
	aU = 8
aO:
	if t == 89 {
		goto aP
	}
	aV = aU
aQ:
	u = aV
	goto f
aN:
	aU = 4
	goto aO
aP:
	aV = 2
	goto aQ
q:
	cb = Fn1990(m, L)
	a = m.M
	aa = cb
	goto R
Q:
	if Z*u+D <= E {
		ab = Z
		goto p
	}
	f = K
	goto c
r:
	cc = Fn1990(m, f)
	a = m.M
	aW = cc
	goto S
T:
	aX = Y - k
	if aX < c {
		v = -1
		goto d
	}
	aY = 4
	ac = aI + aY
	aZ = ac + aX
	a0 = aQ + aY
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ad = ac + c
aR:
	a1 = aZ + 1 - ad
	ae = 0
	if a1 == ae {
		l = ae
		goto h
	}
	F = ad
	a2 = a1
aS:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ce == cd&255 {
		goto aT
	}
	a3 = a2 + -1
	if a3 == 0 {
		l = ae
		goto h
	}
	F = F + 1
	a2 = a3
	goto aS
w:
	v = -1
	goto d
aU:
	if l == 0 {
		goto w
	}
	if k == 0 {
		goto aV
	}
	af = l
	ag = a0
	a4 = k
aW:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a5 = cf - cg
	if a5 != 0 {
		a8 = a5
		goto aX
	}
	a6 = 1
	a7 = a4 + -1
	if a7 != 0 {
		af = af + a6
		ag = ag + a6
		a4 = a7
		goto aW
	}
aV:
	a8 = 0
aX:
	if a8 != 0 {
		goto aY
	}
	v = l - ac
	goto d
h:
	goto aU
aT:
	l = F
	goto h
aY:
	a9 = l + 1
	if uint32(a9) <= uint32(aZ) {
		ad = a9
		goto aR
	}
	goto w
U:
	bz = float64(1)
	goto V
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var by, b, bz, bA, g, ap, h, aq, ar, bB, i, p, bC, bD, bE, O int32
	var bF, as, P, w, bG, bH, at, bI, bJ, bK, bL, au, av, Q, x, bM int32
	var bN, bO, aw, bP, j, q, bQ, bR, bS, R, bT, ax, S, y, bU, bV int32
	var ay, bW, bX, bY, bZ, r, az, T, U, aA, aB, aC, aD, aE, aF, b0 int32
	var b1, V, aG, aH, c, aI, aJ, aK, b2, aL, z, b3, A, B, aM, s int32
	var aN, aO, t, W, b4, X, Y, b5, aP, Z, aQ, aR, b6, aS, C, b7 int32
	var D, E, aT, u, aU, aV, v, aa, b8, ab, ac, b9, aW, k, F, aX int32
	var aY, ad, aZ, a0, ca, ae, a1, af, G, a2, cb, a3, l, ag, ah, a4 int32
	var cc, cd, a5, a6, a7, a8, a9, n int32
	var ce, cf, cg, ch, ci, cj, ck, ba, cl, cm, bb, ai, cn, co, bc, bd int64
	var aj, be, ak, bf, bg, H, bh, bi, bj, cp, cq, cr, bk, al, cs, ct int64
	var bl, bm, am, bn, an, bo, bp, I, bq, br, bs, cu, ao, bt, cv, cw int64
	var cx, cy, cz, cA, cB, cC int64
	var cD, bu, cE, cF, cG, o, bv, bw, d, cH, cI, cJ, J, cK, K, e float64
	var L, cL, N, f, bx float64
	_, _, _, _, _, _ = bD, bI, bL, bR, bW, bZ
	by = m.G0
	b = by - 80
	m.G0 = b
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
x:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce&4294967167 != 67 {
		goto y
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
z:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ck
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ba == 195 {
		bt = ba
		goto i
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = g + base.I32_trunc_sat_f64_u(cD)
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = h + 6
	if uint32(aq) < 8193 {
		goto A
	}
	ar = 195
	bB = m.G0
	i = bB - 32
	m.G0 = i
	p = aq
j:
	bC = *(*int32)(unsafe.Add(a, _consts[43]))
	if bC != 0 {
		goto B
	}
	Fn2005(m)
	a = m.M
	goto j
y:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn575(m, b+64, b+48)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto z
	}
C:
	return
i:
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cE))))
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 != 1 {
		goto D
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = cF
E:
	V = 0
	bv = float64(0)
	if base.F64_gt(o, bv)|base.F64_lt(o, bv) != 1 {
		c = V
		goto a
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d = o
		goto F
	}
	bw = base.F64_trunc(o)
	if base.F64_eq(bw, float64(0)) != 0 {
		c = V
		goto a
	}
	d = bw
F:
	if base.F64_le(d, float64(0)) != 0 {
		c = V
		goto a
	}
	if base.F64_ge(d, base.F64_convert_i32_s(aF)) != 0 {
		c = aF
		goto a
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto k
	}
	c = base.I32_trunc_sat_f64_s(d)
a:
	if base.I32_wrap_i64(bt) != 0 {
		goto l
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cH) != 0 {
		goto l
	}
	bx = float64(-1)
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 80
	return
e:
	if h < 1 {
		goto m
	}
	az = 4
	T = ap + az
	U = r + g + az
	aA = h
H:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(aB) <= 255 {
		goto I
	}
	ao = 0
	bu = float64(0)
J:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l2))) = bu
	bt = ao
	goto i
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[92]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[5]))))
	Q = au * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if uint32(bM) <= uint32(x) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))) = x + av
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = 195
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(x)>>4)))) = uint8(bO)
	r = x
	goto e
L:
	r = at
	goto e
M:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	cp = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cp) >> 20)
	bK = *(*int32)(unsafe.Add(a, _consts[95]))
	bL = Fn1975(m, bK, 33561946, i)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = w + as
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(w)>>4)))) = uint8(ar)
	at = w
	goto n
B:
	bD = 0
	cl = *(*int64)(unsafe.Add(a, _consts[96]))
	cm = *(*int64)(unsafe.Add(a, _consts[97]))
	bb = cl + cm
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cn = *(*int64)(unsafe.Add(a, _consts[99]))
	if cn < 51 {
		ak = ai
		goto O
	}
	co = *(*int64)(unsafe.Add(a, _consts[100]))
	bc = co << 1
	bd = 134217728
	if bc < bd {
		goto P
	}
	aj = bd
Q:
	if ai < aj {
		goto R
	}
	be = ai
S:
	ak = be
O:
	bf = 134217728
	bg = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bg) < uint64(bf) {
		goto T
	}
	H = 0
U:
	bh = 1048576
	if uint64(bh) < uint64(H) {
		goto V
	}
	bi = bh
W:
	if uint64(H) < uint64(ak) {
		goto X
	}
	bj = ak
Y:
	if bb < bj {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, bb)
	a = m.M
Z:
	if uint32(p) < 8193 {
		goto aa
	}
	bE = Fn2025(m, p, ar)
	a = m.M
	at = bE
	goto n
P:
	aj = bc
	goto Q
R:
	be = aj
	goto S
T:
	H = int64(uint64(bf-bg) >> 2)
	goto U
V:
	bi = H
	goto W
X:
	bj = bi
	goto Y
aa:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[92]))))
	bF = Fn2023(m, O)
	a = m.M
	if bF == 0 {
		goto M
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[5]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(bG) <= uint32(w) {
		p = as
		goto j
	}
	goto N
K:
	aw = 195
	bP = m.G0
	j = bP - 32
	m.G0 = j
	q = av
o:
	bQ = *(*int32)(unsafe.Add(a, _consts[43]))
	if bQ != 0 {
		goto ab
	}
	Fn2005(m)
	a = m.M
	goto o
ac:
	r = ay
	goto e
ad:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bX
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cu = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cu) >> 20)
	bY = *(*int32)(unsafe.Add(a, _consts[95]))
	bZ = Fn1975(m, bY, 33561946, j)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = j + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = y + ax
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(y)>>4)))) = uint8(aw)
	ay = y
	goto p
ab:
	bR = 0
	cq = *(*int64)(unsafe.Add(a, _consts[96]))
	cr = *(*int64)(unsafe.Add(a, _consts[97]))
	bk = cq + cr
	al = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cs = *(*int64)(unsafe.Add(a, _consts[99]))
	if cs < 51 {
		an = al
		goto af
	}
	ct = *(*int64)(unsafe.Add(a, _consts[100]))
	bl = ct << 1
	bm = 134217728
	if bl < bm {
		goto ag
	}
	am = bm
ah:
	if al < am {
		goto ai
	}
	bn = al
aj:
	an = bn
af:
	bo = 134217728
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bp) < uint64(bo) {
		goto ak
	}
	I = 0
al:
	bq = 1048576
	if uint64(bq) < uint64(I) {
		goto am
	}
	br = bq
an:
	if uint64(I) < uint64(an) {
		goto ao
	}
	bs = an
ap:
	if bk < bs {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, bk)
	a = m.M
aq:
	if uint32(q) < 8193 {
		goto ar
	}
	bS = Fn2025(m, q, aw)
	a = m.M
	ay = bS
	goto p
ag:
	am = bl
	goto ah
ai:
	bn = am
	goto aj
ak:
	I = int64(uint64(bo-bp) >> 2)
	goto al
am:
	br = I
	goto an
ao:
	bs = br
	goto ap
ar:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[92]))))
	bT = Fn2023(m, R)
	a = m.M
	if bT == 0 {
		goto ad
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(bU) <= uint32(y) {
		q = ax
		goto o
	}
	goto ae
m:
	aD = 0
	if aD < h {
		goto as
	}
	aE = aD
at:
	*(*int32)(unsafe.Add(a, uint32(g+r))) = aE
	ao = 195
	bu = base.F64_convert_i32_u(r)
	goto J
I:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	aC = aA + -1
	if aC != 0 {
		T = T + 2
		U = U + 1
		aA = aC
		goto H
	}
	goto m
as:
	aE = h
	goto at
D:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	Fn749(m, b+64, b+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto C
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+64))
	o = cG
	goto E
k:
	if base.F64_lt(d, float64(0)) != 0 {
		goto au
	}
	aG = 2147483647
av:
	if base.F64_ne(d, d) != 0 {
		goto aw
	}
	aH = aG
ax:
	c = aH
	goto a
au:
	aG = -2147483648
	goto av
aw:
	aH = 0
	goto ax
l:
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = g + base.I32_trunc_sat_f64_u(cJ)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != -1 {
		Z = aJ
		goto ay
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	aK = b + 16
	J = float64(0)
	b2 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*float64)(unsafe.Add(a, uint32(aK)))
	z = aL + base.I32_trunc_sat_f64_u(cK)
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aL+(b3-A)+-4)))
	if B < b2 {
		e = J
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if -1 < aM {
		Y = aM
		goto q
	}
	cz = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	s = base.I32_wrap_i64(cz)
	if 83 <= s {
		goto az
	}
	t = 1
f:
	W = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if -1 < W {
		goto aA
	}
	if B < A {
		e = J
		goto c
	}
	K = base.F64_floor(base.F64_div(base.F64_convert_i32_s(B-A), base.F64_convert_i32_u(t)))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto r
	}
	X = base.I32_trunc_sat_f64_s(K)
aB:
	if X < 0 {
		e = J
		goto c
	}
	Y = X
q:
	e = base.F64_convert_i32_u(Y)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aP = base.I32_trunc_sat_f64_s(e)
aC:
	Z = aP
ay:
	aQ = g + base.I32_trunc_sat_f64_u(cI)
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != -1 {
		k = aR
		goto aD
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	L = float64(0)
	b6 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*float64)(unsafe.Add(a, uint32(b)))
	C = aS + base.I32_trunc_sat_f64_u(cL)
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aS+(b7-D)+-4)))
	if E < b6 {
		f = L
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < aT {
		ac = aT
		goto t
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	u = base.I32_wrap_i64(cC)
	if 83 <= u {
		goto aE
	}
	v = 1
g:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 < aa {
		goto aF
	}
	if E < D {
		f = L
		goto d
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(v)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ab = base.I32_trunc_sat_f64_s(N)
aG:
	if ab < 0 {
		f = L
		goto d
	}
	ac = ab
t:
	f = base.F64_convert_i32_u(ac)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aW = base.I32_trunc_sat_f64_s(f)
aH:
	k = aW
aD:
	F = -1
	if Z-c < k {
		n = F
		goto b
	}
	if k != 0 {
		goto aI
	}
	n = c
b:
	bx = base.F64_convert_i32_s(n)
	goto G
az:
	if !(85 <= uint32(s)) {
		t = 2
		goto f
	}
	if !(87 <= uint32(s)) {
		t = 4
		goto f
	}
	if s == 90 {
		goto aJ
	}
	aN = 8
aK:
	if s == 89 {
		goto aL
	}
	aO = aN
aM:
	t = aO
	goto f
aJ:
	aN = 4
	goto aK
aL:
	aO = 2
	goto aM
r:
	b4 = Fn1990(m, K)
	a = m.M
	X = b4
	goto aB
aA:
	if W*t+A <= B {
		Y = W
		goto q
	}
	e = J
	goto c
s:
	b5 = Fn1990(m, e)
	a = m.M
	aP = b5
	goto aC
aE:
	if !(85 <= uint32(u)) {
		v = 2
		goto g
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto g
	}
	if u == 90 {
		goto aN
	}
	aU = 8
aO:
	if u == 89 {
		goto aP
	}
	aV = aU
aQ:
	v = aV
	goto g
aN:
	aU = 4
	goto aO
aP:
	aV = 2
	goto aQ
u:
	b8 = Fn1990(m, N)
	a = m.M
	ab = b8
	goto aG
aF:
	if aa*v+D <= E {
		ac = aa
		goto t
	}
	f = L
	goto d
v:
	b9 = Fn1990(m, f)
	a = m.M
	aW = b9
	goto aH
aI:
	aX = Z - k
	if aX < c {
		n = F
		goto b
	}
	aY = 4
	ad = aI + aY
	aZ = ad + aX
	a0 = aQ + aY
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ae = ad + c
aR:
	a1 = aZ + 1 - ae
	af = 0
	if a1 == af {
		l = af
		goto h
	}
	G = ae
	a2 = a1
aS:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cb == ca&255 {
		goto aT
	}
	a3 = a2 + -1
	if a3 == 0 {
		l = af
		goto h
	}
	G = G + 1
	a2 = a3
	goto aS
w:
	n = F
	goto b
aU:
	if l == 0 {
		n = F
		goto b
	}
	if k == 0 {
		goto aV
	}
	ag = l
	ah = a0
	a4 = k
aW:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a5 = cc - cd
	if a5 != 0 {
		a8 = a5
		goto aX
	}
	a6 = 1
	a7 = a4 + -1
	if a7 != 0 {
		ag = ag + a6
		ah = ah + a6
		a4 = a7
		goto aW
	}
aV:
	a8 = 0
aX:
	if a8 != 0 {
		goto aY
	}
	n = l - ad
	goto b
h:
	goto aU
aT:
	l = G
	goto h
aY:
	a9 = l + 1
	if uint32(a9) <= uint32(aZ) {
		ae = a9
		goto aR
	}
	goto w
	goto w
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var be, b, bf, bg, bh, bi, G, af, g, ag, ah, bj, h, k, bk, bl int32
	var bm, H, bn, ai, I, s, bo, bp, aj, bq, br, bs, bt, ak, al, J int32
	var t, bu, bv, bw, am, bx, i, l, by, bz, bA, K, bB, an, L, u int32
	var bC, bD, ao, bE, bF, bG, bH, n, ap, N, O, aq, ar, as, at, au int32
	var v, w, P, av, aw, bI, ax, x, bJ, y, z, ay, o, az, aA, p int32
	var Q, bK, R, S, bL, aB, q, aC, aD, aE, j, aF, aG, aH, aI, T int32
	var A, U, V, aJ, bM, bN, aK, aL, aM, aN int32
	var aO, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aP, bZ, b0, aQ int64
	var W, b1, b2, aR, aS, X, aT, Y, aU, aV, B, aW, aX, aY, b3, b4 int64
	var b5, aZ, Z, b6, b7, a0, a1, aa, a2, ab, a3, a4, C, a5, a6, a7 int64
	var b8, ac, a8, b9, ca, cb int64
	var d, ad, a9, ba, e, bb, ae, bc, D, cc, E, cd, F, c, bd, f float64
	var r float64
	_, _, _, _, _, _ = bl, bq, bt, bz, bE, bH
	be = m.G0
	b = be - 64
	m.G0 = b
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf != 0 {
		goto r
	}
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l3))) = aO
r:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO&4294967167 != 67 {
		goto s
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
t:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bU
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh != 1 {
		goto u
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
v:
	d = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(d, d) != 0 {
		goto w
	}
	e = math.Float64frombits(uint64(0x7ff0000000000000))
a:
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aP == 195 {
		bc = bb
		a8 = aP
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	af = G + base.I32_trunc_sat_f64_u(bb)
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = g + 6
	if uint32(ag) < 8193 {
		goto x
	}
	ah = 195
	bj = m.G0
	h = bj - 32
	m.G0 = h
	k = ag
g:
	bk = *(*int32)(unsafe.Add(a, _consts[43]))
	if bk != 0 {
		goto y
	}
	Fn2005(m)
	a = m.M
	goto g
s:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	Fn575(m, b+48, b+32)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		goto t
	}
z:
	return
u:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	Fn749(m, b+48, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto z
	}
	goto v
w:
	ad = float64(0)
	if base.F64_gt(d, ad)|base.F64_lt(d, ad) != 1 {
		e = ad
		goto a
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		e = d
		goto a
	}
	a9 = float64(0)
	ba = base.F64_trunc(d)
	if base.F64_eq(ba, a9) != 0 {
		e = a9
		goto a
	}
	e = ba
	goto a
f:
	v = base.I32_trunc_sat_f64_u(bc)
	D = float64(-1)
	if base.I32_wrap_i64(a8) != 0 {
		goto A
	}
	if v == 0 {
		r = D
		goto b
	}
A:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = base.I32_trunc_sat_f64_u(cc)
	av = *(*int32)(unsafe.Add(a, uint32(w+P)))
	aw = *(*int32)(unsafe.Add(a, uint32(w+v)))
	if aw != -1 {
		q = aw
		goto B
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	E = float64(0)
	bI = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, uint32(b)))
	x = ax + base.I32_trunc_sat_f64_u(cd)
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = *(*int32)(unsafe.Add(a, uint32(ax+(bJ-y)+-4)))
	if z < bI {
		c = E
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if -1 < ay {
		S = ay
		goto h
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_wrap_i64(cb)
	if 83 <= o {
		goto C
	}
	p = 1
d:
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if -1 < Q {
		goto D
	}
	if z < y {
		c = E
		goto c
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(z-y), base.F64_convert_i32_u(p)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto i
	}
	R = base.I32_trunc_sat_f64_s(F)
E:
	if R < 0 {
		c = E
		goto c
	}
	S = R
h:
	c = base.F64_convert_i32_u(S)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aB = base.I32_trunc_sat_f64_s(c)
F:
	q = aB
B:
	if av < q {
		r = D
		goto b
	}
	aC = av - q
	if base.F64_lt(e, base.F64_convert_i32_s(aC)) == 0 {
		j = aC
		goto k
	}
	bd = float64(0)
	if base.F64_lt(e, bd) != 0 {
		goto G
	}
	f = e
H:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto l
	}
	j = base.I32_trunc_sat_f64_s(f)
k:
	if j < 0 {
		r = D
		goto b
	}
	aF = 2147483647
	if uint32(v) < uint32(aF) {
		goto I
	}
	aG = aF
J:
	aH = 2147483647
	if uint32(P) < uint32(aH) {
		goto K
	}
	aI = aH
L:
	T = j + aI + w + 4
	A = j
M:
	if q < 1 {
		aM = j
		goto N
	}
	U = T
	V = aG + w + 4
	aJ = q
O:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bM != bN {
		goto P
	}
	aK = 1
	aL = aJ + -1
	if aL != 0 {
		U = U + aK
		V = V + aK
		aJ = aL
		goto O
	}
	aM = A
N:
	r = base.F64_convert_i32_u(aM)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 64
	return
e:
	if g < 1 {
		goto m
	}
	ap = 4
	N = af + ap
	O = n + G + ap
	aq = g
Q:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32(ar) <= 255 {
		goto R
	}
	ae = float64(0)
	ac = 0
S:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ac
	*(*float64)(unsafe.Add(a, uint32(l2))) = ae
	bc = ae
	a8 = ac
	goto f
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[92]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[5]))))
	J = ak * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	if uint32(bu) <= uint32(t) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = t + al
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(t)>>4)))) = uint8(bw)
	n = t
	goto e
U:
	n = aj
	goto e
V:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	b3 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(b3) >> 20)
	bs = *(*int32)(unsafe.Add(a, _consts[95]))
	bt = Fn1975(m, bs, 33561946, h)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = s + ai
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(s)>>4)))) = uint8(ah)
	aj = s
	goto n
y:
	bl = 0
	bZ = *(*int64)(unsafe.Add(a, _consts[96]))
	b0 = *(*int64)(unsafe.Add(a, _consts[97]))
	aQ = bZ + b0
	W = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	b1 = *(*int64)(unsafe.Add(a, _consts[99]))
	if b1 < 51 {
		Y = W
		goto X
	}
	b2 = *(*int64)(unsafe.Add(a, _consts[100]))
	aR = b2 << 1
	aS = 134217728
	if aR < aS {
		goto Y
	}
	X = aS
Z:
	if W < X {
		goto aa
	}
	aT = W
ab:
	Y = aT
X:
	aU = 134217728
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(aV) < uint64(aU) {
		goto ac
	}
	B = 0
ad:
	aW = 1048576
	if uint64(aW) < uint64(B) {
		goto ae
	}
	aX = aW
af:
	if uint64(B) < uint64(Y) {
		goto ag
	}
	aY = Y
ah:
	if aQ < aY {
		goto ai
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, aQ)
	a = m.M
ai:
	if uint32(k) < 8193 {
		goto aj
	}
	bm = Fn2025(m, k, ah)
	a = m.M
	aj = bm
	goto n
Y:
	X = aR
	goto Z
aa:
	aT = X
	goto ab
ac:
	B = int64(uint64(aU-aV) >> 2)
	goto ad
ae:
	aX = B
	goto af
ag:
	aY = aX
	goto ah
aj:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[92]))))
	bn = Fn2023(m, H)
	a = m.M
	if bn == 0 {
		goto V
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[5]))))
	I = H * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if uint32(bo) <= uint32(s) {
		k = ai
		goto g
	}
	goto W
T:
	am = 195
	bx = m.G0
	i = bx - 32
	m.G0 = i
	l = al
o:
	by = *(*int32)(unsafe.Add(a, _consts[43]))
	if by != 0 {
		goto ak
	}
	Fn2005(m)
	a = m.M
	goto o
al:
	n = ao
	goto e
am:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bF
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	b8 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(b8) >> 20)
	bG = *(*int32)(unsafe.Add(a, _consts[95]))
	bH = Fn1975(m, bG, 33561946, i)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6]))) = u + an
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(u)>>4)))) = uint8(am)
	ao = u
	goto p
ak:
	bz = 0
	b4 = *(*int64)(unsafe.Add(a, _consts[96]))
	b5 = *(*int64)(unsafe.Add(a, _consts[97]))
	aZ = b4 + b5
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	b6 = *(*int64)(unsafe.Add(a, _consts[99]))
	if b6 < 51 {
		ab = Z
		goto ao
	}
	b7 = *(*int64)(unsafe.Add(a, _consts[100]))
	a0 = b7 << 1
	a1 = 134217728
	if a0 < a1 {
		goto ap
	}
	aa = a1
aq:
	if Z < aa {
		goto ar
	}
	a2 = Z
as:
	ab = a2
ao:
	a3 = 134217728
	a4 = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(a4) < uint64(a3) {
		goto at
	}
	C = 0
au:
	a5 = 1048576
	if uint64(a5) < uint64(C) {
		goto av
	}
	a6 = a5
aw:
	if uint64(C) < uint64(ab) {
		goto ax
	}
	a7 = ab
ay:
	if aZ < a7 {
		goto az
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, aZ)
	a = m.M
az:
	if uint32(l) < 8193 {
		goto aA
	}
	bA = Fn2025(m, l, am)
	a = m.M
	ao = bA
	goto p
ap:
	aa = a0
	goto aq
ar:
	a2 = aa
	goto as
at:
	C = int64(uint64(a3-a4) >> 2)
	goto au
av:
	a6 = C
	goto aw
ax:
	a7 = a6
	goto ay
aA:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[92]))))
	bB = Fn2023(m, K)
	a = m.M
	if bB == 0 {
		goto am
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[5]))))
	L = K * 12
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	if uint32(bC) <= uint32(u) {
		l = an
		goto o
	}
	goto an
m:
	at = 0
	if at < g {
		goto aB
	}
	au = at
aC:
	*(*int32)(unsafe.Add(a, uint32(G+n))) = au
	ae = base.F64_convert_i32_u(n)
	ac = 195
	goto S
R:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ar)
	as = aq + -1
	if as != 0 {
		N = N + 2
		O = O + 1
		aq = as
		goto Q
	}
	goto m
aB:
	au = g
	goto aC
C:
	if !(85 <= uint32(o)) {
		p = 2
		goto d
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto d
	}
	if o == 90 {
		goto aD
	}
	az = 8
aE:
	if o == 89 {
		goto aF
	}
	aA = az
aG:
	p = aA
	goto d
aD:
	az = 4
	goto aE
aF:
	aA = 2
	goto aG
i:
	bK = Fn1990(m, F)
	a = m.M
	R = bK
	goto E
D:
	if Q*p+y <= z {
		S = Q
		goto h
	}
	c = E
	goto c
j:
	bL = Fn1990(m, c)
	a = m.M
	aB = bL
	goto F
l:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aH
	}
	aD = 2147483647
aI:
	if base.F64_ne(f, f) != 0 {
		goto aJ
	}
	aE = aD
aK:
	j = aE
	goto k
G:
	f = bd
	goto H
aH:
	aD = -2147483648
	goto aI
aJ:
	aE = 0
	goto aK
I:
	aG = v
	goto J
K:
	aI = P
	goto L
q:
	r = D
	goto b
P:
	aN = -1
	if 0 < A {
		T = T + aN
		A = A + aN
		goto M
	}
	goto q
	goto q
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, s, O, P, Q, t, R, u, v, w, f, j, k, S, T, x float64
	var U, y, c float64
	var V, b, e, W, X, Y, Z, z, aa, ab, A, B, C, ac, h, ad int32
	var l, D, E, F, G, ae, H, n, af, ag, ah, I, ai, aj, ak int32
	var o, J, al, am, an, ao, ap, aq, ar, p, K, L, i, d, as, at int64
	var au, N, av, aw, ax, ay, az, aA, aB, q, aC, r int64
	_, _ = ac, ad
	g = float64(0)
	V = m.G0
	b = V - 160
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = base.I32_wrap_i64(o)
	if e&-129 == 67 {
		c = g
		goto a
	}
	if e < 6 {
		c = g
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(s) == 0) != 0 {
		c = g
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto e
	}
	if J != 7 {
		goto j
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto e
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	if e == 7 {
		goto f
	}
	if e != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn664(m, b+128, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	p = ao
	t = P
l:
	if base.I32_wrap_i64(p) != 0 {
		L = p
		u = t
		goto m
	}
n:
	Fn1039(m, b+96, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		c = g
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+96))
	L = K
	u = R
m:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	d = L
	f = u
o:
	B = base.I32_trunc_sat_f64_u(f)
	if d != 7 {
		goto p
	}
	if B == 0 {
		c = w
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = f
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	C = Fn2106(m, b+48, b+32)
	a = m.M
	if C != 2 {
		H = C
		goto g
	}
	ac = base.B2i32(i&4294967295 == 2)
	if i&4294967295 == 2 {
		goto q
	}
	j = v
r:
	h = base.I32_wrap_i64(d)
	ad = base.B2i32(h == 2)
	if h == 2 {
		goto s
	}
	l = h
t:
	if h == 2 {
		goto u
	}
	k = f
v:
	if i&4294967295 == 2 {
		goto w
	}
	N = i
x:
	D = base.I32_wrap_i64(N)
	if D&-129 != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto c
	}
	E = base.I32_trunc_sat_f64_u(j)
	if E != 0 {
		G = E
		goto i
	}
y:
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 160
	return
e:
	Fn2001(m, 42, 45096)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	z = Z + base.I32_trunc_sat_f64_u(Q)
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = ar
	t = base.F64_convert_i32_s(aa)
	goto l
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn662(m, b+144, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Y != 7 {
		goto n
	}
	goto f
b:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	n = base.I32_wrap_i64(d)
	if n == 7 {
		goto d
	}
	if n != 33 {
		goto z
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn664(m, b+128, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+136))
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	q = ay
	x = S
A:
	if base.I32_wrap_i64(q) != 0 {
		r = q
		y = x
		goto B
	}
C:
	Fn1039(m, b+144, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = aC
	y = U
B:
	if r != 0 {
		d = r
		f = y
		goto o
	}
	c = w
	goto a
g:
	if H == 0 {
		goto c
	}
	c = float64(1)
	goto a
q:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(v))
	goto r
s:
	l = 1
	goto t
u:
	k = base.F64_convert_i32_u(B)
	goto v
i:
	ae = *(*int32)(unsafe.Add(a, uint32(A+G)))
	H = base.B2i32(ae == 0)
	goto g
h:
	if D != 1 {
		goto c
	}
	if l&-129 != 67 {
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_u(k)
	if F == 0 {
		goto y
	}
	G = F
	goto i
w:
	N = 1
	goto x
d:
	T = *(*float64)(unsafe.Add(a, uint32(b)+144))
	I = A + base.I32_trunc_sat_f64_u(T)
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = aB
	x = base.F64_convert_i32_s(ai)
	goto A
z:
	az = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	Fn662(m, b+144, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ah != 7 {
		goto C
	}
	goto d
	goto d
}
func Fn805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, h, k, G, d, l, H, I, e, n, J, K, L, N, O int32
	var o, P, p, Q, q, R, S, r, s, t, u, v, T, U, V, w int32
	var c int32
	var W, X, x, y, i, j float64
	var z, A, Y, Z, aa, ab, B, C, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, g, f, aE, aF, aG, D, E int64
	_, _ = R, S
	F = m.G0
	b = F - 256
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&-129 == 67 {
		goto d
	}
	if h < 6 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != k) == k {
		goto d
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn660(m, b+224, b+208, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		e = d
		goto e
	}
	if d < 6 {
		e = d
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = 0
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(X) != l) == l {
		e = d
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	C = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	Fn660(m, b+224, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = I
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&-129 != 67 {
		goto f
	}
	if e&-129 != 67 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	J = Fn2104(m, b+16, b)
	a = m.M
	c = J
a:
	m.G0 = b + 256
	return c
c:
	return 0
f:
	if n == 4 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 1 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
j:
	if e == 4 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 1 {
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
o:
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l1))) = av
m:
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	o = -1
	P = Fn2104(m, b+112, b+96)
	a = m.M
	if P == o {
		c = o
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	p = 1
	Q = Fn2104(m, b+80, b+64)
	a = m.M
	if Q == p {
		c = p
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	q = Fn2106(m, b+48, b+32)
	a = m.M
	if q != 2 {
		w = q
		goto g
	}
	R = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto p
	}
	i = y
q:
	S = base.B2i32(base.I32_wrap_i64(f) == 2)
	if base.I32_wrap_i64(f) == 2 {
		goto r
	}
	j = x
s:
	if base.I32_wrap_i64(g) == 2 {
		goto t
	}
	D = g
u:
	r = base.I32_wrap_i64(D)
	if base.I32_wrap_i64(f) == 2 {
		goto v
	}
	E = f
w:
	s = base.I32_wrap_i64(E)
	if s&-129 != 67 {
		goto h
	}
	if r != 1 {
		goto h
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto b
	}
	t = base.I32_trunc_sat_f64_u(j)
	if t != 0 {
		v = t
		goto i
	}
	c = 0
	goto a
k:
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn749(m, b+240, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto l
n:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn749(m, b+240, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	goto o
b:
	c = 2
	goto a
g:
	if w == 0 {
		goto b
	}
	c = 0
	goto a
p:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(y))
	goto q
r:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	goto s
t:
	D = 1
	goto u
i:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(U+v)))
	w = base.B2i32(V == T)
	goto g
h:
	if s != 1 {
		goto b
	}
	if r&-129 != 67 {
		goto b
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto b
	}
	u = base.I32_trunc_sat_f64_u(i)
	if u != 0 {
		v = u
		goto i
	}
	c = 0
	goto a
v:
	E = 1
	goto w
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, c, u, v, w, x, y, z, h, l, n, A, B, C, e int64
	var D, E, F, G, H, I, J, K, L, N, o, O, P, p, Q, R int64
	var q, S, T, r, U, V, W, X, i, Y, s int64
	var Z, b, j, aa, ab, t, ac, ad, ae, af, ag, ah, ai int32
	var aj, k, ak, f, al, am, an float64
	d = 0
	Z = m.G0
	b = Z - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == d {
		goto b
	}
	if g != 7 {
		goto h
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto b
	}
h:
	j = base.I32_wrap_i64(g)
	if uint32(j+-1) < 2 {
		goto c
	}
	if j == 195 {
		goto c
	}
	if j != 67 {
		goto i
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1133(m, b+240, b+192, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(h) != 7 {
		e = h
		f = k
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		e = h
		f = k
		goto d
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn660(m, b+320, b+144, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	e = C
	f = ak
d:
	t = base.I32_wrap_i64(e)
	if t != 5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn673(m, b+272, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ae != 0 {
		goto l
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto m
	}
l:
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(am, float64(0)) != 0 {
		goto n
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	p = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn671(m, b+256, b+32, b+16, 1512546099)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 352
	return
b:
	Fn2001(m, 42, 5024)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	goto j
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	if t&-129 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn575(m, b+320, b+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
o:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto g
m:
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn795(m, b+336, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	if i == 0 {
		goto p
	}
	if i != 7 {
		goto f
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		goto f
	}
p:
	goto o
n:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	r = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn671(m, b+256, b+64, b+48, -1892672149)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto g
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, r, s, f, t, P, Q, u, R, S, T, v, w, U, V int32
	var x, i, j, c, y, W, X, z, Y, A, Z, B, C, D, aa, E int32
	var ab, ac, ad, F, G, k, H, I, ae, l, af, ag, ah, ai, aj int32
	var ak, n, al, g, o, am, h float64
	var p, J, K, an, ao, ap, d, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, q, L, N, aA, aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL int64
	_, _, _, _, _ = T, V, W, ag, ai
	O = m.G0
	b = O - 304
	m.G0 = b
	r = -1
	s = 0
k:
	if r == 1 {
		D = s
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f&-129 == 67 {
		goto d
	}
	if f < 6 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = 0
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ak) == t) == t {
		goto l
	}
d:
	Fn2001(m, 42, 40224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 304
	return
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = aj + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ah + -1
	goto b
a:
	ad = int32(m.ExcTag)
	aL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if D != 0 {
		goto n
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(q) != 7 {
		h = o
		e = q
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		h = o
		e = q
		goto e
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn660(m, b+256, b+72, b+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = am
	e = aC
e:
	E = base.I32_wrap_i64(e)
	if E != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	Fn801(m, l0, b+24, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
l:
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(p) != 7 {
		g = n
		d = p
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		g = n
		d = p
		goto g
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn660(m, b+208, b+152, b+136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	g = al
	d = ap
g:
	u = base.I32_wrap_i64(d)
	if u != 5 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = av
	if f != 33 {
		goto s
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn675(m, l0, b+104, b+88)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	if u&-129 == 67 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn575(m, b+192, b+120)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	w = v + 1
	*(*int32)(unsafe.Add(a, _consts[73])) = w
	U = *(*int32)(unsafe.Add(a, _consts[76]))
	if v < U {
		A = w
		goto i
	}
	V = 0
	x = *(*int32)(unsafe.Add(a, _consts[73]))
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if x <= i {
		y = i
		goto t
	}
	j = i
u:
	if j != 0 {
		goto v
	}
	c = 8
w:
	if c < x {
		j = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = c
	y = c
t:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	z = Fn470(m, X, y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[77])) = z
	if z != 0 {
		goto x
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	B = Z + A*164 + -164
	C = b + 172
	if C == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = 0
	goto c
x:
	Y = *(*int32)(unsafe.Add(a, _consts[73]))
	A = Y
	goto i
v:
	c = j << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = h
	if E&-129 == 67 {
		aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn575(m, b+176, b+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
o:
	F = int32(aL)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 172
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 0 {
		goto j
	}
	if H == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae == H {
		goto z
	}
	l = 0
A:
	if l != 0 {
		goto B
	}
	Fn23(m, k, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	r = l
	s = G
	goto k
j:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = I
	goto A
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, P, Q, c, t, R, S, T, u, U, V, v, W, w, X, Y int64
	var Z, aa, ab, ac, x, y, ad, ae, n, af, ag, ah, o, ai, aj int64
	var ak, b, al, z, A, B, C, p, i, am, an, ao, ap, e, aq, D int32
	var j, E, ar, F, g, as, h, G, f, at, au, av, H, aw, ax, ay int32
	var az, q, aA, aB, aC, k, I, r, aD int32
	var aE, l, aF, J, K, L, N, s, O float64
	d = 0
	ak = m.G0
	b = ak - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn860(m, b+256, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	aE = *(*float64)(unsafe.Add(a, uint32(b)+256))
	z = base.I32_trunc_sat_f64_u(aE)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(z)
	A = 0
	B = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[5]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if uint32(am) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = i + C
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(i)>>4)))) = uint8(ao)
	e = i
i:
	aq = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	j = D + e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	E = e + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	base.MemoryFill(m, D+E, int32(0), int32(32))
	ar = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	g = F + z
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if as == ar {
		goto j
	}
	h = A
	l = float64(0)
k:
	if -1 < h {
		f = h
		goto l
	}
	if base.F64_gt(l, float64(0)) != 0 {
		goto m
	}
	G = 0
n:
	f = G
l:
	if 2147483646 < uint32(f) {
		goto f
	}
	if base.F64_ne(l, base.F64_convert_i32_u(f)) != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(at) <= uint32(f) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(au) <= uint32(f) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(F+av+f<<3)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
p:
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	w = v & 4294967295
	if l2 != 2 {
		goto q
	}
	if w != 5 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn2085(m, b+256, e, b)
	a = m.M
a:
	I = h + 1
	if I < h {
		goto r
	}
	r = I
s:
	O = base.F64_convert_i32_s(r)
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(O, base.F64_convert_i32_u(aD)) != 0 {
		h = r
		l = O
		goto k
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = b + 272
	return
b:
	return
h:
	ap = Fn2003(m, C, 72)
	a = m.M
	e = ap
	goto i
m:
	G = -1
	goto n
c:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	goto d
f:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = l
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn656(m, b+208, b+128, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto p
o:
	if c&4398046511104 != 0 {
		H = b + 256
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto d
q:
	if w == 5 {
		goto a
	}
	if l2 != 0 {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn818(m, b+192, b+96, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ay != 0 {
		goto t
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto a
	}
t:
	x = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn671(m, b+256, b+64, b+48, -2091850227)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	if 1 < uint64(n+-1) {
		goto u
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+208))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto a
	}
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn2085(m, b+256, e, b+16)
	a = m.M
	goto a
u:
	if n == 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	q = b + 32
	o = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if o != 1 {
		goto v
	}
	L = *(*float64)(unsafe.Add(a, uint32(q)))
	N = float64(0)
	k = base.F64_gt(L, N) | base.F64_lt(L, N)
e:
	if k == 0 {
		goto a
	}
	goto g
v:
	s = *(*float64)(unsafe.Add(a, uint32(q)))
	if o&-129 == 67 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[0]))
		aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(s))))
		k = base.B2i32(aC != aA)
		goto e
	}
	if o == 4 {
		k = base.F64_ne(s, float64(0))
		goto e
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto e
r:
	r = 2147483647
	goto s
}
func Fn881(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, b, ae, A, B, af, ag, ah, C, ai, D, E, F, s, j int32
	var aj, ak, al, am, d, an, G, k, H, I, c, h, ao, i, J, e int32
	var ap, aq, ar, K, as, L, at, N, t, au, O, l, av, u, aw, P int32
	var v, n, ax, ay, Q, w, R, o, az, aA, S, x, T, p, aB, aC int32
	var q int32
	var U, V, aD, aE, W, f, X, aF, aG, aH, Y, aI, aJ, aK int64
	var aL, aM, Z, r, aa, y, aN, g, z, ab, aO, aP, aQ float64
	_, _ = ac, ae
	ac = 0
	U = 0
	ad = m.G0
	b = ad - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	aD = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	ae = 8
	aE = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	aL = *(*float64)(unsafe.Add(a, _consts[106]))
	W = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	A = Fn2106(m, b+80, b+64)
	a = m.M
	if A != 2 {
		C = A
		goto d
	}
	if W == 2 {
		goto b
	}
	if W&4294967167 != 67 {
		goto b
	}
	B = base.I32_trunc_sat_f64_u(aL)
	if B != 0 {
		goto h
	}
	q = l0
c:
	m.G0 = b + 176
	return q
b:
	*(*int64)(unsafe.Add(a, _consts[107])) = 1
	ai = 0
	aM = *(*float64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, _consts[106])) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	D = base.I32_trunc_sat_f64_u(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	E = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[5]))))
	s = E * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(aj) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = j + F
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(j)>>4)))) = uint8(al)
	d = j
j:
	an = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	k = G + d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	H = d + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	base.MemoryFill(m, G+H, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + D
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao == I {
		O = I
		goto k
	}
	Z = float64(0)
	r = Z
	i = 0
	aa = Z
l:
	if -1 < i {
		e = i
		goto m
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto n
	}
	J = 0
o:
	e = J
m:
	if 2147483646 < uint32(e) {
		goto e
	}
	if base.F64_ne(r, base.F64_convert_i32_u(e)) != 0 {
		goto e
	}
	y = float64(0)
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ap) <= uint32(e) {
		g = y
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aq) <= uint32(e) {
		g = y
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+ar+e<<3)))
	if f == 0 {
		g = y
		goto a
	}
	if 18444492273895866367 < uint64(f) {
		goto p
	}
	g = base.F64_reinterpret_i64(f)
a:
	L = base.I32_trunc_sat_f64_u(g)
	at = *(*int32)(unsafe.Add(a, uint32(c+L)))
	if at != 0 {
		goto q
	}
	z = float64(1)
r:
	N = i + 1
	if N < i {
		goto s
	}
	t = N
t:
	ab = base.F64_convert_i32_s(t)
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(ab, base.F64_convert_i32_u(au)) != 0 {
		r = ab
		i = t
		aa = z
		goto l
	}
	O = base.F64_ne(z, float64(0))
k:
	l = Fn870(m, 8, 0)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c+d)))
	if av != 0 {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, _consts[108]))
	Q = l * 24
	w = base.I32_trunc_sat_f64_u(aO)
v:
	R = c + Q
	o = R + w
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0
x:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l0
	if O == 0 {
		q = l
		goto c
	}
	S = 0
	x = Fn870(m, S, S)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, _consts[108]))
	T = base.I32_trunc_sat_f64_u(aQ)
	p = R + T
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aB != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
z:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	q = l
	goto c
d:
	if C == 0 {
		goto b
	}
	q = l0
	goto c
h:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+B)))
	C = base.B2i32(ah == af)
	goto d
i:
	am = Fn2003(m, F, 72)
	a = m.M
	d = am
	goto j
n:
	J = -1
	goto o
f:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = aN
	goto a
e:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	aF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	aH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn656(m, b+160, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto g
	}
	goto f
p:
	if f&4398046511104 != 0 {
		K = b + 160
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto a
g:
	return 0
q:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(L)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn2085(m, b+160, d, b+16)
	a = m.M
	z = aa
	goto r
s:
	t = 2147483647
	goto t
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	u = Fn877(m, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	P = l * 24
	aP = *(*float64)(unsafe.Add(a, _consts[108]))
	v = base.I32_trunc_sat_f64_u(aP)
	n = c + P + v
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ax != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
B:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	Q = P
	w = v
	goto v
A:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ay*24+v)+16)) = u
	goto B
w:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aA*24+w)+16)) = l0
	goto x
y:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aC*24+T)+16)) = x
	goto z
}
func Fn889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, b, l, G, ah, H, I, n, y, o, J, p, q, K, ai, L int32
	var N, z, r, aj, ak, al, am, i, O, P, s, Q, an, t, g, c int32
	var R, j, ao, ap, aq, S, ar, T, u, U, as, v, w, A, V, W int32
	var X, Y, B, at, au, av, aw, Z, C, ax int32
	var ay, k, D, E, aa, ab, x, d, az, f float64
	var aA, aB, F, h, ac, aC, aD, aE, ad, ae, aF, aG, aH, af, aI, aJ int64
	var aK, aL, e, aM int64
	ag = m.G0
	b = ag - 208
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&-129 == 67 {
		goto d
	}
	if l < 6 {
		goto d
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = base.I32_trunc_sat_f64_u(ay)
	if base.B2i32(l == 7)&base.B2i32(G == 0) != 0 {
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn704(m, b+192, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto f
	}
	n = base.I32_trunc_sat_f64_s(k)
m:
	y = 0
	if y < n {
		goto n
	}
	o = y
o:
	J = 4
	if J < o {
		goto p
	}
	p = J
q:
	if 16777217 <= o {
		goto r
	}
	q = p << 3
	K = q + 16
	if uint32(K) < 8193 {
		goto s
	}
	ai = Fn2003(m, K, 72)
	a = m.M
	i = ai
g:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	s = P + i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	Q = i + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	if q == O {
		goto t
	}
	base.MemoryFill(m, P+Q, int32(0), q)
t:
	if n < 1 {
		goto u
	}
	an = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	g = t + G
	c = an
v:
	switch l + -67 {
	case 0:
		goto h
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto w
	case 5:
		goto x
	case 14:
		goto y
	default:
	}
	if l == 195 {
		goto h
	}
w:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(c)
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn656(m, b+192, b+32, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	az = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = az
	e = aL
a:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn2085(m, b+192, i, b)
	a = m.M
	Z = c + 1
	if Z < c {
		goto z
	}
	C = Z
A:
	if C < n {
		c = C
		goto v
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	m.G0 = b + 208
	return
d:
	Fn2001(m, 42, 5296)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	if base.F64_lt(k, float64(0)) != 0 {
		goto B
	}
	H = 2147483647
C:
	if base.F64_ne(k, k) != 0 {
		goto D
	}
	I = H
E:
	n = I
	goto m
B:
	H = -2147483648
	goto C
D:
	I = 0
	goto E
n:
	o = n
	goto o
p:
	p = o
	goto q
r:
	Fn2070(m, base.I64_extend_i32_u(p))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+23)>>3))+uint32(_consts[92]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[5]))))
	z = L * 12
	r = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if !(uint32(aj) <= uint32(r)) {
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = r + N
		ak = *(*int32)(unsafe.Add(a, _consts[8]))
		al = 72
		*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(r)>>4)))) = uint8(al)
		i = r
		goto g
	}
	am = Fn2003(m, N, 72)
	a = m.M
	i = am
	goto g
h:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(c)
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	Fn697(m, b+192, b+96, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto e
y:
	aa = base.F64_convert_i32_s(c)
	if -1 < c {
		u = c
		goto F
	}
	if base.F64_gt(aa, float64(0)) != 0 {
		goto G
	}
	T = 0
H:
	u = T
F:
	ab = float64(0)
	ad = 0
	if base.F64_ne(aa, base.F64_convert_i32_u(u)) != 0 {
		f = ab
		e = ad
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U != -1 {
		B = U
		goto i
	}
	x = float64(0)
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(t+(as-v)+-4)))
	if w < 0 {
		d = x
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < A {
		goto I
	}
	if w < v {
		d = x
		goto c
	}
	V = w - v
	if 0 <= V {
		W = V
		goto j
	}
	d = x
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto k
	}
	B = base.I32_trunc_sat_f64_s(d)
i:
	if uint32(B) <= uint32(u) {
		f = ab
		e = ad
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t+at+u)+4)))
	f = base.F64_convert_i32_u(au)
	e = 1
	goto a
x:
	D = base.F64_convert_i32_s(c)
	if -1 < c {
		j = c
		goto J
	}
	if base.F64_gt(D, float64(0)) != 0 {
		goto K
	}
	R = 0
L:
	j = R
J:
	if 2147483646 < uint32(j) {
		goto l
	}
	if base.F64_ne(D, base.F64_convert_i32_u(j)) != 0 {
		goto l
	}
	E = float64(0)
	F = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ao) <= uint32(j) {
		f = E
		e = F
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ap) <= uint32(j) {
		f = E
		e = F
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int64)(unsafe.Add(a, uint32(t+aq+j<<3)))
	if h == 0 {
		f = E
		e = F
		goto a
	}
	if 18444492273895866367 < uint64(h) {
		goto M
	}
	f = base.F64_reinterpret_i64(h)
	e = 1
	goto a
K:
	R = -1
	goto L
l:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn656(m, b+192, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto e
M:
	if h&4398046511104 != 0 {
		S = b + 192
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	e = int64(uint64(h)>>43) & 255
	goto a
G:
	T = -1
	goto H
j:
	d = base.F64_convert_i32_u(W)
	goto c
I:
	if w < A+v {
		d = x
		goto c
	}
	W = A
	goto j
k:
	if base.F64_lt(d, float64(0)) != 0 {
		goto N
	}
	X = 2147483647
O:
	if base.F64_ne(d, d) != 0 {
		goto P
	}
	Y = X
Q:
	B = Y
	goto i
N:
	X = -2147483648
	goto O
P:
	Y = 0
	goto Q
z:
	C = 2147483647
	goto A
}
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bN, r, s, t, b, L, e, N, c, j, ax, ay, bO, f, k, bP int32
	var bQ, bR, O, bS, az, P, u, bT, bU, aA, bV, bW, bX, bY, aB, aC int32
	var Q, v, bZ, b0, b1, aD, b2, g, l, b3, b4, b5, R, b6, aE, S int32
	var w, b7, b8, aF, b9, ca, cb, cc, x, aG, aH, aI, aJ, aK, cd, h int32
	var n, ce, cf, cg, T, ch, aL, U, y, ci, cj, aM, ck, cl, cm, cn int32
	var aN, aO, V, z, co, cp, cq, aP, cr, i, o, cs, ct, cu, W, cv int32
	var aQ, X, A, cw, cx, aR, cy, cz, cA, cB, d, aS, aT, aU, Y, aV int32
	var Z, B, C, D, cC, aW, cD, aX, cE, cF, aa, ab, aY, ac, ad, aZ int32
	var cG, a0, a1, a2, ae, a3, af, E, F, G, cH, a4, cI, a5, cJ, cK int32
	var ag, ah, a6, a7, ai, aj, a8, cL, a9, ba, p int32
	var bb, bc, cM, cN, bd, ak, cO, cP, be, bf, al, bg, am, bh, bi, H int64
	var bj, bk, bl, cQ, cR, cS, bm, an, cT, cU, bn, bo, ao, bp, ap, bq int64
	var br, I, bs, bt, bu, cV, cW, cX, bv, aq, cY, cZ, bw, bx, ar, by int64
	var as, bz, bA, J, bB, bC, bD, c0, c1, c2, bE, at, c3, c4, bF, bG int64
	var au, bH, av, bI, bJ, K, bK, bL, bM, c5, aw, q int64
	var c6, c7 float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bQ, bV, bY, b4, b9, cc, cf, ck, cn, ct, cy, cB
	bN = m.G0
	r = bN - 16
	m.G0 = r
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(c7)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	t = base.I32_trunc_sat_f64_u(c6)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = t
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	L = b + t
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = b + s
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	j = e + c
	if bc != 195 {
		goto e
	}
	if bb != 195 {
		goto e
	}
	ax = j + 4
	if uint32(ax) < 8193 {
		goto n
	}
	ay = 195
	bO = m.G0
	f = bO - 32
	m.G0 = f
	k = ax
f:
	bP = *(*int32)(unsafe.Add(a, _consts[43]))
	if bP != 0 {
		goto o
	}
	Fn2005(m)
	a = m.M
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	m.G0 = r + 16
	return
e:
	aI = j << 1
	aJ = aI + 4
	if uint32(aJ) < 8193 {
		goto p
	}
	aK = 67
	cd = m.G0
	h = cd - 32
	m.G0 = h
	n = aJ
g:
	ce = *(*int32)(unsafe.Add(a, _consts[43]))
	if ce != 0 {
		goto q
	}
	Fn2005(m)
	a = m.M
	goto g
c:
	aG = b + x
	*(*int32)(unsafe.Add(a, uint32(aG))) = j
	aH = aG + 4
	if c == 0 {
		goto r
	}
	base.MemoryCopy(m, aH, N+4, c)
r:
	if e == 0 {
		goto s
	}
	base.MemoryCopy(m, aH+c, L+4, e)
s:
	q = 195
	p = x
	goto a
n:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+11)>>3))+uint32(_consts[92]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[5]))))
	Q = aB * 12
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if uint32(bZ) <= uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))) = v + aC
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	b1 = 195
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(v)>>4)))) = uint8(b1)
	x = v
	goto c
u:
	x = aA
	goto c
v:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bW
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	cQ = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(cQ) >> 20)
	bX = *(*int32)(unsafe.Add(a, _consts[95]))
	bY = Fn1975(m, bX, 33561946, f)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = u + az
	bU = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(u)>>4)))) = uint8(ay)
	aA = u
	goto h
o:
	bQ = 0
	cM = *(*int64)(unsafe.Add(a, _consts[96]))
	cN = *(*int64)(unsafe.Add(a, _consts[97]))
	bd = cM + cN
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cO = *(*int64)(unsafe.Add(a, _consts[99]))
	if cO < 51 {
		am = ak
		goto x
	}
	cP = *(*int64)(unsafe.Add(a, _consts[100]))
	be = cP << 1
	bf = 134217728
	if be < bf {
		goto y
	}
	al = bf
z:
	if ak < al {
		goto A
	}
	bg = ak
B:
	am = bg
x:
	bh = 134217728
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bi) < uint64(bh) {
		goto C
	}
	H = 0
D:
	bj = 1048576
	if uint64(bj) < uint64(H) {
		goto E
	}
	bk = bj
F:
	if uint64(H) < uint64(am) {
		goto G
	}
	bl = am
H:
	if bd < bl {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, bd)
	a = m.M
I:
	if uint32(k) < 8193 {
		goto J
	}
	bR = Fn2025(m, k, ay)
	a = m.M
	aA = bR
	goto h
y:
	al = be
	goto z
A:
	bg = al
	goto B
C:
	H = int64(uint64(bh-bi) >> 2)
	goto D
E:
	bk = H
	goto F
G:
	bl = bk
	goto H
J:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[92]))))
	bS = Fn2023(m, O)
	a = m.M
	if bS == 0 {
		goto v
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[5]))))
	P = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	bT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(bT) <= uint32(u) {
		k = az
		goto f
	}
	goto w
t:
	aD = 195
	b2 = m.G0
	g = b2 - 32
	m.G0 = g
	l = aC
i:
	b3 = *(*int32)(unsafe.Add(a, _consts[43]))
	if b3 != 0 {
		goto K
	}
	Fn2005(m)
	a = m.M
	goto i
L:
	x = aF
	goto c
M:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	cV = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cV) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[95]))
	cc = Fn1975(m, cb, 33561946, g)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = w + aE
	b8 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(w)>>4)))) = uint8(aD)
	aF = w
	goto j
K:
	b4 = 0
	cR = *(*int64)(unsafe.Add(a, _consts[96]))
	cS = *(*int64)(unsafe.Add(a, _consts[97]))
	bm = cR + cS
	an = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cT = *(*int64)(unsafe.Add(a, _consts[99]))
	if cT < 51 {
		ap = an
		goto O
	}
	cU = *(*int64)(unsafe.Add(a, _consts[100]))
	bn = cU << 1
	bo = 134217728
	if bn < bo {
		goto P
	}
	ao = bo
Q:
	if an < ao {
		goto R
	}
	bp = an
S:
	ap = bp
O:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(br) < uint64(bq) {
		goto T
	}
	I = 0
U:
	bs = 1048576
	if uint64(bs) < uint64(I) {
		goto V
	}
	bt = bs
W:
	if uint64(I) < uint64(ap) {
		goto X
	}
	bu = ap
Y:
	if bm < bu {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, bm)
	a = m.M
Z:
	if uint32(l) < 8193 {
		goto aa
	}
	b5 = Fn2025(m, l, aD)
	a = m.M
	aF = b5
	goto j
P:
	ao = bn
	goto Q
R:
	bp = ao
	goto S
T:
	I = int64(uint64(bq-br) >> 2)
	goto U
V:
	bt = I
	goto W
X:
	bu = bt
	goto Y
aa:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[92]))))
	b6 = Fn2023(m, R)
	a = m.M
	if b6 == 0 {
		goto M
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	S = R * 12
	w = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(b7) <= uint32(w) {
		l = aE
		goto i
	}
	goto N
d:
	aS = b + d
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	aT = aS + 4
	if bc != 195 {
		goto ab
	}
	if c == 0 {
		goto b
	}
	aU = c & 3
	if uint32(c) < 4 {
		ab = 0
		goto ac
	}
	Y = d
	aV = 0
	Z = s
ad:
	B = b + Y
	C = 4
	D = b + Z
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(D+C))))
	*(*uint16)(unsafe.Add(a, uint32(B+C))) = uint16(cC)
	aW = 6
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	*(*uint16)(unsafe.Add(a, uint32(B+aW))) = uint16(cD)
	aX = 8
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(D+aW))))
	*(*uint16)(unsafe.Add(a, uint32(B+aX))) = uint16(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(D+7))))
	*(*uint16)(unsafe.Add(a, uint32(B+10))) = uint16(cF)
	aa = aV + C
	if c&-4 != aa {
		Y = Y + aX
		aV = aa
		Z = Z + C
		goto ad
	}
	if aU == 0 {
		goto b
	}
	ab = aa
ac:
	aY = 4
	ac = ab + s + b + aY
	ad = d + ab<<1 + b + aY
	aZ = aU
ae:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(cG)
	a0 = aZ + -1
	if a0 != 0 {
		ac = ac + 1
		ad = ad + 2
		aZ = a0
		goto ae
	}
b:
	if bb != 195 {
		goto af
	}
	aw = 67
	if e == 0 {
		q = aw
		p = d
		goto a
	}
	a2 = e & 3
	if uint32(e) < 4 {
		ah = 0
		goto ag
	}
	ae = d + c<<1
	a3 = 0
	af = t
ah:
	E = b + ae
	F = 4
	G = b + af
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(G+F))))
	*(*uint16)(unsafe.Add(a, uint32(E+F))) = uint16(cH)
	a4 = 6
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*uint16)(unsafe.Add(a, uint32(E+a4))) = uint16(cI)
	a5 = 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(G+a4))))
	*(*uint16)(unsafe.Add(a, uint32(E+a5))) = uint16(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*uint16)(unsafe.Add(a, uint32(E+10))) = uint16(cK)
	ag = a3 + F
	if e&-4 != ag {
		ae = ae + a5
		a3 = ag
		af = af + F
		goto ah
	}
	if a2 == 0 {
		q = aw
		p = d
		goto a
	}
	ah = ag
ag:
	a6 = 1
	a7 = 4
	ai = d + ah<<(uint(a6)%32) + c<<(uint(a6)%32) + b + a7
	aj = ah + t + b + a7
	a8 = a2
ai:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(cL)
	a9 = a8 + -1
	if a9 != 0 {
		ai = ai + 2
		aj = aj + 1
		a8 = a9
		goto ai
	}
	q = aw
	p = d
	goto a
p:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI+11)>>3))+uint32(_consts[92]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[5]))))
	V = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	co = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	if uint32(co) <= uint32(z) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6]))) = z + aO
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	cq = 67
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(cq)
	d = z
	goto d
ak:
	d = aM
	goto d
al:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cl
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	c0 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(c0) >> 20)
	cm = *(*int32)(unsafe.Add(a, _consts[95]))
	cn = Fn1975(m, cm, 33561946, h)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6]))) = y + aL
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(y)>>4)))) = uint8(aK)
	aM = y
	goto k
q:
	cf = 0
	cW = *(*int64)(unsafe.Add(a, _consts[96]))
	cX = *(*int64)(unsafe.Add(a, _consts[97]))
	bv = cW + cX
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cY = *(*int64)(unsafe.Add(a, _consts[99]))
	if cY < 51 {
		as = aq
		goto an
	}
	cZ = *(*int64)(unsafe.Add(a, _consts[100]))
	bw = cZ << 1
	bx = 134217728
	if bw < bx {
		goto ao
	}
	ar = bx
ap:
	if aq < ar {
		goto aq
	}
	by = aq
ar:
	as = by
an:
	bz = 134217728
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bA) < uint64(bz) {
		goto as
	}
	J = 0
at:
	bB = 1048576
	if uint64(bB) < uint64(J) {
		goto au
	}
	bC = bB
av:
	if uint64(J) < uint64(as) {
		goto aw
	}
	bD = as
ax:
	if bv < bD {
		goto ay
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, bv)
	a = m.M
ay:
	if uint32(n) < 8193 {
		goto az
	}
	cg = Fn2025(m, n, aK)
	a = m.M
	aM = cg
	goto k
ao:
	ar = bw
	goto ap
aq:
	by = ar
	goto ar
as:
	J = int64(uint64(bz-bA) >> 2)
	goto at
au:
	bC = J
	goto av
aw:
	bD = bC
	goto ax
az:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[92]))))
	ch = Fn2023(m, T)
	a = m.M
	if ch == 0 {
		goto al
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	U = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	if uint32(ci) <= uint32(y) {
		n = aL
		goto g
	}
	goto am
aj:
	aP = 67
	cr = m.G0
	i = cr - 32
	m.G0 = i
	o = aO
l:
	cs = *(*int32)(unsafe.Add(a, _consts[43]))
	if cs != 0 {
		goto aA
	}
	Fn2005(m)
	a = m.M
	goto l
aB:
	d = aR
	goto d
aC:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cz
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c5 = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c5) >> 20)
	cA = *(*int32)(unsafe.Add(a, _consts[95]))
	cB = Fn1975(m, cA, 33561946, i)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = i + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = A + aQ
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(A)>>4)))) = uint8(aP)
	aR = A
	goto m
aA:
	ct = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[96]))
	c2 = *(*int64)(unsafe.Add(a, _consts[97]))
	bE = c1 + c2
	at = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	c3 = *(*int64)(unsafe.Add(a, _consts[99]))
	if c3 < 51 {
		av = at
		goto aE
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[100]))
	bF = c4 << 1
	bG = 134217728
	if bF < bG {
		goto aF
	}
	au = bG
aG:
	if at < au {
		goto aH
	}
	bH = at
aI:
	av = bH
aE:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(bJ) < uint64(bI) {
		goto aJ
	}
	K = 0
aK:
	bK = 1048576
	if uint64(bK) < uint64(K) {
		goto aL
	}
	bL = bK
aM:
	if uint64(K) < uint64(av) {
		goto aN
	}
	bM = av
aO:
	if bE < bM {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, bE)
	a = m.M
aP:
	if uint32(o) < 8193 {
		goto aQ
	}
	cu = Fn2025(m, o, aP)
	a = m.M
	aR = cu
	goto m
aF:
	au = bF
	goto aG
aH:
	bH = au
	goto aI
aJ:
	K = int64(uint64(bI-bJ) >> 2)
	goto aK
aL:
	bL = K
	goto aM
aN:
	bM = bL
	goto aO
aQ:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[92]))))
	cv = Fn2023(m, W)
	a = m.M
	if cv == 0 {
		goto aC
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[5]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	cw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	if uint32(cw) <= uint32(A) {
		o = aQ
		goto l
	}
	goto aD
ab:
	a1 = c << 1
	if a1 == 0 {
		goto b
	}
	base.MemoryCopy(m, aT, N+4, a1)
	goto b
af:
	ba = e << 1
	if ba == 0 {
		goto aR
	}
	base.MemoryCopy(m, aT+c<<1, L+4, ba)
aR:
	q = 67
	p = d
	goto a
}
func Fn920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, g, D, E, h, i, j, F, G, H, I int32
	var k, l, J, K, L, N, n, o, p, q, O, P, Q, R, S, T int64
	var U, V, W, X, r, s, t, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai int64
	var aj, ak, d, f, u, v, e, w, x, c, al, am float64
	y = m.G0
	b = y - 336
	m.G0 = b
	k = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Fn656(m, b+304, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if A != 1 {
		goto f
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = aj
g:
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 1 {
		c = f
		goto b
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = d
		goto h
	}
	u = float64(0)
	v = base.F64_trunc(d)
	if base.F64_eq(v, u) != 0 {
		c = u
		goto b
	}
	e = v
h:
	w = float64(0)
	if base.F64_le(e, w) != 0 {
		c = w
		goto b
	}
	x = float64(9.007199254740991e+15)
	if base.F64_gt(e, x) != 0 {
		c = x
		goto b
	}
	c = e
b:
	if l4&33 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(al))))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	if base.F64_gt(c, base.F64_convert_i32_s(D)) == C {
		goto j
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn659(m, b+320, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch l3 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 336
	return
a:
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn749(m, b+320, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = ak
	goto g
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto c
i:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn866(m, b+240, b+16, b, l3, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	goto d
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_s(c)
m:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn866(m, b+240, b+144, b+128, l3, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	r = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(am))+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(G)
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn659(m, b+240, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	h = 2147483647
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	i = h
q:
	j = i
	goto m
n:
	h = -2147483648
	goto o
p:
	i = 0
	goto q
}
func Fn929(m *base.Module) int32 {
	a := m.M
	var H, I, b, c, g, J, p, K, L, q, N, i, r, h, s, O int32
	var P, t, Q, R, S, T, j, U, V, W, X, Y, Z, u, aa, ab int32
	var ac, ad, ae, af, d, k, ag, ah, l, n, ai, aj, ak, al, am, an int32
	var o, v, e, f, w, ao int32
	var x, y, z, A, ap, aq, ar, as, at, au, av, aw, ax float64
	var B, C, D, E, F, G int64
	_, _, _, _, _, _, _, _, _ = H, J, L, U, X, aa, ad, ai, al
	H = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[109]))
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	if g <= c {
		d = -1
		goto c
	}
	x = *(*float64)(unsafe.Add(a, _consts[113]))
	if base.F64_eq(x, float64(0)) != 0 {
		goto e
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, _consts[114]))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(y)+c<<1)+4)))
	i = K
	r = p
	A = y
f:
	switch i + -33 {
	case 0, 2, 3, 4, 5, 9, 10, 11, 13, 25, 26, 27, 28, 29, 30, 31, 61, 63, 93:
		goto g
	default:
	case 7, 8, 12, 14, 58, 60, 90, 91, 92:
		goto h
	case 59:
		goto i
	}
d:
	as = *(*float64)(unsafe.Add(a, _consts[113]))
	if base.F64_eq(as, float64(0)) != 0 {
		goto j
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, _consts[114]))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(at)+c<<1)+4)))
	d = ac
c:
	k = 1
	*(*int32)(unsafe.Add(a, _consts[111])) = k
	if d&-1024 != 55296 {
		e = d
		f = k
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[112]))
	if ah&144 == ag {
		e = d
		f = k
		goto a
	}
	l = 1
	n = c + l
	if g <= n {
		e = d
		f = l
		goto a
	}
	av = *(*float64)(unsafe.Add(a, _consts[113]))
	if base.F64_eq(av, float64(0)) != 0 {
		goto k
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, _consts[114]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(aw)+n<<1)+4)))
	o = ak
l:
	if o&64512 != 56320 {
		e = d
		f = l
		goto a
	}
	v = 2
	*(*int32)(unsafe.Add(a, _consts[111])) = v
	e = d<<10 + o + -56613888
	f = v
a:
	*(*int32)(unsafe.Add(a, _consts[109])) = f + c
	w = e
m:
	m.G0 = b + 96
	return w
n:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = 4678639679489179648
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn902(m, c, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, _consts[114]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(z)+c)+4)))
	i = N
	r = q
	A = z
	goto f
g:
	j = c + 1
	if g <= j {
		goto d
	}
	ap = *(*float64)(unsafe.Add(a, _consts[113]))
	if base.F64_eq(ap, float64(0)) != 0 {
		goto o
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, _consts[114]))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(aq)+j<<1)+4)))
	u = W
p:
	if u == i {
		goto n
	}
	goto d
h:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = 4678634181931040768
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn902(m, c, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = c + 1
	*(*int32)(unsafe.Add(a, _consts[109])) = h
	if g <= h {
		goto q
	}
	s = r + base.I32_trunc_sat_f64_u(A)
	if base.F64_eq(x, float64(0)) != 0 {
		goto r
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(s+h<<1)+4)))
	t = O
s:
	switch t&65535 + -68 {
	case 0, 12, 15, 19, 32, 44, 45, 47, 51:
		goto t
	default:
	}
q:
	*(*int32)(unsafe.Add(a, _consts[109])) = c
	R = Fn928(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	w = R
	goto m
r:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s+h)+4)))
	t = P
	goto s
t:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = 4678627584861274112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn902(m, c, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
o:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, _consts[114]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(ar)+j)+4)))
	u = Z
	goto p
j:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, _consts[114]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(au)+c)+4)))
	d = af
	goto c
k:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, _consts[114]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(ax)+n)+4)))
	o = an
	goto l
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, Q, aI, aJ, aK, c, aL, w, e, R, S, T, aM, f, i int32
	var aN, aO, aP, x, aQ, U, y, k, aR, aS, V, aT, aU, aV, aW, W int32
	var X, z, l, aX, aY, aZ, Y, a0, g, j, a1, a2, a3, A, a4, Z int32
	var B, n, a5, a6, aa, a7, a8, a9, ba, h, ab, ac, C, D, o, p int32
	var q, bb, ad, bc, ae, bd, be, E, F, af, G, H, ag, bf, ah, r int32
	var s, ai, t, I, bg, bh, bi, aj, bj, bk, ak, bl int32
	var bm, bn, bo float64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, al, J, by, bz, am, an, K int64
	var ao, L, ap, aq, u, ar, as, at, bA, bB, bC, au, N, bD, bE, av int64
	var aw, O, ax, P, ay, az, v, aA, aB, aC, bF, bG, bH, d, aD, aE int64
	var aF, bI, aG, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	_, _, _, _, _, _ = aO, aT, aW, a2, a7, ba
	aH = m.G0
	b = aH - 128
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch Q {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto m
	default:
	}
	if Q != 67 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aI
f:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = r + base.I32_trunc_sat_f64_u(bo)
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai < 1 {
		goto n
	}
	t = 0
	I = r
o:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bg) <= uint32(t) {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(bh) <= uint32(t) {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = *(*int64)(unsafe.Add(a, uint32(I+bi)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
d:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	bI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	if aG&4294967167 == 67 {
		goto q
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn575(m, b+96, b+48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if bL&4294967167 == 67 {
		goto r
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	Fn575(m, b+112, b+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
r:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn896(m, l0, b+16, b)
	a = m.M
	ak = t + 1
	if ai != ak {
		t = ak
		I = I + 8
		goto o
	}
n:
	m.G0 = b + 128
	return
s:
	Fn2001(m, 42, 46328)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp&4294967167 != 67 {
		goto t
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
u:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bv
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL != 195 {
		r = c
		goto f
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bn)
	e = *(*int32)(unsafe.Add(a, uint32(c+w)))
	R = e << 1
	S = R + 6
	if uint32(S) < 8193 {
		goto v
	}
	T = 67
	aM = m.G0
	f = aM - 32
	m.G0 = f
	i = S
g:
	aN = *(*int32)(unsafe.Add(a, _consts[43]))
	if aN != 0 {
		goto w
	}
	Fn2005(m)
	a = m.M
	goto g
m:
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto s
	}
	goto b
l:
	Fn2001(m, 42, 46328)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	Fn575(m, b+112, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(c+h))) = e
	if e == 0 {
		goto h
	}
	ab = e & 3
	if uint32(e) < 4 {
		F = 0
		goto x
	}
	ac = 0
	C = h
	D = w
y:
	o = c + C
	p = 4
	q = c + D
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(bb)
	ad = 6
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(o+ad))) = uint16(bc)
	ae = 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(q+ad))))
	*(*uint16)(unsafe.Add(a, uint32(o+ae))) = uint16(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(o+10))) = uint16(be)
	E = ac + p
	if e&-4 != E {
		ac = E
		C = C + ae
		D = D + p
		goto y
	}
	if ab == 0 {
		goto h
	}
	F = E
x:
	af = 4
	G = F + w + c + af
	H = h + F<<1 + c + af
	ag = ab
z:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bf)
	ah = ag + -1
	if ah != 0 {
		G = G + 1
		H = H + 2
		ag = ah
		goto z
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
	r = c
	goto f
v:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+13)>>3))+uint32(_consts[92]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[5]))))
	z = W * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(aX) <= uint32(l) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = l + X
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	aZ = 67
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>4)))) = uint8(aZ)
	h = l
	goto e
B:
	h = V
	goto e
C:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bA = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bA) >> 20)
	aV = *(*int32)(unsafe.Add(a, _consts[95]))
	aW = Fn1975(m, aV, 33561946, f)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = k + U
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(k)>>4)))) = uint8(T)
	V = k
	goto i
w:
	aO = 0
	bw = *(*int64)(unsafe.Add(a, _consts[96]))
	bx = *(*int64)(unsafe.Add(a, _consts[97]))
	al = bw + bx
	J = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	by = *(*int64)(unsafe.Add(a, _consts[99]))
	if by < 51 {
		L = J
		goto E
	}
	bz = *(*int64)(unsafe.Add(a, _consts[100]))
	am = bz << 1
	an = 134217728
	if am < an {
		goto F
	}
	K = an
G:
	if J < K {
		goto H
	}
	ao = J
I:
	L = ao
E:
	ap = 134217728
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(aq) < uint64(ap) {
		goto J
	}
	u = 0
K:
	ar = 1048576
	if uint64(ar) < uint64(u) {
		goto L
	}
	as = ar
M:
	if uint64(u) < uint64(L) {
		goto N
	}
	at = L
O:
	if al < at {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, al)
	a = m.M
P:
	if uint32(i) < 8193 {
		goto Q
	}
	aP = Fn2025(m, i, T)
	a = m.M
	V = aP
	goto i
F:
	K = am
	goto G
H:
	ao = K
	goto I
J:
	u = int64(uint64(ap-aq) >> 2)
	goto K
L:
	as = u
	goto M
N:
	at = as
	goto O
Q:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[92]))))
	aQ = Fn2023(m, x)
	a = m.M
	if aQ == 0 {
		goto C
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	y = x * 12
	k = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(aR) <= uint32(k) {
		i = U
		goto g
	}
	goto D
A:
	Y = 67
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	j = X
j:
	a1 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a1 != 0 {
		goto R
	}
	Fn2005(m)
	a = m.M
	goto j
S:
	h = aa
	goto e
T:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	bF = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bF) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[95]))
	ba = Fn1975(m, a9, 33561946, g)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = g + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = n + Z
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(n)>>4)))) = uint8(Y)
	aa = n
	goto k
R:
	a2 = 0
	bB = *(*int64)(unsafe.Add(a, _consts[96]))
	bC = *(*int64)(unsafe.Add(a, _consts[97]))
	au = bB + bC
	N = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	bD = *(*int64)(unsafe.Add(a, _consts[99]))
	if bD < 51 {
		P = N
		goto V
	}
	bE = *(*int64)(unsafe.Add(a, _consts[100]))
	av = bE << 1
	aw = 134217728
	if av < aw {
		goto W
	}
	O = aw
X:
	if N < O {
		goto Y
	}
	ax = N
Z:
	P = ax
V:
	ay = 134217728
	az = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if uint64(az) < uint64(ay) {
		goto aa
	}
	v = 0
ab:
	aA = 1048576
	if uint64(aA) < uint64(v) {
		goto ac
	}
	aB = aA
ad:
	if uint64(v) < uint64(P) {
		goto ae
	}
	aC = P
af:
	if au < aC {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	Fn2024(m, au)
	a = m.M
ag:
	if uint32(j) < 8193 {
		goto ah
	}
	a3 = Fn2025(m, j, Y)
	a = m.M
	aa = a3
	goto k
W:
	O = av
	goto X
Y:
	ax = O
	goto Z
aa:
	v = int64(uint64(ay-az) >> 2)
	goto ab
ac:
	aB = v
	goto ad
ae:
	aC = aB
	goto af
ah:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[92]))))
	a4 = Fn2023(m, A)
	a = m.M
	if a4 == 0 {
		goto T
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[5]))))
	B = A * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if uint32(a5) <= uint32(n) {
		j = Z
		goto j
	}
	goto U
c:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	goto d
p:
	if d&4398046511104 != 0 {
		aj = b + 112
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
}
func Fn955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, ar, c, d, B, n, C, e, o, D, E, F, G, p, f, H int32
	var q, I, J, K, L, i, r, g, N, O, P, s, t, Q, R, S int32
	var T, U, u, V, j, W, as, X, v, k, at, Y, w, Z, aa, h int32
	var ab, ac, x, l, au, b, ad, ae, av, af, ag, ah, aw, ai, aj, ax int32
	var ak, al, ay, az, aA, am, aB, aC, y, aD, aE, aF, z, aG, aH, an int32
	var aI, aJ, aK int32
	var aL, aM, ao float64
	var aN, aO, aP, aQ, A, aR, aS, ap int64
	aq = 0
	ar = m.G0
	c = ar - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 5 {
		x = aq
		goto c
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_trunc_sat_f64_u(aL)
	C = 2147483647
	if uint32(n) < uint32(C) {
		goto e
	}
	e = C
f:
	o = *(*int32)(unsafe.Add(a, uint32(d+n)))
	if B != 67 {
		goto g
	}
	D = 1
	E = o << (uint(D) % 32)
	if D <= E {
		goto h
	}
	h = 374761393
b:
	ab = (int32(uint32(h)>>15) ^ h) * -2048144777
	ac = (int32(uint32(ab)>>13) ^ ab) * -1028477379
	x = int32(uint32(ac)>>16) ^ ac
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	l = Fn719(m, c+16, c, x, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto i
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(aM)
	ad = d + b
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if av != 0 {
		goto j
	}
	af = d + ae + l*20
	*(*uint8)(unsafe.Add(a, uint32(af)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(af)+8)) = ao
k:
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aw = 0
	ai = *(*int32)(unsafe.Add(a, _consts[43]))
	if ai == aw {
		goto a
	}
	aj = int32(uint32(b) >> 4)
	if uint32(b) < uint32(ai) {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, _consts[45]))
	ak = int32(uint32(b) >> 5)
	al = ax + ak&134217472 + ak&224
	aR = *(*int64)(unsafe.Add(a, uint32(al)))
	aS = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(aj))%64))&(aS^-1) == 0 {
		goto m
	}
l:
	ay = *(*int32)(unsafe.Add(a, _consts[44]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>9)))) = uint8(az)
m:
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aj))))
	if am == 7 {
		goto a
	}
	if am == 246 {
		goto a
	}
	aB = 7
	aC = *(*int32)(unsafe.Add(a, _consts[103]))
	y = int32(uint32(b) >> 13)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+y))))
	switch aD + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = c + 32
	return
e:
	e = n
	goto f
g:
	u = e + o
	if o < 4 {
		v = 374761393
		k = e
		goto p
	}
	V = 374761393
	j = e
q:
	W = j + 4
	as = *(*int32)(unsafe.Add(a, uint32(d+4+j)))
	X = base.I32_rotl(as*-1028477379+V, int32(17)) * 668265263
	if j+8 <= u {
		V = X
		j = W
		goto q
	}
	v = X
	k = W
p:
	if u == k {
		w = v
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+k)+4))
	Y = -1
	w = base.I32_rotl(at&int32(int64(Y<<(uint((u-k)<<3)%32))^int64(Y))*-1028477379+v, int32(17)) * 668265263
r:
	Z = (int32(uint32(w)>>15) ^ w) * -2048144777
	aa = (int32(uint32(Z)>>13) ^ Z) * -1028477379
	x = int32(uint32(aa)>>16) ^ aa
	goto c
h:
	F = E + e
	G = 0
	p = G
	f = e + 2
	H = G
	q = 374761393
s:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+f+2))))
	J = int32(int64(I&255<<(uint(p)%32)) | int64(H))
	K = p + 8
	if K != 32 {
		i = K
		r = J
		g = q
		goto t
	}
	L = 0
	i = L
	r = L
	g = base.I32_rotl(J*-1028477379+q, int32(17)) * 668265263
t:
	N = int32(uint32(I) >> 8)
	if N == 0 {
		s = i
		t = r
		goto u
	}
	O = int32(int64(N<<(uint(i)%32)) | int64(r))
	P = i + 8
	if P == 32 {
		goto v
	}
	s = P
	t = O
u:
	if F <= f {
		goto w
	}
	S = s
	T = t
	U = g
x:
	p = S
	f = f + 2
	H = T
	q = U
	goto s
w:
	if s == 0 {
		h = g
		goto b
	}
	h = base.I32_rotl(t*-1028477379+g, int32(17)) * 668265263
	goto b
v:
	Q = base.I32_rotl(O*-1028477379+g, int32(17)) * 668265263
	R = 0
	if f < F {
		S = R
		T = R
		U = Q
		goto x
	}
	h = Q
	goto b
i:
	return
j:
	ag = d + ae
	ah = l << 3
	*(*float64)(unsafe.Add(a, uint32(ag+ah+l&-8+8))) = ao
	*(*uint8)(unsafe.Add(a, uint32(ag+l+ah&-64))) = uint8(A)
	goto k
d:
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(b)>>4)))) = uint8(aB)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto d
n:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[105]))
	z = aF + y*12
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if aG&8 == aE {
		an = y
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	an = aH
y:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aJ = base.I32_rem_u_s(b-an<<13, aI)
	if aJ == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn956(m *base.Module) int32 {
	b := m.M
	var H, a, j, I, k, l, n, h, d, J, K, L, c, i, o, p int32
	var q, N, O, P, Q, R, S, T, U, V, r int32
	var s, t, u, v, w, W, x, y, z, e, A, X, Y, B, f, C int64
	var Z, aa, D, g, E, ab, ac, F, G, ad, ae, af, ag int64
	_ = S
	H = m.G0
	a = H - 464
	m.G0 = a
	j = *(*int32)(unsafe.Add(b, _consts[115]))
	if j != 0 {
		r = j
		goto b
	}
	I = *(*int32)(unsafe.Add(b, _consts[0]))
	k = int32(*(*uint8)(unsafe.Add(b, _consts[116])))
	l = 7
	n = int32(*(*uint16)(unsafe.Add(b, uint32(k<<1)+uint32(_consts[5]))))
	h = k * 12
	d = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[7])))
	if uint32(J) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[6]))) = d + n
	K = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(d)>>4)))) = uint8(l)
	c = d
d:
	i = I + c
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 281474977103872
	o = c + 16
	p = 2147483647
	if uint32(o) < uint32(p) {
		goto e
	}
	q = p
f:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(b, _consts[115])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	s = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = s
	t = 4678894766186823680
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = t
	u = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	W = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	Fn955(m, a+400, a+240, a+224, a+208, 10)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 4676879361373110272
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	z = 4678892567163568128
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = z
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	A = 4678893666675195904
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	X = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Fn958(m, a+400, a+192, a+176, a+160, a+144, 3)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	B = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	C = 4674608869861752832
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Z = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aa
	Fn955(m, a+400, a+128, a+112, a+96, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	D = 4644759328190889984
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	ab = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	Fn955(m, a+400, a+80, a+64, a+48, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4625196817309499392
	R = *(*int32)(unsafe.Add(b, _consts[117]))
	if R != 0 {
		goto g
	}
	S = Fn954(m)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	G = 4678799108675207168
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = G
	ad = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn955(m, a+400, a+32, a+16, a, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, _consts[115]))
	r = V
b:
	m.G0 = a + 464
	return r
c:
	L = Fn2003(m, n, l)
	b = m.M
	c = L
	goto d
e:
	q = o
	goto f
a:
	return 0
}
func Fn966(m *base.Module) int32 {
	b := m.M
	var K, a, g, L, h, i, j, e, d, N, O, P, c, f, k, l int32
	var n, Q, R, S, T, U, V, W, X, Y, Z, o int32
	var p, q, r, s, t, aa, u, v, w, x, ab, ac, y, z, A, B int64
	var ad, ae, C, D, E, F, af, ag, G, H, ah, ai, aj, ak, I, J int64
	var al, am, an, ao int64
	_ = W
	K = m.G0
	a = K - 496
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[118]))
	if g != 0 {
		o = g
		goto b
	}
	L = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[119])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	N = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	if uint32(N) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6]))) = d + j
	O = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(O+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = L + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474979856384
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[118])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(c)
	p = 4676373586024333312
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = p
	q = 4678887069605429248
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = t
	aa = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
	Fn955(m, a+432, a+272, a+256, a+240, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 4675611624466284544
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = v
	w = 4678888169117057024
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	ab = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ac
	Fn955(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = z
	A = 4678889268628684800
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	ad = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ae
	Fn955(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = D
	E = 4678890368140312576
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	af = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ag
	Fn955(m, a+432, a+128, a+112, a+96, 10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = 4678885970093801472
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ai
	aj = *(*int64)(unsafe.Add(b, _consts[120]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aj
	ak = *(*int64)(unsafe.Add(b, _consts[121]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ak
	Fn955(m, a+432, a+80, a+64, a+48, 2)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4625196817309499392
	V = *(*int32)(unsafe.Add(b, _consts[122]))
	if V != 0 {
		goto g
	}
	W = Fn965(m)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = I
	J = 4678798009163579392
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = J
	al = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ao
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	Fn955(m, a+432, a+32, a+16, a, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, _consts[118]))
	o = Z
b:
	m.G0 = a + 496
	return o
c:
	P = Fn2003(m, j, i)
	b = m.M
	c = P
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn968(m *base.Module) int32 {
	b := m.M
	var I, a, i, J, j, k, l, g, d, K, L, N, c, h, n, o int32
	var p, O, P, Q, R, S, T, U, q int32
	var r, s, t, V, W, X, u, e, v, Y, Z, aa, ab, w, x, y int64
	var f, z, ac, ad, A, B, C, D, ae, af, E, F, G, H, ag, ah int64
	_ = O
	I = m.G0
	a = I - 464
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, _consts[123]))
	if i != 0 {
		q = i
		goto b
	}
	J = *(*int32)(unsafe.Add(b, _consts[0]))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	k = 7
	l = int32(*(*uint16)(unsafe.Add(b, uint32(j<<1)+uint32(_consts[5]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[6])))
	K = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[7])))
	if uint32(K) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[6]))) = d + l
	L = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(L+int32(uint32(d)>>4)))) = uint8(k)
	c = d
d:
	h = J + c
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 281474978283520
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	O = 0
	*(*int32)(unsafe.Add(b, _consts[123])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	r = 4678903562279845888
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = t
	V = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = V
	W = *(*int64)(unsafe.Add(b, _consts[124]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	X = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = r
	Fn955(m, a+416, a+256, a+240, a+224, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 4678904661791473664
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = u
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	v = 4678905761303101440
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = v
	Y = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Z
	aa = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[127]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ab
	Fn958(m, a+416, a+208, a+192, a+176, a+160, 3)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = x
	y = 4678906860814729216
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = y
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	z = 4678907960326356992
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	ac = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ad
	Fn958(m, a+416, a+144, a+128, a+112, a+96, 3)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = 4676845276512649216
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = B
	C = 4678910159349612544
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = D
	ae = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = af
	Fn955(m, a+416, a+80, a+64, a+48, 10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = 4676838679442882560
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = F
	G = 4678909059837984768
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	ag = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ah
	Fn955(m, a+416, a+32, a+16, a, 10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, _consts[123]))
	q = U
b:
	m.G0 = a + 464
	return q
c:
	N = Fn2003(m, l, k)
	b = m.M
	c = N
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn990(m *base.Module) int32 {
	b := m.M
	var J, a, h, K, i, j, k, f, d, L, N, O, c, g, l, n int32
	var o, P, Q, R, S, T, U, V, W, X, Y, p int32
	var q, r, s, t, u, e, Z, v, w, x, y, aa, ab, z, A, B int64
	var C, ac, ad, D, E, ae, af, ag, ah, F, G, ai, aj, ak, al, H int64
	var I, am, an, ao, ap int64
	_ = U
	J = m.G0
	a = J - 512
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[128]))
	if h != 0 {
		p = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[129])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[5]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[6])))
	L = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[7])))
	if uint32(L) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[6]))) = d + k
	N = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(N+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = K + c
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 281474977169408
	l = c + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(b, _consts[128])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(c)
	q = 4676931038419615744
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	r = 4679432977128620032
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = u
	Z = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	Fn958(m, a+432, a+288, a+272, a+256, a+240, 3)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = w
	x = 4679433526884433920
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	aa = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ab
	Fn955(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = A
	B = 4679434076640247808
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	ac = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ad
	Fn955(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = 4679432427372806144
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	ae = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = af
	ag = *(*int64)(unsafe.Add(b, _consts[120]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[121]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ah
	Fn955(m, a+432, a+128, a+112, a+96, 2)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4625196817309499392
	T = *(*int32)(unsafe.Add(b, _consts[130]))
	if T != 0 {
		goto g
	}
	U = Fn989(m)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	G = 4678813402326368256
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	ai = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	Fn955(m, a+432, a+80, a+64, a+48, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = 4674655049350119424
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = I
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	am = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	ao = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	ap = *(*int64)(unsafe.Add(b, _consts[127]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ap
	Fn955(m, a+432, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[128]))
	p = Y
b:
	m.G0 = a + 512
	return p
c:
	O = Fn2003(m, k, j)
	b = m.M
	c = O
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1002(m *base.Module) int32 {
	a := m.M
	var F, b, g, G, h, i, j, e, d, H, I, J, c, f, k, l int32
	var n, K, L, N, O, P, Q, R, S, T, U, o int32
	var p, q, r, s, t, V, u, v, w, x, W, X, y, z, A, Y int64
	var Z, aa, ab, ac, B, C, ad, ae, af, ag, D, E, ah, ai, aj, ak int64
	F = m.G0
	b = F - 464
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[131]))
	if g != 0 {
		o = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if uint32(H) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = d + j
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = G + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474977038336
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[131])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(c)
	p = 4676940934024265728
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	q = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	Fn955(m, b+448, b+240, b+224, b+208, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	w = 4679447820535595008
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn955(m, b+448, b+192, b+176, b+160, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4625196817309499392
	N = *(*int32)(unsafe.Add(a, _consts[133]))
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
	y = 4678821098907762688
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn662(m, b+448, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4644477853214179328
	P = Fn1002(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn724(m, b+384, b+128, b+112, b+96, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = 4678821098907762688
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn955(m, b+448, b+80, b+64, b+48, 10)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	D = 4674646253257097216
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn955(m, b+448, b+32, b+16, b, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[131]))
	o = U
b:
	m.G0 = b + 464
	return o
c:
	J = Fn2003(m, j, i)
	a = m.M
	c = J
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, F, c, d, an, ao, t, g, G, H, I, J, o, K, ap int32
	var aq, L, N, h, u, ar, O, as, P, Q, at, R, p, au, v, w int32
	var q, S, T, av, r, x, s, aw, U, i, V, W, ax, X, Y, ay int32
	var Z, y, az, aA, aa, z, ab, ac, j, ad, aB, aC, A, B, C, aD int32
	var ae, aE, e, aF, af, ag, D, aG, E, aH, aI, aJ int32
	var ah, k, ai, aK, aL, aM, aN, aj, ak, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW int64
	var al, l, aX, n, f, aY, aZ float64
	am = m.G0
	b = am - 176
	m.G0 = b
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(ah) != 7 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(al)
	if F == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + F
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if an != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = al
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	t = ao * 20
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = t + g
	if base.I32_wrap_i64(k) != 5 {
		goto h
	}
	if t < 1 {
		goto a
	}
	H = base.I32_trunc_sat_f64_u(l)
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto i
	}
	J = I
j:
	o = g
k:
	K = c + o
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap != J {
		goto l
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+18))))
	if aq&255 == 5 {
		e = o
		goto b
	}
l:
	L = o + 20
	if L < G {
		o = L
		goto k
	}
a:
	if l4 == 0 {
		goto m
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn2110(m, l0, b+32, base.I32_trunc_sat_f64_u(aZ), l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto n
	}
c:
	m.G0 = b + 176
	return
b:
	if e == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = base.F64_add(base.F64_div(base.F64_convert_i32_s(e-aF), float64(20)), float64(1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto d
	}
	D = base.I32_trunc_sat_f64_s(f)
o:
	if D == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = c + aG + D*20
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(E+-4))))
	if aH&1 != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(E+-12)))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+-3))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	goto c
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&8 != 0 {
		goto p
	}
	if t < 1 {
		goto a
	}
	h = g
q:
	u = c + h
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar != l3 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if O == base.I32_trunc_sat_f64_u(l) {
		e = h
		goto b
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(u+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(O)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	as = Fn2093(m, b+64, b+48)
	a = m.M
	if as != 0 {
		e = h
		goto b
	}
r:
	P = h + 20
	if P < G {
		h = P
		goto q
	}
	goto a
i:
	J = H
	goto j
p:
	if N&32 == 0 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Q = b + 160
	at = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b+112)))
	p = R + base.I32_trunc_sat_f64_u(aX)
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	v = R + au
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	q = w & 31
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = int32(1) << (uint(w) % 32)
	if T < 16 {
		r = at
		goto e
	}
	if 15 < uint32(q) {
		goto t
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(q) % 32))
u:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(n)
e:
	x = int32(int64(v) + int64(int32(20)<<(uint(w)%32)))
	if r == 0 {
		goto v
	}
	base.MemoryFill(m, x, int32(0), r)
v:
	if S < 1 {
		goto w
	}
	s = 0
x:
	aw = *(*int32)(unsafe.Add(a, uint32(v+s*20)))
	U = aw
y:
	i = U & int32(int64(int32(2)<<(uint(q)%32))+int64(int32(-1)))
	if T < 32769 {
		goto z
	}
	V = 2
	W = x + int32(uint32(i)>>(uint(V)%32))*20 + i<<(uint(V)%32)&12
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if ax != 0 {
		goto g
	}
	X = s + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	y = X
A:
	if y != S {
		s = y
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = aj
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aj
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aA = az & 223
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(aA)
s:
	aa = c + g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	ab = int32(int64(aa) + int64(int32(20)<<(uint(z)%32)))
	ac = l3
B:
	j = ac & int32(int64(int32(2)<<(uint(z)%32))+int64(int32(-1)))
	if int32(1)<<(uint(z)%32) < 32769 {
		goto C
	}
	ad = 2
	aB = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(j)>>(uint(ad)%32))*20+j<<(uint(ad)%32)&12)))
	A = aB
D:
	if A == 0 {
		goto a
	}
	B = g + -20 + A*20
	C = c + B
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != l3 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ae == base.I32_trunc_sat_f64_u(l) {
		e = B
		goto b
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	aO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aE = Fn2093(m, b+96, b+80)
	a = m.M
	if aE != 0 {
		e = B
		goto b
	}
E:
	ac = j + 1
	goto B
f:
	av = Fn1990(m, n)
	a = m.M
	r = av
	goto e
t:
	n = base.F64_convert_i32_s(int32(10) << (uint(q) % 32))
	goto u
F:
	Z = s + 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(Z)
	y = Z
	goto A
g:
	U = i + 1
	goto y
z:
	Y = x + i>>3*20 + i<<1&14
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ay == 0 {
		goto F
	}
	goto g
C:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ab+j>>3*20+j<<1&14))))
	A = aC
	goto D
d:
	if base.F64_lt(f, float64(0)) != 0 {
		goto G
	}
	af = 2147483647
H:
	if base.F64_ne(f, f) != 0 {
		goto I
	}
	ag = af
J:
	D = ag
	goto o
G:
	af = -2147483648
	goto H
I:
	ag = 0
	goto J
m:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn671(m, l0, b+16, b, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto c
	}
n:
	return
}
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, v, w, x, Y, Z, aa, ab, ac, ad, y, ae, af, ag, ah, z int64
	var j, A, ai, aj, ak, d, B, k, al, am, an, l, C, ao, ap, aq int64
	var ar, as, at, au, av, aw, D int64
	var ax, b, n, ay, o, az, E, p, F, h, G, H, aA, c, f, aB int32
	var aC, I, J, K, q, aD, aE, aF, aG, L, r, aH, aI, aJ, i, aK int32
	var aL, aM, aN, aO int32
	var aP, aQ, s, N, O, P, Q, R, S, e, T, aR, t, U, V, W float64
	var X, u float64
	g = 0
	ax = m.G0
	b = ax - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n&-129 == 67 {
		goto b
	}
	if n < 6 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aP) == 0) != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay != 6 {
		goto j
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	if o&-129 == 67 {
		goto c
	}
	if o < 6 {
		goto c
	}
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aQ) == 0) != 0 {
		goto c
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn671(m, b+256, b+144, b+128, 1083501751)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	E = b + 224
	p = b + 112
	F = 96
	h = b + F
	G = 1
	H = 0
	y = 0
	aA = m.G0
	c = aA - F
	m.G0 = c
	f = Fn2071(m, H, 6)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = af
	Fn2077(m, f, H, c+48)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ah
	Fn2077(m, f, G, c+32)
	a = m.M
	z = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	Fn2077(m, f, 2, c+16)
	a = m.M
	j = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	s = *(*float64)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	switch aB + -53 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		e = float64(0)
	}
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	I = base.I32_trunc_sat_f64_s(e)
n:
	if I&1 != 0 {
		goto o
	}
	T = base.F64_convert_i32_s(G)
p:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = T
	A = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	Fn2077(m, f, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(f)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	aR = *(*float64)(unsafe.Add(a, uint32(b)+224))
	J = base.I32_trunc_sat_f64_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	q = K + J
	t = float64(0)
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn1135(m, b+192, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aE) < 3 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aF) <= 2 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(K+aG)+16))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
f:
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	if 1 < uint64(k+-1) {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+176))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto g
	}
t:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 272
	return
b:
	Fn2001(m, 42, 44560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn806(m, b+256, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2001(m, 42, 44600)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2001(m, 42, 44648)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	if base.I32_trunc_sat_f64_u(s) == 63800 {
		goto u
	}
	R = float64(0)
v:
	if j == 6 {
		goto w
	}
	S = float64(0)
x:
	e = S
	goto d
m:
	if base.I32_trunc_sat_f64_u(s) == 63848 {
		goto y
	}
	P = float64(0)
z:
	if j == 6 {
		goto A
	}
	Q = float64(0)
B:
	e = Q
	goto d
l:
	if base.I32_trunc_sat_f64_u(s) == 63832 {
		goto C
	}
	N = float64(0)
D:
	if j == 6 {
		goto E
	}
	O = float64(0)
F:
	e = O
	goto d
C:
	N = float64(1)
	goto D
E:
	O = N
	goto F
y:
	P = float64(1)
	goto z
A:
	Q = P
	goto B
u:
	R = float64(1)
	goto v
w:
	S = R
	goto x
i:
	aC = Fn1990(m, e)
	a = m.M
	I = aC
	goto n
o:
	T = float64(4)
	goto p
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	goto f
r:
	if d&4398046511104 != 0 {
		L = b + 256
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
g:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn1160(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = base.F64_add(t, float64(1))
	goto q
s:
	if k == 0 {
		goto g
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	r = b + 64
	l = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if l != 1 {
		goto G
	}
	W = *(*float64)(unsafe.Add(a, uint32(r)))
	X = float64(0)
	i = base.F64_gt(W, X) | base.F64_lt(W, X)
h:
	if i != 0 {
		goto t
	}
	goto g
G:
	u = *(*float64)(unsafe.Add(a, uint32(r)))
	if l&-129 == 67 {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[0]))
		aJ = *(*int32)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(u))))
		i = base.B2i32(aJ != aH)
		goto h
	}
	if l == 4 {
		i = base.F64_ne(u, float64(0))
		goto h
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto h
}
func Fn1301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, x, y, d, z, A, s, X, Y, Z, B, aa int32
	var ab, C, l, D, E, F, G, ac, H, n, ad, o, p, I, h, J int32
	var K, i, t, ae, u, v, af, L, N, ag, ah, ai, aj, ak int32
	var O, e, al, w, P, am, an, ao, ap, aq, Q, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, f int64
	var j, aH, aI, R, k, S, aJ, q, aK, r, c, aL, g float64
	T = m.G0
	b = T - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+192)) < 131073 {
		goto g
	}
	Fn474(m, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W != 1 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch x + -67 {
	case 0:
		goto h
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto p
	case 5:
		goto q
	case 14:
		goto r
	default:
	}
	if x == 195 {
		goto h
	}
p:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn656(m, b+176, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = aL
	f = aG
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2240
	return
a:
	return
h:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	Fn697(m, b+176, b+96, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
o:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn656(m, b+176, b+144, b+128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
r:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto i
	}
	l = base.I32_trunc_sat_f64_u(k)
s:
	Q = 0
	S = float64(0)
	if base.F64_ne(k, base.F64_convert_i32_u(l)) != 0 {
		g = S
		f = Q
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = D + base.I32_trunc_sat_f64_u(aJ)
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != -1 {
		N = F
		goto t
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	G = b + 112
	q = float64(0)
	ac = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(G)))
	n = H + base.I32_trunc_sat_f64_u(aK)
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(H+(ad-o)+-4)))
	if p < ac {
		c = q
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < I {
		v = I
		goto j
	}
	at = *(*int64)(unsafe.Add(a, uint32(G)+8))
	h = base.I32_wrap_i64(at)
	if 83 <= h {
		goto u
	}
	i = 1
f:
	t = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < t {
		goto v
	}
	if p < o {
		c = q
		goto d
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(i)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto k
	}
	u = base.I32_trunc_sat_f64_s(r)
w:
	if u < 0 {
		c = q
		goto d
	}
	v = u
j:
	c = base.F64_convert_i32_u(v)
d:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	L = base.I32_trunc_sat_f64_s(c)
x:
	N = L
t:
	if uint32(N) <= uint32(l) {
		g = S
		f = Q
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D+ag+l)+4)))
	g = base.F64_convert_i32_u(ah)
	f = 1
	goto b
q:
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto m
	}
	d = base.I32_trunc_sat_f64_u(j)
y:
	if 2147483646 < uint32(d) {
		goto n
	}
	if base.F64_ne(j, base.F64_convert_i32_u(d)) != 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(aH)
	s = z + A
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(X) <= uint32(d) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(Y) <= uint32(d) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int64)(unsafe.Add(a, uint32(z+Z+d<<3)))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto z
	}
	g = base.F64_reinterpret_i64(e)
	f = 1
	goto b
m:
	if base.F64_gt(j, float64(0)) != 0 {
		goto A
	}
	y = 0
B:
	d = y
	goto y
A:
	y = -1
	goto B
n:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn656(m, b+176, b+64, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(A)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	am = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn1095(m, b+176, b+32, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
z:
	if e&4398046511104 == 0 {
		goto C
	}
	B = b + 176
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+176))
	R = aI
	w = al
D:
	if base.I32_wrap_i64(w) != 0 {
		g = R
		f = w
		goto b
	}
	goto e
C:
	R = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	w = int64(uint64(e)>>43) & 255
	goto D
i:
	if base.F64_gt(k, float64(0)) != 0 {
		goto E
	}
	C = 0
F:
	l = C
	goto s
E:
	C = -1
	goto F
u:
	if !(85 <= uint32(h)) {
		i = 2
		goto f
	}
	if !(87 <= uint32(h)) {
		i = 4
		goto f
	}
	if h == 90 {
		goto G
	}
	J = 8
H:
	if h == 89 {
		goto I
	}
	K = J
J:
	i = K
	goto f
G:
	J = 4
	goto H
I:
	K = 2
	goto J
k:
	ae = Fn1990(m, r)
	a = m.M
	u = ae
	goto w
v:
	if t*i+o <= p {
		v = t
		goto j
	}
	c = q
	goto d
l:
	af = Fn1990(m, c)
	a = m.M
	L = af
	goto x
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, w, x, j, V, W, X, y, k, z, A, B int32
	var C, Y, D, l, Z, n, E, aa, o, F, e, G, H, f, s, ab int32
	var t, u, ac, I, J, K, ad, L, N, ae, af, g, ag, ah int32
	var p, O, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR int64
	var aS, h, aT, aU, d, i, aV, aW, q, r, c, P, v, Q float64
	R = m.G0
	b = R - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+240)) < 131073 {
		goto e
	}
	Fn474(m, b+240)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U != 1 {
		goto n
	}
	w = base.I32_wrap_i64(O)
	switch w + -72 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto p
	case 9:
		goto q
	default:
	}
	if w == 0 {
		goto r
	}
p:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn659(m, b+224, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = b + 224
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	m.G0 = b + 2288
	return
a:
	return
r:
	Fn2001(m, 42, 112080)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2001(m, 42, 112080)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if O == 0 {
		goto s
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn659(m, b+208, b+176, b+160, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = b + 208
	goto c
q:
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if au != 1 {
		goto t
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = aT
u:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(i, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto f
	}
	k = base.I32_trunc_sat_f64_u(i)
v:
	if base.F64_ne(i, base.F64_convert_i32_u(k)) != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = z + base.I32_trunc_sat_f64_u(aV)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != -1 {
		K = B
		goto w
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	C = b + 112
	Y = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(C)))
	l = D + base.I32_trunc_sat_f64_u(aW)
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = Z - n + D
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if aa&2147483647 == 2147483646 {
		I = Y
		goto h
	}
	q = float64(0)
	o = *(*int32)(unsafe.Add(a, uint32(E+-4)))
	if o < 0 {
		c = q
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if -1 < F {
		u = F
		goto i
	}
	aB = *(*int64)(unsafe.Add(a, uint32(C)+8))
	e = base.I32_wrap_i64(aB)
	if 83 <= e {
		goto x
	}
	f = 1
d:
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 < s {
		goto y
	}
	if o < n {
		c = q
		goto b
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(o-n), base.F64_convert_i32_u(f)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto j
	}
	t = base.I32_trunc_sat_f64_s(r)
z:
	if t < 0 {
		c = q
		goto b
	}
	u = t
i:
	c = base.F64_convert_i32_u(u)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	J = base.I32_trunc_sat_f64_s(c)
A:
	K = J
w:
	if uint32(K) <= uint32(k) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	*(*uint8)(unsafe.Add(a, uint32(z+ad+k)+4)) = uint8(N)
g:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	g = b + 224
	goto c
o:
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto l
	}
	j = base.I32_trunc_sat_f64_u(h)
D:
	if 2147483646 < uint32(j) {
		goto m
	}
	if base.F64_ne(h, base.F64_convert_i32_u(j)) != 0 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn2077(m, base.I32_trunc_sat_f64_u(aS), j, b+48)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
E:
	as = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	g = b + 224
	goto c
l:
	if base.F64_gt(h, float64(0)) != 0 {
		goto F
	}
	x = 0
G:
	j = x
	goto D
F:
	x = -1
	goto G
m:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn659(m, b+208, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto E
t:
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 1 {
		goto H
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
I:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = aU
	goto u
H:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	Fn749(m, b+192, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto I
f:
	if base.F64_gt(i, float64(0)) != 0 {
		goto J
	}
	y = 0
K:
	k = y
	goto v
J:
	y = -1
	goto K
h:
	J = I
	goto A
x:
	if !(85 <= uint32(e)) {
		f = 2
		goto d
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto d
	}
	if e == 90 {
		goto L
	}
	G = 8
M:
	if e == 89 {
		goto N
	}
	H = G
O:
	f = H
	goto d
L:
	G = 4
	goto M
N:
	H = 2
	goto O
j:
	ab = Fn1990(m, r)
	a = m.M
	t = ab
	goto z
y:
	if s*f+n <= o {
		u = s
		goto i
	}
	c = q
	goto b
k:
	ac = Fn1990(m, c)
	a = m.M
	I = ac
	goto h
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		L = 0
		goto P
	}
	P = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), P)), d)
	if base.F64_lt(v, float64(0)) != 0 {
		goto Q
	}
	Q = v
R:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
P:
	N = L
	goto C
Q:
	Q = base.F64_add(v, P)
	goto R
}
func Fn1314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, j, q, r, s, t, u, v, w, k, l, x, y int32
	var z, d, A, B, C int32
	var e, f, D, E, F, G, g, H, I, J, K, h, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, i int64
	var ae, af, ag, ah int64
	var ai float64
	_ = B
	n = m.G0
	b = n - 2528
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+432)) < 131073 {
		goto c
	}
	Fn474(m, b+432)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch j + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	case 5:
		goto g
	case 14:
		goto h
	default:
	}
	if j == 195 {
		goto i
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn2110(m, b+416, b+128, 112264, 1273176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if u == 6 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn1299(m, b+336, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
b:
	m.G0 = b + 2528
	return
a:
	return
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	Fn776(m, l0, b+272, b+256, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	Fn651(m, l0, b+320, b+304, b+288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn769(m, l0, b+224, b+208, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn838(m, l0, b+176, b+160, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
k:
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	B = Fn1975(m, A, 33561788, d)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = base.I32_trunc_sat_f64_u(ai)
	l = *(*int32)(unsafe.Add(a, uint32(w+k)))
	if 1431 <= uint32(l) {
		goto k
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	x = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[134])))
	m.T0[x].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+336, base.I64_extend_i32_u(k)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, j, q, r, s, t, u, v, w, k, l, x, y int32
	var z, d, A, B, C int32
	var e, f, D, E, F, G, g, H, I, J, K, h, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, i int64
	var ae, af, ag, ah int64
	var ai float64
	_ = B
	n = m.G0
	b = n - 2528
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+432)) < 131073 {
		goto c
	}
	Fn474(m, b+432)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch j + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	case 5:
		goto g
	case 14:
		goto h
	default:
	}
	if j == 195 {
		goto i
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn2110(m, b+416, b+128, 112408, 1274184)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if u == 6 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn1299(m, b+336, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
b:
	m.G0 = b + 2528
	return
a:
	return
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	Fn774(m, l0, b+272, b+256, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	Fn737(m, l0, b+320, b+304, b+288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn583(m, l0, b+224, b+208, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn837(m, l0, b+176, b+160, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
k:
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	B = Fn1975(m, A, 33561788, d)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = base.I32_trunc_sat_f64_u(ai)
	l = *(*int32)(unsafe.Add(a, uint32(w+k)))
	if 1431 <= uint32(l) {
		goto k
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	x = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[134])))
	m.T0[x].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+336, base.I64_extend_i32_u(k)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, ab, b, y, q, f, r, z, ac, ad, ae, d, A, af, h, ag int32
	var B, ah, C, D, ai, aj, e, s, ak, E, i, al, F, am, G, H int32
	var an, ao, I, ap, aq, j, ar, as, J, t, u, k, K, at, au, L int32
	var av, N, O, l, g, c, P, aw, n, ax, Q, ay, R, S, az, aA int32
	var aB, aC, aD, aE, o, aF, T, aG, U, V, aH, aI, aJ, aK, aL, W int32
	var X, v, Y, Z, aM, w, aN, aO, aP, aQ, x int32
	var aR, aS float64
	var aT, aU, aV, aW, aX, aY, aa, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	_, _, _ = aq, as, at
	p = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	y = -1
	q = p
	f = p
	r = p
	z = p
n:
	if y == 1 {
		l = q
		g = f
		c = r
		P = z
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 4294967293 < uint32(ac+-40) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	Fn2001(m, 42, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 64
	return x
d:
	goto p
b:
	aL = int32(m.ExcTag)
	bi = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return 0
h:
	if P != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	aw = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch aw {
	case 0:
		goto a
	default:
	case 2:
		goto t
	}
	Fn2004(m, 33561643)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = ae + base.I32_trunc_sat_f64_u(aR)
	if l2 != 2 {
		e = l2
		goto i
	}
	A = 2
	af = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if af != A {
		e = A
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aU
	h = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if h == 0 {
		goto e
	}
	ag = 0
	B = *(*int32)(unsafe.Add(a, _consts[43]))
	if B == ag {
		goto e
	}
	if uint32(h) < uint32(B) {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	C = int32(uint32(h) >> 5)
	D = ah + C&134217472 + C&224
	aV = *(*int64)(unsafe.Add(a, uint32(D)))
	aW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aW^-1) == 0 {
		goto e
	}
u:
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>9)))) = uint8(aj)
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 38
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	e = 1
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if s != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Fn2001(m, 42, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
v:
	if e == 0 {
		goto w
	}
	if s == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 3
	if e != 2 {
		goto k
	}
	E = d + 48
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aY
x:
	i = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if i == 0 {
		goto f
	}
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[43]))
	if F == al {
		goto f
	}
	if uint32(i) < uint32(F) {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	G = int32(uint32(i) >> 5)
	H = am + G&134217472 + G&224
	aZ = *(*int64)(unsafe.Add(a, uint32(H)))
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(a0^-1) == 0 {
		goto f
	}
y:
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(i)>>9)))) = uint8(ao)
f:
	I = 1
	if e != I {
		x = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	Fn1999(m, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto c
j:
	aq = 0
	j = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = j + 1
	ar = *(*int32)(unsafe.Add(a, _consts[76]))
	if j < ar {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	as = 0
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	if J <= t {
		K = t
		goto z
	}
	u = t
A:
	if u != 0 {
		goto B
	}
	k = 8
C:
	if k < J {
		u = k
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = k
	K = k
z:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[77]))
	L = Fn470(m, au, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[77])) = L
	if L != 0 {
		goto l
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aa
	goto x
w:
	if s != 3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 3
	goto k
l:
	av = *(*int32)(unsafe.Add(a, _consts[77]))
	N = av + j*164
	O = b + 48
	if O == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	l = e
	g = j
	c = d
	P = 0
	goto h
B:
	k = u << 1
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[135])) = aD
	a9 = *(*int64)(unsafe.Add(a, _consts[136]))
	ba = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[136])) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a9
	bb = *(*int64)(unsafe.Add(a, _consts[137]))
	bc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[137])) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bb
	aE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[138])) = aE
	o = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if o == aC {
		goto g
	}
	aF = 0
	T = *(*int32)(unsafe.Add(a, _consts[43]))
	if T == aF {
		goto g
	}
	if uint32(o) < uint32(T) {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[45]))
	U = int32(uint32(o) >> 5)
	V = aG + U&134217472 + U&224
	bd = *(*int64)(unsafe.Add(a, uint32(V)))
	be = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(be^-1) == 0 {
		goto g
	}
E:
	aH = *(*int32)(unsafe.Add(a, _consts[44]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(o)>>9)))) = uint8(aI)
g:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	bf = *(*int64)(unsafe.Add(a, _consts[139]))
	if bf != 38 {
		goto F
	}
	aJ = 0
	aS = *(*float64)(unsafe.Add(a, _consts[140]))
	if base.I32_trunc_sat_f64_u(aS) == aJ {
		x = 1
		goto d
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bg = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	Fn1999(m, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto c
G:
	*(*int32)(unsafe.Add(a, _consts[73])) = g
	x = aB
	goto d
a:
	aB = Fn2120(m, c)
	a = m.M
	goto G
t:
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = base.B2i32(l == 1)
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a6
	n = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if n == 0 {
		goto a
	}
	ax = 0
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	if Q == ax {
		goto a
	}
	if uint32(n) < uint32(Q) {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, _consts[45]))
	R = int32(uint32(n) >> 5)
	S = ay + R&134217472 + R&224
	a7 = *(*int64)(unsafe.Add(a, uint32(S)))
	a8 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(a8^-1) == 0 {
		goto a
	}
H:
	az = *(*int32)(unsafe.Add(a, _consts[44]))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(n)>>9)))) = uint8(aA)
	goto a
q:
	W = int32(bi)
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = b + 48
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Z == 0 {
		goto m
	}
	if Y == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM == Y {
		goto I
	}
	w = 0
J:
	if w != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
		aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
		y = w
		q = aO
		f = aP
		r = aN
		z = X
		goto n
	}
	Fn23(m, v, X)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	w = Z
	goto J
}
func Fn2016(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var O, P, c, b, n, bc, bd, be, Q, o, R, p, f, q, bf, S int32
	var bg, bh, bi, bj, bk, bl, T, bm, bn, r, U, V, s, W, bo, bp int32
	var bq, br, bs, t, X, Y, bt, Z, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, aa, ab, ac, g, bF, u, v, bG, bH, ad, w, ae, bI int32
	var bJ, bK, af, bL, bM, ag, bN, bO, bP, ah, ai, bQ, bR, aj, h, bS int32
	var x, y, bT, bU, ak, z, al, bV, bW, am, an, bX, A, bY, bZ, b0 int32
	var b1, b2, ao, b3, ap, b4, B, aq, ar, as, d, b5, at, b6, b7, C int32
	var b8, b9, ca, cb, cc, au, av, aw, i, cd, j, ax, ay, az, aA, aB int32
	var ce, cf, aC, aD, aE, aF, aG, aH, aI, aJ, aK, cg, ch, aL, D, aM int32
	var ci, aN, cj, ck, cl, aO, cm, cn, aP, co, cp, E, aQ, aR, F, aS int32
	var cq, cr, cs, ct, cu, G, aT, aU, aV, cv, cw, aW, k, cx, H, I int32
	var cy, cz, J, aX, aY int32
	var aZ float64
	var cA, e, cB, a0, cC, cD, cE, l, a1, cF, a2, a3, a4, K, L, a5 int64
	var a6, a7, a8, a9, N, ba, bb, cG, cH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bq, bv, bD, bG, bO, bR, bT, b5, cg, cs, cw, cy
	O = 72
	if uint32(l1+-51) < 7 {
		goto o
	}
	P = l1
p:
	if l1 == 33 {
		goto q
	}
	c = P
r:
	if uint32(c) < 3 {
		goto a
	}
	if c != 4 {
		aZ = l0
		goto s
	}
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	aZ = base.F64_add(l0, float64(-2.251799813685248e+15))
s:
	b = base.I32_trunc_sat_f64_s(aZ)
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	if c&-129 != 67 {
		goto t
	}
	if uint32(b) < uint32(n) {
		goto a
	}
t:
	bc = base.B2i32(b < 1)
	if b < 1 {
		goto e
	}
	if uint32(b) < uint32(n) {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(bd) <= uint32(b) {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[45]))
	Q = int32(uint32(b) >> 8)
	o = Q & 8388576
	R = 3
	p = Q & 28
	f = be + o<<(uint(R)%32) + p<<(uint(R)%32)
	cA = *(*int64)(unsafe.Add(a, uint32(f)))
	q = int32(uint32(b) >> 4)
	e = int64(1) << (uint(base.I64_extend_i32_u(q)) % 64)
	if cA&e == 0 {
		goto e
	}
	bf = 0
	S = *(*int32)(unsafe.Add(a, _consts[141]))
	if S == bf {
		goto u
	}
	cB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if cB&e == 0 {
		goto a
	}
u:
	a0 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if a0&e == 0 {
		goto v
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[142]))
	if bh == bg {
		goto b
	}
	if c == 4 {
		goto b
	}
	if c == 67 {
		goto b
	}
	if c == 195 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(b) < uint32(bi) {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, _consts[143]))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+int32(uint32(b)>>3)&536870910))))
	Fn535(m, bk)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = bt + q
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bu != c&255 {
		goto y
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[144]))
	bx = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[144])) = bw | bx
	return
z:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	P = O
	goto p
q:
	c = O
	goto r
e:
	if b < 1 {
		goto a
	}
	if uint32(n) <= uint32(b) {
		goto a
	}
	switch c + -4 {
	case 0, 1, 2, 5, 6, 7, 8, 24, 25, 26, 27, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 63, 191:
		goto f
	case 3:
		goto A
	default:
		goto a
	case 68:
		goto B
	}
v:
	if c != 7 {
		goto C
	}
	bI = Fn2032(m, b)
	a = m.M
	if bI == 0 {
		goto a
	}
C:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0 | e
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = bK | S
	af = *(*int32)(unsafe.Add(a, _consts[142]))
	if af == bJ {
		goto d
	}
	if c == 4 {
		goto d
	}
	if c == 67 {
		goto d
	}
	if c == 195 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(b) < uint32(bL) {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*uint16)(unsafe.Add(a, uint32(bM+int32(uint32(b)>>3)&536870910))) = uint16(af)
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[45]))
	ah = 3
	ai = bP + o<<(uint(ah)%32) + p<<(uint(ah)%32)
	cD = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cD | e
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bQ+q))) = uint8(c)
	switch c + -4 {
	case 0, 6, 9, 10, 30, 31, 63:
		goto a
	case 1, 2, 3, 4, 5, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto E
	default:
	}
	if c == 195 {
		goto a
	}
E:
	bR = 0
	aj = *(*int32)(unsafe.Add(a, _consts[145]))
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	bS = *(*int32)(unsafe.Add(a, _consts[147]))
	if h != bS {
		ak = aj
		z = h
		goto F
	}
	if h != 0 {
		goto G
	}
	x = 4096
H:
	y = Fn470(m, aj, x<<3)
	a = m.M
	if y == 0 {
		goto I
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = x
	*(*int32)(unsafe.Add(a, _consts[145])) = y
	bU = *(*int32)(unsafe.Add(a, _consts[146]))
	ak = y
	z = bU
F:
	*(*int32)(unsafe.Add(a, _consts[146])) = z + 1
	al = ak + z<<3
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(al))) = b
	return
b:
	goto x
w:
	if c == 6 {
		goto b
	}
	bl = 0
	T = *(*int32)(unsafe.Add(a, _consts[148]))
	if T == bl {
		goto b
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[149]))
	r = 4
	U = bm
	V = T
	s = bn
J:
	W = s + r
	bo = *(*int32)(unsafe.Add(a, uint32(W+-4)))
	if bo != b {
		t = V
		X = s
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	Fn535(m, bp)
	a = m.M
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[148]))
	bs = *(*int32)(unsafe.Add(a, _consts[149]))
	t = br
	X = bs
K:
	Y = U + 2
	if uint32(Y) < uint32(t) {
		r = r + 8
		U = Y
		V = t
		s = X
		goto J
	}
	goto b
y:
	if c != 7 {
		goto L
	}
	by = Fn2032(m, b)
	a = m.M
	if by == 0 {
		goto a
	}
L:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[144]))
	bB = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[144])) = bA | bB
	bC = Fn2046(m, b, c)
	a = m.M
	if bC == bz {
		goto a
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[45]))
	aa = 3
	ab = bE + o<<(uint(aa)%32) + p<<(uint(aa)%32)
	cC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cC | e
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(c)
	ac = *(*int32)(unsafe.Add(a, _consts[145]))
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	bF = *(*int32)(unsafe.Add(a, _consts[147]))
	if g != bF {
		ad = ac
		w = g
		goto M
	}
	if g != 0 {
		goto N
	}
	u = 4096
O:
	v = Fn470(m, ac, u<<3)
	a = m.M
	if v == 0 {
		goto P
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = u
	*(*int32)(unsafe.Add(a, _consts[145])) = v
	bH = *(*int32)(unsafe.Add(a, _consts[146]))
	ad = v
	w = bH
M:
	*(*int32)(unsafe.Add(a, _consts[146])) = w + 1
	ae = ad + w<<3
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ae))) = b
	return
P:
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	u = g << 1
	goto O
Q:
	ag = 33740152
	Fn536(m, ag, b)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn536(m, ag, bN)
	a = m.M
	goto j
d:
	goto j
D:
	if c == 6 {
		goto d
	}
	goto Q
I:
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	x = h << 1
	goto H
f:
	cd = 0
	j = *(*int32)(unsafe.Add(a, _consts[150]))
	if j == cd {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, _consts[151]))
	ay = j + -1
	L = base.I64_extend_i32_u(b)<<8 | base.I64_extend_i32_u(c&255) | int64(-9223372036854775807-1)
	a5 = 33
	a6 = (int64(uint64(L)>>(uint(a5)%64)) ^ L) * -49064778989728563
	az = ay & base.I32_wrap_i64(int64(uint64(a6)>>(uint(a5)%64))^a6)
	a7 = *(*int64)(unsafe.Add(a, uint32(ax+az<<3)))
	if a7 == 0 {
		goto g
	}
	a8 = a7
	aA = az
R:
	if a8 != L {
		goto S
	}
	D = 0
T:
	aM = D ^ 1
	ci = 0
	aN = *(*int32)(unsafe.Add(a, _consts[142]))
	if aN == ci {
		goto c
	}
	if c == 4 {
		goto c
	}
	if c == 67 {
		goto c
	}
	if c == 195 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(b) < uint32(cj) {
		goto U
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[143]))
	aO = cl + int32(uint32(b)>>3)&536870910
	if aM == ck {
		goto V
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	Fn535(m, cm)
	a = m.M
h:
	if D == 0 {
		goto a
	}
	cw = 0
	aW = *(*int32)(unsafe.Add(a, _consts[145]))
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	cx = *(*int32)(unsafe.Add(a, _consts[147]))
	if k != cx {
		J = k
		aX = aW
		goto W
	}
	if k != 0 {
		goto X
	}
	H = 4096
Y:
	I = Fn470(m, aW, H<<3)
	a = m.M
	if I == 0 {
		goto z
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = H
	*(*int32)(unsafe.Add(a, _consts[145])) = I
	cz = *(*int32)(unsafe.Add(a, _consts[146]))
	J = cz
	aX = I
W:
	*(*int32)(unsafe.Add(a, _consts[146])) = J + 1
	aY = aX + J<<3
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = b
	goto a
B:
	if 1 <= b {
		goto Z
	}
	i = 0
i:
	if i == 0 {
		goto a
	}
	goto f
A:
	bV = Fn2032(m, b)
	a = m.M
	if bV != 0 {
		goto f
	}
	goto a
Z:
	bW = 0
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	an = int32(uint32(b) >> 5)
	cE = *(*int64)(unsafe.Add(a, uint32(am+an&67108608+an&224)))
	if int64(uint64(cE)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, _consts[103]))
	A = int32(uint32(b) >> 13)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+A))))
	switch bY + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		ao = bW
	}
ad:
	l = base.I64_extend_i32_u(ao)
k:
	if 16 <= l {
		goto ae
	}
	i = 0
	goto i
l:
	i = aw
	goto i
aa:
	b3 = 0
	ap = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(ap) <= uint32(b) {
		aw = b3
		goto l
	}
	l = base.I64_extend_i32_u(ap) - base.I64_extend_i32_u(b)
	goto k
ac:
	b1 = *(*int32)(unsafe.Add(a, _consts[105]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+A*12)+8))
	ao = b2 << 13
	goto ad
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[105]))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+A*12))))
	l = base.I64_extend_i32_u(b0)
	goto k
ae:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = b4 + b
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(aq) < uint32(ar) {
		goto af
	}
	as = ar
ag:
	a1 = base.I64_extend_i32_u(as) << 3
	d = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d != b+16 {
		goto ah
	}
	i = base.B2i32(uint64(a1+16) <= uint64(l))
	goto i
af:
	as = aq
	goto ag
ah:
	b5 = base.B2i32(d < 1)
	if d < 1 {
		goto m
	}
	at = int32(uint32(d) >> 5)
	cF = *(*int64)(unsafe.Add(a, uint32(am+at&67108608+at&224)))
	if int64(uint64(cF)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto m
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[103]))
	C = int32(uint32(d) >> 13)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+C))))
	switch b8 + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		au = b6
	}
ak:
	K = base.I64_extend_i32_u(au)
n:
	aw = base.B2i32(a1 <= K)
	goto l
m:
	a2 = -1
	av = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(av) <= uint32(d) {
		goto al
	}
	a3 = base.I64_extend_i32_u(av) - base.I64_extend_i32_s(d)
am:
	if d < 1 {
		goto an
	}
	a4 = a3
ao:
	K = a4
	goto n
aj:
	cb = *(*int32)(unsafe.Add(a, _consts[105]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+C*12)+8))
	au = cc << 13
	goto ak
ai:
	b9 = *(*int32)(unsafe.Add(a, _consts[105]))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9+C*12))))
	K = base.I64_extend_i32_u(ca)
	goto n
al:
	a3 = a2
	goto am
an:
	a4 = a2
	goto ao
g:
	ce = *(*int32)(unsafe.Add(a, _consts[152]))
	if ce<<1 < j {
		aC = j
		goto ap
	}
	Fn2037(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, _consts[150]))
	aC = cf
ap:
	aD = *(*int32)(unsafe.Add(a, _consts[151]))
	aE = aC + -1
	N = base.I64_extend_i32_u(b)<<8 | base.I64_extend_i32_u(c&255) | int64(-9223372036854775807-1)
	ba = 33
	bb = (int64(uint64(N)>>(uint(ba)%64)) ^ N) * -49064778989728563
	aF = aE & base.I32_wrap_i64(int64(uint64(bb)>>(uint(ba)%64))^bb)
	aG = aD + aF<<3
	cG = *(*int64)(unsafe.Add(a, uint32(aG)))
	if cG == 0 {
		aK = aG
		goto aq
	}
	aH = aF
ar:
	aI = (aH + 1) & aE
	aJ = aD + aI<<3
	cH = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if cH != 0 {
		aH = aI
		goto ar
	}
	aK = aJ
aq:
	*(*int64)(unsafe.Add(a, uint32(aK))) = N
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[152]))
	aL = 1
	*(*int32)(unsafe.Add(a, _consts[152])) = ch + aL
	D = aL
	goto T
S:
	aB = (aA + 1) & ay
	a9 = *(*int64)(unsafe.Add(a, uint32(ax+aB<<3)))
	if a9 != 0 {
		a8 = a9
		aA = aB
		goto R
	}
	goto g
as:
	aV = 33740152
	Fn536(m, aV, b)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn536(m, aV, cv)
	a = m.M
	goto h
c:
	goto h
U:
	if c == 6 {
		goto c
	}
	if aM == 0 {
		goto as
	}
	cn = 0
	aP = *(*int32)(unsafe.Add(a, _consts[148]))
	if aP == cn {
		goto c
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[149]))
	E = 4
	aQ = co
	aR = aP
	F = cp
at:
	aS = F + E
	cq = *(*int32)(unsafe.Add(a, uint32(aS+-4)))
	if cq != b {
		G = aR
		aT = F
		goto au
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn535(m, cr)
	a = m.M
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[148]))
	cu = *(*int32)(unsafe.Add(a, _consts[149]))
	G = ct
	aT = cu
au:
	aU = aQ + 2
	if uint32(aU) < uint32(G) {
		E = E + 8
		aQ = aU
		aR = G
		F = aT
		goto at
	}
	goto c
V:
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(aN)
	goto h
X:
	H = k << 1
	goto Y
}
func Fn2023(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, al, bm, bn, am, an, bo, bp, x, g, y, z, bq, br, A int32
	var B, ao, h, e, bs, bt, ap, aq, bu, bv, ar, as, at, O, bw, bx int32
	var i, au, C, av, aw, ax, j, f, by, ay, az, D, bz, k, bA, aA int32
	var E, P, bB, Q, aB, aC, R, aD, aE, aF, bC, bD, aG, F, bE, S int32
	var bF, T, bG, U, aH, aI, aJ, V, aK, bH, bI, bJ, aL, l, n, o int32
	var p, bK, bL, bM, aM, bN, bO, aN, G, bP, q, bQ, aO, H, W, bR int32
	var X, aP, aQ, Y, aR, aS, aT, bS, bT, aU, I, bU, Z, bV, aa, bW int32
	var ab, aV, aW, aX, bX, bY, bZ, J, K, aY, ac, c, aZ, b0, a0, r int32
	var ad, a1, b1, s, b2, a2, a3, a4, t, L, a5, b3, u, a6, b4, ae int32
	var b5, v, a7, b6, a8, a9, ba, b7, b8, bb, w, b9, ca, cb, af, ag int32
	var cc, cd, bc, bd, ce, cf, be, N, cg, ah, ch, ai, ci, aj, bf, bg int32
	var bh int32
	var cj, bi, ck, cl, ak, bj, cm, bk, cn, co, bl int64
	_, _, _, _, _, _ = by, bD, bH, bT, bX, cf
	b = l0
	d = b * 12
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if al == 0 {
		goto f
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[105]))
	am = int32(uint32(al+-1) >> 13)
	an = bn + am*12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if bo&8 == bm {
		x = am
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	x = bp & 524287
g:
	g = b * 12
	if 23 < uint32(b+-32) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if uint32(z) <= uint32(y) {
		j = y
		f = z
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[5]))))
	br = *(*int32)(unsafe.Add(a, _consts[45]))
	A = y
i:
	B = br + int32(uint32(A)>>5)&134217696
	cj = *(*int64)(unsafe.Add(a, uint32(B)))
	bi = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(A)>>4))) % 64)
	*(*int64)(unsafe.Add(a, uint32(B))) = cj | bi
	ck = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ck | bi
	ao = A + bq
	if uint32(ao) < uint32(z) {
		A = ao
		goto i
	}
	j = y
	f = z
a:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153]))) = f
	by = 0
	co = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, _consts[97])) = co + base.I64_extend_i32_u(f-j)
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = 0
	az = 1
	D = x << 13
	bz = *(*int32)(unsafe.Add(a, _consts[105]))
	k = bz + x*12
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	aA = b << (uint(az) % 32)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[154]))))
	P = Fn2021(m, D, b, bA, E, ay)
	a = m.M
	if uint32(P) < uint32(E) {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(E)
	aJ = 0
k:
	if aJ != 0 {
		goto c
	}
f:
	V = b << 2
	aK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	if aK == 0 {
		goto l
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[103]))
	bJ = *(*int32)(unsafe.Add(a, _consts[105]))
	aL = aK
	l = bI
	n = bJ
m:
	o = aL + -1
	p = n + o*12
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155]))) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l+o))))
	if bL != 1 {
		J = l
		K = n
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if bM != b&255 {
		J = l
		K = n
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aM&4 == 0 {
		J = l
		K = n
		goto b
	}
	bN = aM & 251
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bN)
	bO = 0
	aN = 1
	G = o << 13
	bP = *(*int32)(unsafe.Add(a, _consts[105]))
	q = bP + o*12
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	aO = b << (uint(aN) % 32)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[154]))))
	W = Fn2021(m, G, b, bQ, H, bO)
	a = m.M
	if uint32(W) < uint32(H) {
		goto n
	}
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(H)
	aX = 0
o:
	if aX != 0 {
		goto c
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[103]))
	bZ = *(*int32)(unsafe.Add(a, _consts[105]))
	J = bY
	K = bZ
b:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	if aY != 0 {
		aL = aY
		l = J
		n = K
		goto m
	}
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))))
	c = Fn2010(m, ac)
	a = m.M
	if c != 0 {
		goto p
	}
	return 0
q:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return bh
c:
	bh = 1
	goto d
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	if uint32(h) <= uint32(e) {
		j = e
		f = h
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[105]))
	ap = int32(uint32(e) >> 13)
	aq = bt + ap*12
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	if bu&8 == bs {
		ar = ap
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = bv
r:
	as = 4
	at = int32(uint32(e) >> (uint(as) % 32))
	O = int32(uint32(h) >> (uint(as) % 32))
	if uint32(O) <= uint32(at) {
		j = e
		f = h
		goto a
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[157]))))
	bx = *(*int32)(unsafe.Add(a, _consts[45]))
	i = at
s:
	au = int32(uint32(i) >> 1)
	C = bx + au&2147483392 + au&224
	cl = *(*int64)(unsafe.Add(a, uint32(C)))
	ak = -1
	av = i & -64
	aw = O - av
	if uint32(aw) < 64 {
		goto t
	}
	bj = ak
u:
	cm = *(*int64)(unsafe.Add(a, uint32(bw<<3+33726592+int32(uint32(i-ar<<9&268434944)>>3)&536870904)))
	bk = bj & (int64(-1) << (uint(base.I64_extend_i32_u(i)) % 64)) & cm
	*(*int64)(unsafe.Add(a, uint32(C))) = cl | bk
	cn = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cn | bk
	ax = av + 64
	if uint32(ax) < uint32(O) {
		i = ax
		goto s
	}
	j = e
	f = h
	goto a
t:
	bj = ak<<(uint(base.I64_extend_i32_u(aw))%64) ^ ak
	goto u
j:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[5]))))
	Q = 4
	aB = 1
	aC = Fn2021(m, D, b, P+int32(uint32(bB)>>(uint(Q)%32)), E, aB)
	a = m.M
	R = b * 12
	aD = P<<(uint(Q)%32) + D
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[153]))) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6]))) = aD
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7]))) = aC<<(uint(Q)%32) + D
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if aE&aB != 0 {
		aI = az
		goto v
	}
	aF = 1
	bC = aE | aF
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bC)
	bD = 0
	aG = *(*int32)(unsafe.Add(a, _consts[158]))
	F = *(*int32)(unsafe.Add(a, _consts[159]))
	bE = *(*int32)(unsafe.Add(a, _consts[160]))
	if F != bE {
		U = F
		aH = aG
		goto w
	}
	if F != 0 {
		goto x
	}
	S = 64
y:
	*(*int32)(unsafe.Add(a, _consts[160])) = S
	bF = 0
	T = Fn470(m, aG, S<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = T
	if T == bF {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, _consts[159]))
	U = bG
	aH = T
w:
	*(*int32)(unsafe.Add(a, _consts[159])) = U + 1
	*(*int32)(unsafe.Add(a, uint32(aH+U<<2))) = x
	aI = aF
v:
	aJ = aI
	goto k
z:
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = F << 1
	goto y
n:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[5]))))
	X = 4
	aP = 1
	aQ = Fn2021(m, G, b, W+int32(uint32(bR)>>(uint(X)%32)), H, aP)
	a = m.M
	Y = b * 12
	aR = W<<(uint(X)%32) + G
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[153]))) = aR
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))) = aR
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7]))) = aQ<<(uint(X)%32) + G
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if aS&aP != 0 {
		aW = aN
		goto A
	}
	aT = 1
	bS = aS | aT
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bS)
	bT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[158]))
	I = *(*int32)(unsafe.Add(a, _consts[159]))
	bU = *(*int32)(unsafe.Add(a, _consts[160]))
	if I != bU {
		ab = I
		aV = aU
		goto B
	}
	if I != 0 {
		goto C
	}
	Z = 64
D:
	*(*int32)(unsafe.Add(a, _consts[160])) = Z
	bV = 0
	aa = Fn470(m, aU, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = aa
	if aa == bV {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, _consts[159]))
	ab = bW
	aV = aa
B:
	*(*int32)(unsafe.Add(a, _consts[159])) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(aV+ab<<2))) = o
	aW = aT
A:
	aX = aW
	goto o
E:
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Z = I << 1
	goto D
p:
	aZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[105]))
	a0 = c * 12
	r = b0 + a0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aZ)
	ad = 1
	a1 = b << (uint(ad) % 32)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[154]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(b1)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(s)
	b2 = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(b2+c))) = uint8(ad)
	bl = int64(1) << (uint(base.I64_extend_i32_u(b)) % 64)
	if bl&8795536274439424 == 0 {
		goto e
	}
	if bl&63263295787953919 != 0 {
		ba = ad
		goto F
	}
	a2 = 2
	if uint32(a2) < uint32(ac) {
		goto G
	}
	a3 = a2
H:
	a4 = a3 + -1
	t = 0
	L = c * 12
I:
	a5 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[105]))
	u = b3 + L
	*(*int32)(unsafe.Add(a, uint32(u+20))) = c
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(u+15))) = uint8(b)
	a6 = 8
	*(*uint8)(unsafe.Add(a, uint32(u+14))) = uint8(a6)
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(s)
	b4 = *(*int32)(unsafe.Add(a, _consts[103]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+c+t+ae))) = uint8(ae)
	b5 = *(*int32)(unsafe.Add(a, _consts[105]))
	v = b5 + L
	*(*int32)(unsafe.Add(a, uint32(v+32))) = c
	*(*uint16)(unsafe.Add(a, uint32(v+28))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(v+27))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(v+26))) = uint8(a6)
	a7 = 24
	*(*uint16)(unsafe.Add(a, uint32(v+a7))) = uint16(s)
	b6 = *(*int32)(unsafe.Add(a, _consts[103]))
	a8 = 2
	*(*uint8)(unsafe.Add(a, uint32(b6+c+t+a8))) = uint8(ae)
	a9 = t + a8
	if a4&-2 != a9 {
		t = a9
		L = L + a7
		goto I
	}
	if a4&1 == 0 {
		goto e
	}
	ba = t + 3
F:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[105]))
	bb = ba + c
	w = b8 + bb*12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(b7)
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(b)
	b9 = 8
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(b9)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(s)
	ca = *(*int32)(unsafe.Add(a, _consts[103]))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(ca+bb))) = uint8(cb)
e:
	af = c << 13
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = af
	ag = 1
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(ag)%32))+uint32(_consts[161]))))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = cc*s + af
	cd = *(*int32)(unsafe.Add(a, _consts[105]))
	bc = cd + a0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2)))
	if bd&ag != 0 {
		bh = ag
		goto d
	}
	ce = bd | 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+2)) = uint8(ce)
	cf = 0
	be = *(*int32)(unsafe.Add(a, _consts[158]))
	N = *(*int32)(unsafe.Add(a, _consts[159]))
	cg = *(*int32)(unsafe.Add(a, _consts[160]))
	if N != cg {
		aj = N
		bf = be
		goto J
	}
	if N != 0 {
		goto K
	}
	ah = 64
L:
	*(*int32)(unsafe.Add(a, _consts[160])) = ah
	ch = 0
	ai = Fn470(m, be, ah<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = ai
	if ai == ch {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, _consts[159]))
	aj = ci
	bf = ai
J:
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[159])) = aj + bg
	*(*int32)(unsafe.Add(a, uint32(bf+aj<<2))) = c
	return bg
G:
	a3 = ac
	goto H
K:
	ah = N << 1
	goto L
}
func Fn2060(m *base.Module) int32 {
	a := m.M
	var bo, bp, b, ai, aj, u, B, P, bq, q, Q, ak, C, D, R, S int32
	var T, U, al, am, k, d, E, br, bs, f, l, an, V, ao, ap, n int32
	var e, F, bt, bu, g, o, v, aq, bv, ar, as, G, at, w, W, x int32
	var au, X, bw, av, aw, ax, ay, az, bx, by, aA, aB, r, Y, s, bz int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, bA, Z, aK, bB, bC, h, aa, aL int32
	var aM, bD, bE, ab, bF, H, bG, aN, bH, bI, bJ, I, bK, bL, bM, bN int32
	var aO, J, t, bO, aP, aQ, aR, aS, aT, aU, aV, aW, bP, ac, aX, bQ int32
	var bR, i, ad, aY, y, K, aZ, a0, bS, z, A, a1, a2 int32
	var bT, bU, L, bV, a3, bW, N, bX, a4, c, bY, bZ, p, a5, b0, a6 int64
	var ae, af, a7, a8, a9, ba, bb, b1, bc, b2, b3, b4, b5, b6, b7, ag int64
	var bd, be, bf, bg, bh, b8, bi, b9, ca int64
	var O, bj, cb, bk, j, bl, ah, bm, cc, bn float64
	_ = bw
	bo = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, _consts[162]))
	if ai < 1 {
		a2 = bo
		goto s
	}
	aj = 0
	u = aj
	B = ai
	P = aj
t:
	bq = *(*int32)(unsafe.Add(a, _consts[163]))
	q = *(*int32)(unsafe.Add(a, uint32(bq+P<<2)))
	if q < 1 {
		z = u
		A = B
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[45]))
	ak = int32(uint32(q) >> 5)
	bT = *(*int64)(unsafe.Add(a, uint32(Q+ak&67108608+ak&224)))
	if int64(uint64(bT)>>(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&1 == 0 {
		z = u
		A = B
		goto e
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	R = D + q
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if T == C {
		f = C
		l = C
		goto c
	}
	U = D + T
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	am = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(al) < uint32(am) {
		goto u
	}
	k = am
v:
	d = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if d == T+16 {
		f = k
		l = d
		goto c
	}
	if d < 1 {
		f = k
		l = d
		goto c
	}
	E = Q + int32(uint32(d)>>5)&67108832
	bU = *(*int64)(unsafe.Add(a, uint32(E)))
	L = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if bU&L == 0 {
		f = k
		l = d
		goto c
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[141]))
	if bs == br {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bV&L == 0 {
		f = k
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 1
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if a3&L != 0 {
		f = k
		l = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = a3 | L
	f = k
	l = d
c:
	an = 0
	if S == an {
		g = C
		o = an
		goto d
	}
	V = D + S
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(ao) < uint32(ap) {
		goto x
	}
	n = ap
y:
	e = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if e == S+16 {
		g = n
		o = e
		goto d
	}
	if e < 1 {
		g = n
		o = e
		goto d
	}
	F = Q + int32(uint32(e)>>5)&67108832
	bW = *(*int64)(unsafe.Add(a, uint32(F)))
	N = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(e)>>4))) % 64)
	if bW&N == 0 {
		g = n
		o = e
		goto d
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[141]))
	if bu == bt {
		goto z
	}
	bX = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if bX&N == 0 {
		g = n
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 1
z:
	a4 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if a4&N != 0 {
		g = n
		o = e
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = a4 | N
	g = n
	o = e
d:
	if uint32(f) < uint32(g) {
		goto A
	}
	v = g
B:
	aq = 0
	bv = *(*int32)(unsafe.Add(a, _consts[141]))
	if bv == aq {
		G = aq
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if uint32(ar) < uint32(v) {
		goto D
	}
	as = v
E:
	G = as
C:
	if uint32(v) <= uint32(G) {
		z = u
		A = B
		goto e
	}
	at = G << 3
	w = u
	W = l + at
	x = D
	au = v - G
	X = o + at
F:
	c = *(*int64)(unsafe.Add(a, uint32(x+W)))
	if c == -1 {
		y = w
		K = x
		goto f
	}
	bw = base.B2i32(18444492273895866367 < uint64(c))
	if 18444492273895866367 < uint64(c) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
h:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	aw = b + 32
	O = *(*float64)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax != 4 {
		bj = O
		goto H
	}
	if base.F64_lt(O, float64(2.251799813685248e+15)) != 0 {
		goto i
	}
	bj = base.F64_add(O, float64(-2.251799813685248e+15))
H:
	ay = 1
	az = base.I32_trunc_sat_f64_s(bj)
	if az < ay {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(az) < uint32(bx) {
		aA = ay
		goto I
	}
i:
	by = Fn2039(m, O, ax)
	a = m.M
	aA = by
I:
	if aA == 0 {
		y = w
		K = x
		goto f
	}
	p = *(*int64)(unsafe.Add(a, uint32(x+X)))
	if 18444492273895866367 < uint64(p) {
		goto J
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	ae = a5
	j = base.F64_reinterpret_i64(p)
j:
	r = base.I32_wrap_i64(ae)
	Y = 1
	if uint32(r) < 3 {
		h = Y
		goto a
	}
	if r != 4 {
		bl = j
		goto K
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		h = Y
		goto a
	}
	bl = base.F64_add(j, float64(-2.251799813685248e+15))
K:
	s = base.I32_trunc_sat_f64_s(bl)
	if s == 0 {
		h = Y
		goto a
	}
	if s < 1 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(bz) <= uint32(s) {
		goto k
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[150]))
	if aD == aC {
		h = aC
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[151]))
	aG = aD + -1
	af = base.I64_extend_i32_u(s)<<8 | base.I64_extend_i32_u(r&255) | int64(-9223372036854775807-1)
	a7 = 33
	a8 = (int64(uint64(af)>>(uint(a7)%64)) ^ af) * -49064778989728563
	aH = aG & base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64))^a8)
	a9 = *(*int64)(unsafe.Add(a, uint32(aF+aH<<3)))
	if a9 == 0 {
		h = aE
		goto a
	}
	aI = aH
	ba = a9
L:
	if ba != af {
		goto M
	}
	aa = 1
l:
	if 18444492273895866367 < uint64(c) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
m:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	aM = b + 16
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[142]))
	ab = *(*int32)(unsafe.Add(a, _consts[143]))
	if ab == bD {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(aM)))
	bF = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bF != 4 {
		bm = ah
		goto O
	}
	if base.F64_lt(ah, float64(2.251799813685248e+15)) != 0 {
		H = 0
		goto P
	}
	bm = base.F64_add(ah, float64(-2.251799813685248e+15))
O:
	H = base.I32_trunc_sat_f64_s(bm)
P:
	bG = 0
	aN = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(H) < uint32(aN) {
		I = bG
		goto n
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(bI) <= uint32(H) {
		I = bH
		goto n
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>3)&536870910))))
	I = bJ
n:
	*(*int32)(unsafe.Add(a, _consts[142])) = I
	if uint32(q) < uint32(aN) {
		goto g
	}
	if I != 0 {
		goto g
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(q)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[142])) = bK
g:
	cc = *(*float64)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2016(m, cc, bL)
	a = m.M
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[143]))
	if bN == bM {
		goto Q
	}
	Fn2051(m)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, _consts[142])) = bE
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if aa != 0 {
		y = w
		K = aO
		goto f
	}
	J = 1
	if uint32(r) < 3 {
		i = J
		goto b
	}
	if r != 4 {
		bn = j
		goto R
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		i = J
		goto b
	}
	bn = base.F64_add(j, float64(-2.251799813685248e+15))
R:
	t = base.I32_trunc_sat_f64_s(bn)
	if t == 0 {
		i = J
		goto b
	}
	if t < 1 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(bO) <= uint32(t) {
		goto o
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[150]))
	if aQ == aP {
		i = aP
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[151]))
	aT = aQ + -1
	ag = base.I64_extend_i32_u(t)<<8 | base.I64_extend_i32_u(r&255) | int64(-9223372036854775807-1)
	bd = 33
	be = (int64(uint64(ag)>>(uint(bd)%64)) ^ ag) * -49064778989728563
	aU = aT & base.I32_wrap_i64(int64(uint64(be)>>(uint(bd)%64))^be)
	bf = *(*int64)(unsafe.Add(a, uint32(aS+aU<<3)))
	if bf == 0 {
		i = aR
		goto b
	}
	aV = aU
	bg = bf
S:
	if bg != ag {
		goto T
	}
	ad = 1
p:
	if ad != 0 {
		goto U
	}
	aY = w
V:
	y = aY
	K = aO
f:
	aZ = 8
	a0 = au + -1
	if a0 != 0 {
		w = y
		W = W + aZ
		x = K
		au = a0
		X = X + aZ
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, _consts[162]))
	z = y
	A = bS
e:
	a1 = P + 1
	if a1 < A {
		u = z
		B = A
		P = a1
		goto t
	}
	a2 = z
s:
	m.G0 = b + 96
	return a2
u:
	k = al
	goto v
x:
	n = ao
	goto y
A:
	v = f
	goto B
D:
	as = ar
	goto E
G:
	if c&4398046511104 != 0 {
		av = b + 80
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto h
J:
	if p&4398046511104 != 0 {
		aB = b + 64
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
		cb = *(*float64)(unsafe.Add(a, uint32(b)+64))
		ae = b0
		j = cb
		goto j
	}
	a6 = int64(uint64(p)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	bk = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = bk
	ae = a6
	j = bk
	goto j
a:
	aa = h
	goto l
k:
	bA = *(*int32)(unsafe.Add(a, _consts[45]))
	Z = bA + int32(uint32(s)>>5)&134217696
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	aK = int32(uint32(s) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(aK)) % 64)
	if b1&bc == 0 {
		h = 0
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[141]))
	if bC == bB {
		goto q
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if base.B2i32(b2&bc == 0) == 0 {
		goto q
	}
	aa = 1
	goto l
M:
	aJ = (aI + 1) & aG
	bb = *(*int64)(unsafe.Add(a, uint32(aF+aJ<<3)))
	if base.B2i32(bb == 0) == 0 {
		aI = aJ
		ba = bb
		goto L
	}
	h = aE
	goto a
q:
	b3 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	h = base.I32_wrap_i64(int64(uint64(b3)>>(uint(base.I64_extend_i32_u(aK&63))%64))) & 1
	goto a
N:
	if c&4398046511104 != 0 {
		aL = b + 48
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto m
b:
	ad = i
	goto p
o:
	bP = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = bP + int32(uint32(t)>>5)&134217696
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)))
	aX = int32(uint32(t) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aX)) % 64)
	if b8&bi == 0 {
		i = 0
		goto b
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[141]))
	if bR == bQ {
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if base.B2i32(b9&bi == 0) == 0 {
		goto r
	}
	ad = 1
	goto p
T:
	aW = (aV + 1) & aT
	bh = *(*int64)(unsafe.Add(a, uint32(aS+aW<<3)))
	if base.B2i32(bh == 0) == 0 {
		aV = aW
		bg = bh
		goto S
	}
	i = aR
	goto b
r:
	ca = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	i = base.I32_wrap_i64(int64(uint64(ca)>>(uint(base.I64_extend_i32_u(aX&63))%64))) & 1
	goto b
U:
	aY = J
	goto V
}
func Fn2143(m *base.Module, l0 float64) float64 {
	h := m.M
	var b, n, i, j int64
	var o, a, p, d, q, r, s, e, f, k, x, t, u, y, z, A float64
	var c, v, l float64
	var g, w int32
	b = base.I64_reinterpret_f64(l0)
	if 854320534781951 < uint64(b+-4606619468846596096) {
		goto c
	}
	if b != 4607182418800017408 {
		goto d
	}
	return float64(0)
b:
	j = i + -4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	x = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[164])))
	w = 20
	t = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(j)>>52)) << (uint(w) % 32) >> (uint(w) % 32))
	u = base.F64_add(x, base.F64_mul(t, float64(0.6931471805598903)))
	y = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[165])))
	z = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[166])))
	A = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[167])))
	c = base.F64_mul(y, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), z), A))
	v = base.F64_add(u, c)
	l = base.F64_mul(c, c)
	return base.F64_add(v, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(t, float64(5.497923018708371e-14)), base.F64_add(c, base.F64_sub(u, v))), base.F64_mul(l, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(c, l), base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(l, base.F64_add(base.F64_mul(c, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
a:
	return k
d:
	a = base.F64_add(l0, float64(-1))
	p = base.F64_mul(a, float64(1.34217728e+08))
	d = base.F64_sub(base.F64_add(a, p), p)
	q = float64(-0.5)
	r = base.F64_mul(base.F64_mul(d, d), q)
	s = base.F64_add(a, r)
	e = base.F64_mul(a, a)
	f = base.F64_mul(a, e)
	k = base.F64_add(s, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(e, float64(0.19999999999320328))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(e, float64(-0.12499997863982555))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(e, float64(0.09181994006195467))), base.F64_mul(f, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(r, base.F64_sub(a, s)), base.F64_mul(base.F64_add(a, d), base.F64_mul(base.F64_sub(a, d), q)))))
	goto a
c:
	if 9232379236109516800 <= uint64(b+-9218868437227405312) {
		i = b
		goto b
	}
	if base.F64_ne(l0, float64(0)) == 0 {
		return math.Float64frombits(uint64(0xfff0000000000000))
	}
	if b == 9218868437227405312 {
		return l0
	}
	o = math.Float64frombits(uint64(0x7ff8000000000000))
	if b < 0 {
		k = o
		goto a
	}
	n = 9218868437227405312
	if b&n == n {
		k = o
		goto a
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto b
}
