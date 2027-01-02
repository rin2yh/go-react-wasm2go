package p290

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p289"
	"math"
	"unsafe"
)

func Fn87(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, j, n, o, h, I, J, p, K, L, e, i, N int32
	var c, q, O, P, Q, R, S, T, U, V, W int32
	var d, X, r, s, Y, Z, aa, ab, ac, ad, ae, af, ag, t, ah, ai int64
	var aj, ak, al, am, an, ao, u, v, w, ap, k, x, y, z, A, aq int64
	var l, B, C, ar, as, at, au, av, aw, ax, ay int64
	var az, f, g, aA, D, E float64
	F = m.G0
	b = F - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	n = j + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	az = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = az
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+304, 2)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = base.I32_trunc_sat_f64_u(g)
	h = j + o
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4692702708086341632
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(J)
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	if p != 0 {
		goto j
	}
	K = Fn10115(m, 521960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn9394(m, b+224, b+176, 2317632, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	e = b + 208
	i = b + 144
	N = m.G0
	c = N - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto l
	}
	if q != 33 {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	Fn8721(m, c+32, c+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(t+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+208))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(p)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aA))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+288, 2)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn10157(m, b+272, b+112, 376, 4452072)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9306(m, b+224, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = r + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto p
	}
	w = v
q:
	k = w
h:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	y = x + -1
	if 3 < uint64(y) {
		goto c
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto s
	}
	A = z
t:
	l = A
i:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn9895(m, b+256, b+64, b+48, b+32, 2, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto u
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10004(m, l0, b+16, b)
	a = m.M
v:
	m.G0 = b + 2384
	return
n:
	if t == 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	R = Fn10003(m, b+128)
	a = m.M
	if R == 0 {
		goto g
	}
	goto f
b:
	k = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
o:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	ap = Fn9997(m, f)
	a = m.M
	k = ap
	goto h
p:
	w = 9221120237041090560
	goto q
c:
	l = x<<43 | base.I64_extend_i32_u(o) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	aq = Fn9997(m, g)
	a = m.M
	l = aq
	goto i
s:
	A = 9221120237041090560
	goto t
u:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto v
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, c, j, y, z, A, B, C, D, k, d, E, e int32
	var g, F, l, n, o, G, H, I, J int32
	var f, p, K, L, N, q, r, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah, s, t, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, i, u, ax, ay float64
	v = m.G0
	b = v - 2480
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = c + l1
	aw = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aw
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	Fn10157(m, b+368, b+272, 376, 2972760)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	Fn8763(m, b+304, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	r = 4687678764581126144
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	Fn9218(m, b+352, b+240, b+224, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn9876(m, b+400, b+192, b+176, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn10157(m, b+2464, b+128, 245624, 2972832)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i
	if 1 < uint64(h+-1) {
		goto g
	}
	u = float64(0)
	if base.F64_gt(i, u)|base.F64_lt(i, u) == 1 {
		goto c
	}
d:
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
h:
	m.G0 = b + 2480
	return
a:
	return
c:
	k = 0
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto i
	}
	d = k
j:
	if d == 0 {
		e = k
		goto k
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
k:
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[4])))
	if int32(uint32(g)>>16) != e {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + F
	n = g & 65535
	o = n << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = af
	ay = *(*float64)(unsafe.Add(a, uint32(l+o+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = ay
f:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn10157(m, b+336, b+80, 128032, 2972976)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn10157(m, b+320, b+64, 128040, 2973048)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
g:
	if h == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	D = Fn10003(m, b+112)
	a = m.M
	if D == 0 {
		goto d
	}
	goto c
i:
	d = base.I32_trunc_sat_f64_u(ax)
	goto j
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn9162(m, b+2464, b+96, 244344, 2972904)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, v, T, n, i, w, o, p, c, x, U, V, y int32
	var W, X, Y, Z, aa, z, ab, f, ac, A, B, ad, g, ae int32
	var j, C, af, ag, ah, ai, d, aj, q, D, ak, al, r, am, an, s int64
	var e, E, F, ao, ap, h, aq, ar, as, G, H, at, au, k, av, aw int64
	var ax, I int64
	var ay, az, aA, J, aB, t, u, K, L, l, N, O, P float64
	Q = m.G0
	b = Q - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(R-(b+240)) < 131073 {
		goto h
	}
	Fn8678(m, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = 0
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if C == 72 {
		n = v
		goto k
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	Fn9115(m, b+224, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn10116(m, b+112)
	a = m.M
	az = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = base.I32_trunc_sat_f64_u(az)
k:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	w = base.I32_trunc_sat_f64_u(ay)
	o = i + w
	p = i + n
	c = v
i:
	if C != 72 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x <= c {
		goto c
	}
	if uint32(x) <= uint32(c) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(U) <= uint32(c) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+V+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	t = base.F64_reinterpret_i64(d)
	r = 1
j:
	l = t
	f = c + 1
	h = r
d:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9886(m, b+144, b+48, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(G+-1) {
		goto n
	}
	A = 1
	N = *(*float64)(unsafe.Add(a, uint32(b)+144))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == A {
		c = f
		goto i
	}
	g = A
	k = 2
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if av != 0 {
		goto o
	}
	if n == 0 {
		goto p
	}
o:
	Fn10117(m)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9116(m, b+192, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
p:
	if g != 0 {
		goto q
	}
	I = 2
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	if g != 0 {
		goto s
	}
	P = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2288
	return
a:
	return
c:
	g = 0
	k = 0
	goto e
l:
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn9207(m, b+192, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	u = *(*float64)(unsafe.Add(a, uint32(b)+192))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(Y) < 3 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(Z) <= 2 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aa)+16))
	if e == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(F+-1) {
		goto v
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+160))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto c
	}
	l = u
	f = c
	h = s
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(w)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9424(m, b+192, b+64, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+192))
	t = aB
	r = al
	goto j
m:
	if d&4398046511104 == 0 {
		goto w
	}
	y = b + 192
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+192))
	J = aA
	q = aj
x:
	if base.I32_wrap_i64(q) != 0 {
		t = J
		r = q
		goto j
	}
	goto b
w:
	J = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	q = int64(uint64(d)>>43) & 255
	goto x
f:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	goto g
u:
	if e&4398046511104 != 0 {
		z = b + 160
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
v:
	if F == 0 {
		l = u
		f = c
		h = s
		goto d
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	ab = Fn10003(m, b+80)
	a = m.M
	if ab != 0 {
		goto c
	}
	l = u
	f = c
	h = s
	goto d
n:
	B = 1
	H = 2
	if G == 0 {
		g = B
		k = H
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	ad = Fn10003(m, b+16)
	a = m.M
	if ad != 0 {
		c = f
		goto i
	}
	g = B
	k = H
	goto e
q:
	I = k
	goto r
s:
	P = float64(0)
	goto t
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, f, C, k, D, E, F, G, l, H, g, h, I int32
	var d, J, i, K, L int32
	var c, N, O, P, Q, R, j, n, e, o, p, S, T, q, r, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, s, ae, af, t, u, v, w int64
	var x, ag, ah, ai, aj, ak, al, am, an, ao, y int64
	var ap, aq, ar, as, at, au float64
	z = m.G0
	b = z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	f = base.I32_wrap_i64(N)
	if uint32(f+-80) < 12 {
		e = c
		goto b
	}
	if f == 72 {
		e = 0
		goto b
	}
	if f == 195 {
		e = 0
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Fn9115(m, b+432, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	Fn10116(m, b+224)
	a = m.M
	ap = *(*float64)(unsafe.Add(a, uint32(b)+432))
	k = base.I32_trunc_sat_f64_u(ap)
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	n = j & 4294967295
	if n != 0 {
		goto d
	}
	if k != 0 {
		goto d
	}
	e = j
b:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Fn9878(m, b+400, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn9878(m, b+384, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	s = e
e:
	if s != 0 {
		goto f
	}
	if l == 0 {
		goto g
	}
f:
	Fn10117(m)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn9116(m, b+256, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	aq = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aq
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	d = g + I
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	ar = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ar
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	as = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = as
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + J
	w = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	at = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	au = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = au
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn774(m, b+256, K, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2496
		return
	}
a:
	return
d:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	Fn9207(m, b+400, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	Fn9207(m, b+384, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = base.B2i32(n == 0) | base.B2i32(k != 0)
	s = j
	goto e
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, f, C, k, D, E, F, G, l, H, g, h, I int32
	var d, J, i, K, L int32
	var c, N, O, P, Q, R, j, n, e, o, p, S, T, q, r, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, s, ae, af, t, u, v, w int64
	var x, ag, ah, ai, aj, ak, al, am, an, ao, y int64
	var ap, aq, ar, as, at, au float64
	z = m.G0
	b = z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	f = base.I32_wrap_i64(N)
	if uint32(f+-80) < 12 {
		e = c
		goto b
	}
	if f == 72 {
		e = 0
		goto b
	}
	if f == 195 {
		e = 0
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Fn9115(m, b+432, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	Fn10116(m, b+224)
	a = m.M
	ap = *(*float64)(unsafe.Add(a, uint32(b)+432))
	k = base.I32_trunc_sat_f64_u(ap)
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	n = j & 4294967295
	if n != 0 {
		goto d
	}
	if k != 0 {
		goto d
	}
	e = j
b:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Fn9878(m, b+400, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn9878(m, b+384, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	s = e
e:
	if s != 0 {
		goto f
	}
	if l == 0 {
		goto g
	}
f:
	Fn10117(m)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn9116(m, b+256, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	aq = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aq
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	d = g + I
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	ar = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ar
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	as = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = as
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + J
	w = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	at = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	au = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = au
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn774(m, b+256, K, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2496
		return
	}
a:
	return
d:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	Fn9207(m, b+400, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	Fn9207(m, b+384, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = base.B2i32(n == 0) | base.B2i32(k != 0)
	s = j
	goto e
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, k, d, e, z, f, i, A, l, n, o, B, C int32
	var p, g, D, h, j, E, q, r, s, F, G, H, I, J, K, L int32
	var c, N, O, P, Q, t, u, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, v int64
	var av, aw, ax, ay float64
	w = m.G0
	b = w - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + A
	n = i & 65535
	o = n << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	aw = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aw
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	Fn10157(m, b+352, b+208, 266896, 3444360)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto j
	}
	g = p
k:
	if g == 0 {
		h = p
		goto l
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = D
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	q = d + E
	r = j & 65535
	s = r << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	ay = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ay
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn10157(m, b+320, b+176, 130592, 3444504)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn9870(m, b+304, b+160, b+144, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	Fn10157(m, b+288, b+112, 130592, 3444576)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn10157(m, b+272, b+96, 128032, 3444648)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn10157(m, b+256, b+80, 128016, 3444720)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9933(m, b+240, b+64, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2432
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(av)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn9162(m, b+240, b+224, 245368, 3444288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(ax)
	goto k
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	Fn9162(m, b+240, b+192, 244872, 3444432)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, K, k, L, N, O, l, P, n, o, h int32
	var d, Q, R, S, T, c, p, U, e, V, q, W int32
	var r, s, X, Y, t, u, v, Z, aa, ab, ac, w, x, ad, ae, i int64
	var af, y, z, ag, ah, ai, aj, A, B, ak, al, am, an, f, ao, ap int64
	var aq, ar, as, at, au, av int64
	var aw, ax, C, ay, az, j, g, D, E float64
	F = m.G0
	b = F - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	Fn9878(m, b+416, b+256, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if base.I32_wrap_i64(t) != 4 {
		goto c
	}
	u = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn9070(m, b+384, 3, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+384))
	C = aw
d:
	w = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn9878(m, b+384, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	if base.I32_wrap_i64(i) != 4 {
		goto e
	}
	y = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn9070(m, b+384, 3, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = ay
f:
	g = base.F64_mul(C, j)
	if base.F64_lt(g, float64(1)) == 0 {
		E = float64(0)
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	D = base.F64_sub(j, g)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	E = base.F64_mul(base.F64_div(D, base.F64_sub(float64(1), g)), float64(100))
g:
	P = 3
	n = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	h = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(Q) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = d + o
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = 72
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(d)>>4)))) = uint8(S)
	c = d
i:
	p = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	e = U + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn9878(m, b+320, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	q = 0
	Fn10112(m, c, q, b+64)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_mul(g, float64(100))
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(c)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == q {
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2480
	return
a:
	return
c:
	if t == 1 {
		k = b + 416
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn9067(m, b+384, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = b + 384
l:
	ax = *(*float64)(unsafe.Add(a, uint32(k)))
	C = base.F64_div(ax, float64(100))
	goto d
e:
	if i == 1 {
		l = b + 416
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn9067(m, b+384, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = b + 384
m:
	az = *(*float64)(unsafe.Add(a, uint32(l)))
	j = base.F64_div(az, float64(100))
	goto f
h:
	T = Fn10019(m, o, 72)
	a = m.M
	c = T
	goto i
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto k
}
func Fn1169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, v, g, h, l, N, n, o, w, p, c, x, O int32
	var P, y, Q, R, S, T, U, z, V, i, W, X, Y int32
	var d, Z, aa, ab, ac, e, ad, q, A, ae, af, r, ag, ah, s, f int64
	var B, C, ai, aj, j, D, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var E int64
	var F, au, av, G, aw, t, u, H, I, k, ax float64
	J = m.G0
	b = J - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(K-(b+288)) < 131073 {
		goto g
	}
	Fn8678(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	F = *(*float64)(unsafe.Add(a, uint32(h)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_extend_i32_u(l)
	if l == 72 {
		n = v
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn9115(m, b+256, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn10116(m, b+128)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(b)+256))
	n = base.I32_trunc_sat_f64_u(au)
i:
	o = g + n
	w = base.I32_trunc_sat_f64_u(F)
	p = g + w
	c = v
j:
	if l != 72 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x <= c {
		goto c
	}
	if uint32(x) <= uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(O) <= uint32(c) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+P+c<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	t = base.F64_reinterpret_i64(e)
	r = 1
h:
	i = c + 1
	k = t
	j = r
d:
	ax = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn10157(m, b+208, b+48, 711600, 5445312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9870(m, b+192, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		c = i
		goto j
	}
a:
	return
c:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if ar != 0 {
		goto m
	}
	if n == 0 {
		goto n
	}
m:
	Fn10117(m)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn9116(m, b+192, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
n:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2336
	return
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn9207(m, b+192, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	u = *(*float64)(unsafe.Add(a, uint32(b)+192))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(S) < 3 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(T) <= 2 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+U)+16))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(C+-1) {
		goto p
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+160))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		i = c
		k = u
		j = s
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(w)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn9424(m, b+192, b+64, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+192))
	t = aw
	r = af
	goto h
l:
	if e&4398046511104 == 0 {
		goto q
	}
	y = b + 192
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	av = *(*float64)(unsafe.Add(a, uint32(b)+192))
	G = av
	q = ad
r:
	if base.I32_wrap_i64(q) != 0 {
		t = G
		r = q
		goto h
	}
	goto b
q:
	G = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	q = int64(uint64(e)>>43) & 255
	goto r
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	goto f
o:
	if f&4398046511104 != 0 {
		z = b + 160
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
p:
	if C == 0 {
		i = c
		k = u
		j = s
		goto d
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	V = Fn10003(m, b+96)
	a = m.M
	if V != 0 {
		goto c
	}
	i = c
	k = u
	j = s
	goto d
}
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, b, Q, R, s, g, h, S, i, l, T, t, u, v, U, V int32
	var W, X, n, c, d, e, f float64
	var Y, Z, aa, ab, ac, ad, w, j, k, x, y, z, A, ae, o, B int64
	var C, D, af, p, E, F, G, H, I, ag, q, J, K, L, N, ah int64
	var r, ai, aj, ak, al, am, an, O int64
	P = m.G0
	b = P - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Q-(b+176)) < 131073 {
		goto e
	}
	Fn8678(m, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
e:
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto m
	}
	h = s
n:
	if h == 0 {
		i = s
		goto o
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = S
o:
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[12])))
	if int32(uint32(l)>>16) != i {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	t = g + T
	u = l & 65535
	v = u << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	X = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = X
p:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto q
	}
	n = *(*float64)(unsafe.Add(a, uint32(l3)))
	if j != 7 {
		k = j
		c = n
		goto h
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		k = j
		c = n
		goto h
	}
q:
	k = 2
	c = float64(0)
h:
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = w + -1
	if 3 < uint64(y) {
		goto a
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto r
	}
	z = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(z) {
		goto s
	}
	A = z
t:
	o = A
i:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	B = k + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	C = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(C) {
		goto v
	}
	D = C
w:
	p = D
j:
	E = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	e = *(*float64)(unsafe.Add(a, uint32(l4)))
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto c
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	H = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(H) {
		goto y
	}
	I = H
z:
	q = I
k:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	K = J + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto B
	}
	N = L
C:
	r = N
l:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn9895(m, b+144, b+40, b+24, b+8, 7, b+72)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
		m.G0 = b + 2224
		return
	}
f:
	return
m:
	h = base.I32_trunc_sat_f64_u(W)
	goto n
g:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn9162(m, b+144, b+56, 444960, 4021008)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	goto p
a:
	o = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
r:
	if base.F64_ge(d, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto a
	}
D:
	ae = Fn9997(m, d)
	a = m.M
	o = ae
	goto i
s:
	A = 9221120237041090560
	goto t
b:
	p = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	af = Fn9997(m, c)
	a = m.M
	p = af
	goto j
v:
	D = 9221120237041090560
	goto w
c:
	q = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
x:
	if base.F64_ge(e, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
F:
	ag = Fn9997(m, e)
	a = m.M
	q = ag
	goto k
y:
	I = 9221120237041090560
	goto z
d:
	r = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
A:
	if base.F64_ge(f, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
G:
	ah = Fn9997(m, f)
	a = m.M
	r = ah
	goto l
B:
	N = 9221120237041090560
	goto C
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	o = *(*float64)(unsafe.Add(a, uint32(f)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var d, G, H, I, J, e, f, K, L, N, O, P, Q, g, h, R int64
	var S, T, U, V, W, i, j, X, Y, Z, aa, ab, ac, ad, k, l int64
	var n, c, o, p, q, ae, af, ag, ah int64
	r = m.G0
	b = r - 2528
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	u = Fn10129(m, b+272, 693632, 6)
	a = m.M
	if u != 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	v = Fn10129(m, b+256, 693632, 6)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	f = 4694205465603604480
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	Fn10004(m, l0, b+240, b+224)
	a = m.M
a:
	m.G0 = b + 2528
	return
b:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694205465603604480
	goto a
f:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	x = Fn10129(m, b+208, 623968, 6)
	a = m.M
	if x != 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	y = Fn10129(m, b+192, 623968, 6)
	a = m.M
	if y == 0 {
		goto i
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto j
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	h = 4693607056400187392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto a
i:
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	A = Fn10129(m, b+144, 589576, 7)
	a = m.M
	if A != 0 {
		goto k
	}
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	B = Fn10129(m, b+128, 589576, 7)
	a = m.M
	if B == 0 {
		goto l
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = 4693311631369699328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693607056400187392
	goto a
l:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if Z&4294967167 != 67 {
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ab
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4695956162992930816
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	Fn10143(m, b+384, 3, b+288)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	o = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9118(m, b+2512, b+64, b+48, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn10015(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693311631369699328
	goto a
n:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	Fn9072(m, b+2512, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, K, k, L, N, O, l, P, n, o, h int32
	var e, Q, R, S, T, c, p, U, f, V, q, W int32
	var r, s, X, Y, t, u, v, Z, aa, ab, ac, w, x, ad, ae, i int64
	var af, y, z, ag, ah, ai, aj, A, B, ak, al, am, an, g, ao, ap int64
	var aq, ar, as, at, au, av int64
	var aw, ax, d, ay, az, C, D, j, E float64
	F = m.G0
	b = F - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	Fn9878(m, b+416, b+256, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if base.I32_wrap_i64(t) != 4 {
		goto c
	}
	u = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn9070(m, b+384, 3, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = aw
d:
	w = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn9878(m, b+384, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	if base.I32_wrap_i64(i) != 4 {
		goto e
	}
	y = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn9070(m, b+384, 3, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	C = ay
f:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = d
	D = float64(0)
	j = base.F64_add(base.F64_mul(C, base.F64_sub(float64(1), d)), d)
	if base.F64_gt(j, D) == 0 {
		E = D
		goto g
	}
	E = base.F64_mul(base.F64_div(d, j), float64(100))
g:
	P = 3
	n = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	h = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(Q) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = e + o
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = 72
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(e)>>4)))) = uint8(S)
	c = e
i:
	p = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	f = U + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn9878(m, b+320, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	q = 0
	Fn10112(m, c, q, b+64)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = E
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_mul(j, float64(100))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(c)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == q {
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2480
	return
a:
	return
c:
	if t == 1 {
		k = b + 416
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn9067(m, b+384, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = b + 384
l:
	ax = *(*float64)(unsafe.Add(a, uint32(k)))
	d = base.F64_div(ax, float64(100))
	goto d
e:
	if i == 1 {
		l = b + 416
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn9067(m, b+384, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = b + 384
m:
	az = *(*float64)(unsafe.Add(a, uint32(l)))
	C = base.F64_div(az, float64(100))
	goto f
h:
	T = Fn10019(m, o, 72)
	a = m.M
	c = T
	goto i
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto k
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, L, N, j, O, P, Q, k, R, l, n, h int32
	var d, S, T, U, V, c, o, W, e, X, p, Y int32
	var q, r, Z, aa, s, t, u, ab, ac, ad, ae, v, w, af, ag, i int64
	var ah, x, y, ai, aj, ak, al, z, A, am, an, ao, ap, f, aq, ar int64
	var as, at, au, av, aw, ax int64
	var ay, az, B, aA, aB, C, D, E, g, F, G float64
	H = m.G0
	b = H - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	Fn9878(m, b+416, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if base.I32_wrap_i64(s) != 4 {
		goto c
	}
	t = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Fn9070(m, b+384, 3, b+208, b+192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	B = ay
d:
	v = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn9878(m, b+384, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	if base.I32_wrap_i64(i) != 4 {
		goto e
	}
	x = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn9070(m, b+384, 3, b+128, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+384))
	C = aA
f:
	D = float64(1)
	E = base.F64_sub(D, C)
	g = base.F64_sub(E, B)
	if base.F64_lt(g, D) == 0 {
		G = float64(0)
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	F = base.F64_sub(E, g)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	G = base.F64_mul(base.F64_div(F, base.F64_sub(float64(1), g)), float64(100))
g:
	R = 3
	l = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[8]))))
	h = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(S) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = d + n
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = 72
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(d)>>4)))) = uint8(U)
	c = d
i:
	o = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	e = W + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn9878(m, b+320, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	p = 0
	Fn10112(m, c, p, b+64)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_mul(g, float64(100))
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(c)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == p {
		goto j
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2480
	return
a:
	return
c:
	if s == 1 {
		j = b + 416
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	Fn9067(m, b+384, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = b + 384
l:
	az = *(*float64)(unsafe.Add(a, uint32(j)))
	B = base.F64_div(az, float64(100))
	goto d
e:
	if i == 1 {
		k = b + 416
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	Fn9067(m, b+384, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = b + 384
m:
	aB = *(*float64)(unsafe.Add(a, uint32(k)))
	C = base.F64_div(aB, float64(100))
	goto f
h:
	V = Fn10019(m, n, 72)
	a = m.M
	c = V
	goto i
j:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto k
}
func Fn2320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, p, c, L, N, q, r, s, t, O, P, k, Q int32
	var R, S int32
	var u, v, T, f, U, V, j, w, W, x, X, Y, e, y, z, A int64
	var Z, l, B, C, aa, n, D, E, ab, o, ac, ad, ae, af, ag, ah int64
	var ai, g, F, d, aj, h, i, G, H float64
	I = m.G0
	b = I - 2288
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	ai = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ai
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn10157(m, b+2272, b+96, 503448, 4383672)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = g
	if 1 < uint64(f+-1) {
		goto j
	}
	F = float64(0)
	if base.F64_gt(g, F)|base.F64_lt(g, F) != 1 {
		goto b
	}
	j = f
	d = g
e:
	aj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = aj
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = w
	h = *(*float64)(unsafe.Add(a, uint32(c)+40))
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	W = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn10157(m, b+192, b+64, 503464, 4383744)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(x+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+192))
	H = float64(0)
	k = base.F64_gt(G, H) | base.F64_lt(G, H)
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	y = j + -1
	if 3 < uint64(y) {
		goto c
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto l
	}
	z = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(z) {
		goto m
	}
	A = z
n:
	l = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	switch s + -1 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	}
q:
	n = base.I64_extend_i32_u(s)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
h:
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	switch t + -1 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
t:
	o = base.I64_extend_i32_u(t)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
i:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(k) | -2234207627640832
	Fn9927(m, l0, 2, R+4357, b+32, Q, b+16, b, 4, b+112)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
b:
	q = 0
	r = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+r))) = q
	j = 72
	d = base.F64_convert_i32_u(r)
	goto e
j:
	if f == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	N = Fn10003(m, b+80)
	a = m.M
	if N != 0 {
		j = f
		d = g
		goto e
	}
	goto b
k:
	if base.B2i32(x == 0) != 0 {
		k = 0
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	P = Fn10003(m, b+48)
	a = m.M
	k = P
	goto f
c:
	l = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
l:
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
u:
	Z = Fn9997(m, d)
	a = m.M
	l = Z
	goto g
m:
	A = 9221120237041090560
	goto n
p:
	if base.F64_ge(i, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto q
	}
v:
	aa = Fn9997(m, i)
	a = m.M
	n = aa
	goto h
o:
	B = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(B) {
		goto w
	}
	C = B
x:
	n = C
	goto h
w:
	C = 9221120237041090560
	goto x
s:
	if base.F64_ge(h, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto t
	}
y:
	ab = Fn9997(m, h)
	a = m.M
	o = ab
	goto i
r:
	D = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(D) {
		goto z
	}
	E = D
A:
	o = E
	goto i
z:
	E = 9221120237041090560
	goto A
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, j, n, o, p, h, J, q, K, L, e, i, N int32
	var c, r, O, P, Q, R, S, T, U, V, W int32
	var d, X, s, t, Y, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai int64
	var aj, ak, al, am, an, ao, v, w, x, ap, k, y, z, A, B, aq int64
	var l, C, D, ar, as, at, au, av, aw, ax, ay int64
	var az, f, g, aA, E, F float64
	G = m.G0
	b = G - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	n = j + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	az = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = az
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+304, o)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = base.I32_trunc_sat_f64_u(g)
	h = j + p
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if q != 0 {
		goto j
	}
	K = Fn10115(m, 522376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn9394(m, b+224, b+176, 2317848, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	e = b + 208
	i = b + 144
	N = m.G0
	c = N - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto l
	}
	if r != 33 {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	Fn8721(m, c+32, c+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(u+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+208))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aA))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+288, 2)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn10157(m, b+272, b+112, 376, 4452864)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9306(m, b+224, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = s + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto p
	}
	x = w
q:
	k = x
h:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto s
	}
	B = A
t:
	l = B
i:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9895(m, b+256, b+64, b+48, b+32, 2, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto u
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10004(m, l0, b+16, b)
	a = m.M
v:
	m.G0 = b + 2384
	return
n:
	if u == 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	R = Fn10003(m, b+128)
	a = m.M
	if R == 0 {
		goto g
	}
	goto f
b:
	k = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
o:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	ap = Fn9997(m, f)
	a = m.M
	k = ap
	goto h
p:
	x = 9221120237041090560
	goto q
c:
	l = y<<43 | base.I64_extend_i32_u(p) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	aq = Fn9997(m, g)
	a = m.M
	l = aq
	goto i
s:
	B = 9221120237041090560
	goto t
u:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto v
}
func Fn2543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, o, c, e, R, f, j, S, p, q, r, T, U int32
	var V, W, X, Y, Z, aa, s, t, u, v, g, ab, h, k, ac, w int32
	var x, y, ad, ae int32
	var i, af, ag, ah, ai, z, A, B, aj, ak, al, am, an, ao, C, D int64
	var E, ap, aq, ar, as, at, au, av, aw, F, G, ax, ay, H int64
	var az, aA, I, J, aB, d, K, l, L, n, N, aC, aD float64
	O = m.G0
	b = O - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if af == 7 {
		goto h
	}
	e = o
i:
	if e == 0 {
		f = o
		goto j
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = R
j:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[15])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + S
	q = j & 65535
	r = q << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	aA = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aA
k:
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn10157(m, b+224, b+144, 261352, 2985360)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(B+-1) {
		goto l
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+224))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto e
	}
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2304
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(az)
	goto i
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	Fn9162(m, b+192, b+160, 221424, 2985288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto k
e:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W != 9 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	Fn8798(m, b+208, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if base.I32_wrap_i64(C) != 4 {
		goto o
	}
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn9070(m, b+192, 6, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+192))
	n = aB
p:
	N = float64(0)
	if base.F64_gt(n, N)|base.F64_lt(n, N) != 1 {
		goto b
	}
	v = 0
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto q
	}
	g = v
r:
	if g == 0 {
		h = v
		goto s
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ab
s:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[16])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ac
	x = k & 65535
	y = x << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	aD = *(*float64)(unsafe.Add(a, uint32(w+y+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aD
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9905(m, b+192, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	if B == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	V = Fn10003(m, b+128)
	a = m.M
	if V == 0 {
		goto b
	}
	goto e
m:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	Fn10157(m, b+208, b+112, 46304, 2985432)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto n
o:
	if C == 1 {
		s = b + 208
		goto t
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn9067(m, b+192, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = b + 192
t:
	d = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
v:
	n = base.F64_convert_i32_u(u & 1)
	goto p
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto w
	}
	K = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), K)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto x
	}
	L = l
y:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
w:
	u = t
	goto v
x:
	L = base.F64_add(l, K)
	goto y
q:
	g = base.I32_trunc_sat_f64_u(aC)
	goto r
f:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	Fn9162(m, b+192, b+32, 261368, 2985504)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, j, n, o, p, h, J, q, K, L, e, i, N int32
	var c, r, O, P, Q, R, S, T, U, V, W int32
	var d, X, s, t, Y, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai int64
	var aj, ak, al, am, an, ao, v, w, x, ap, k, y, z, A, B, aq int64
	var l, C, D, ar, as, at, au, av, aw, ax, ay int64
	var az, f, g, aA, E, F float64
	G = m.G0
	b = G - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	n = j + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	az = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = az
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+304, o)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = base.I32_trunc_sat_f64_u(g)
	h = j + p
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if q != 0 {
		goto j
	}
	K = Fn10115(m, 521920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn9394(m, b+224, b+176, 2317560, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	e = b + 208
	i = b + 144
	N = m.G0
	c = N - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto l
	}
	if r != 33 {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	Fn8721(m, c+32, c+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(u+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+208))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aA))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+288, 2)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn10157(m, b+272, b+112, 376, 4451928)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9306(m, b+224, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = s + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto p
	}
	x = w
q:
	k = x
h:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto s
	}
	B = A
t:
	l = B
i:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9895(m, b+256, b+64, b+48, b+32, 2, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto u
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10004(m, l0, b+16, b)
	a = m.M
v:
	m.G0 = b + 2384
	return
n:
	if u == 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	R = Fn10003(m, b+128)
	a = m.M
	if R == 0 {
		goto g
	}
	goto f
b:
	k = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
o:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	ap = Fn9997(m, f)
	a = m.M
	k = ap
	goto h
p:
	x = 9221120237041090560
	goto q
c:
	l = y<<43 | base.I64_extend_i32_u(p) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	aq = Fn9997(m, g)
	a = m.M
	l = aq
	goto i
s:
	B = 9221120237041090560
	goto t
u:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto v
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, b, I, J, h, j, k, o, K, p, L, N, q, r, d, O int32
	var s, P, Q, f, i, R, c, t, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var e, l, ab, ac, u, v, ad, ae, af, ag, ah, ai, aj, ak, al, w int64
	var am, an, ao, ap, aq, ar, as, at, x, y, z, A, au, n, B, C int64
	var av, aw, ax, ay, az, aA, aB, aC int64
	var D, aD, aE, E, g, aF, F, G float64
	H = m.G0
	b = H - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l1, 1)
	a = m.M
	k = h + j
	D = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = D
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(l)
	o = base.I32_wrap_i64(l)
	if uint32(o) < 3 {
		goto h
	}
	Fn10056(m, j)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	p = h + K
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1968)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	aD = *(*float64)(unsafe.Add(a, uint32(p)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aD
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if o == 6 {
		E = D
		u = l
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	N = Fn10113(m, L+7160, j)
	a = m.M
	E = base.F64_convert_i32_u(N)
	u = 6
i:
	q = 3
	Fn9120(m, b+304, q)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	r = base.I32_trunc_sat_f64_u(g)
	d = h + r
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ac)
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683232889314213888
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aE
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = E
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if s != 0 {
		goto j
	}
	P = Fn10115(m, 721848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(P)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn9394(m, b+224, b+184, 2476464, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	f = b + 208
	i = b + 152
	R = m.G0
	c = R - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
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
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(w+-1) {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+208))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
f:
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
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(aF))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+272, b+120, 376, 5484912)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	n = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto r
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2384
	return
n:
	if w == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	V = Fn10003(m, b+136)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
b:
	n = x<<43 | base.I64_extend_i32_u(r) | -2251799813685248
	goto g
o:
	if base.F64_ge(g, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	au = Fn9997(m, g)
	a = m.M
	n = au
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto s
}
func Fn3465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, q, S, T, r, U, d, s, e, V, f, l, W int32
	var t, u, v, X, Y, c, w, g, Z, h, n, aa, x, y, z, ab int32
	var ac, A, i, ad, j, o, ae, B, C, D, af, ag int32
	var k, E, ah, ai, aj, ak, al, am, F, G, an, ao, ap, aq, ar, as int64
	var p, at, au, av, aw, ax, ay, az, H, I, aA, aB, J int64
	var K, L, aC, aD, aE, aF, N, O, aG, aH float64
	P = m.G0
	b = P - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Q-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(E+-1) {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		d = q
		goto e
	}
	c = q
b:
	w = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 7 {
		goto l
	}
	g = w
m:
	if g == 0 {
		h = w
		goto n
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Z
n:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + aa
	y = n & 65535
	z = y << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	aF = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aF
o:
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	at = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	if 1 < uint64(p+-1) {
		goto p
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto c
	}
g:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2240
	return
a:
	return
e:
	s = 0
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto q
	}
	e = s
r:
	if e == 0 {
		f = s
		goto s
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = V
s:
	if f == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[20])))
	if int32(uint32(l)>>16) != f {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	t = d + W
	u = l & 65535
	v = u << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	aD = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aD
t:
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = d
	goto b
k:
	if E == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[0]))
		c = S
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	T = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn10003(m, b+128)
	a = m.M
	if U == T {
		c = r
		goto b
	}
	d = r
	goto e
q:
	e = base.I32_trunc_sat_f64_u(aC)
	goto r
h:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn9162(m, b+144, b+112, 451512, 4015968)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto t
l:
	g = base.I32_trunc_sat_f64_u(aE)
	goto m
f:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Fn9162(m, b+144, b+64, 450728, 4016040)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto o
c:
	A = 0
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw == 7 {
		goto u
	}
	i = A
v:
	if i == 0 {
		j = A
		goto w
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ad
w:
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[21])))
	if int32(uint32(o)>>16) != j {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	B = c + ae
	C = o & 65535
	D = C << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	aH = *(*float64)(unsafe.Add(a, uint32(B+D+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aH
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn9881(m, b+144, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
p:
	if p == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	ac = Fn10003(m, b+48)
	a = m.M
	if ac != 0 {
		goto g
	}
	goto c
u:
	i = base.I32_trunc_sat_f64_u(aG)
	goto v
i:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	Fn9162(m, b+144, b+32, 451544, 4016112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, s, t, u, v, w, x int32
	var y, z int32
	var c, e, A, B, C, f, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var g int64
	var au, h, i float64
	j = m.G0
	b = j - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(k-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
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
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	au = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	Fn10157(m, b+464, b+336, 443896, 3874200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if p != 6 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	Fn8778(m, b+368, b+208)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(f+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn10157(m, b+432, b+64, 128816, 3874416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9876(m, b+352, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
i:
	m.G0 = b + 2544
	return
a:
	return
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	Fn10157(m, b+400, b+320, 96720, 6221544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	Fn10157(m, b+384, b+304, 128816, 6221616)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn9933(m, b+352, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn10157(m, b+448, b+176, 96720, 3874272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn10157(m, b+416, b+160, 128816, 3874344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn9933(m, b+352, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
g:
	if f == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	q = Fn10003(m, b+192)
	a = m.M
	if q == 0 {
		goto d
	}
	goto c
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto i
}
func Fn3905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, g, e, A, i, f, B, j, C, D, E, F, G int32
	var k, d, H, I, l, J, K, L, N, n, c, O, o, P, Q int32
	var h, R, p, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, q int64
	var ae, af, ag, r, s, ah, ai, t, aj, ak, al, am, an int64
	var ao, ap, u, aq, ar, as, v, at, w, au, av, aw float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	ao = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = 3
	Fn9120(m, b+240, i)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = g + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(R)
	B = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681450031209775104
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ap
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ao
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if j != 0 {
		goto c
	}
	C = Fn10115(m, 644352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(C)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn9394(m, b+2352, b+144, 2396832, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	aq = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = aq
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn10157(m, b+2352, b+112, 621792, 4642224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn2987(m, b+2336, l1, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	as = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	k = 5
	Fn9120(m, b+192, k)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = g + base.I32_trunc_sat_f64_u(v)
	H = 49922
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(H)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = as
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if l != 0 {
		goto e
	}
	J = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(J)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9394(m, b+2320, b+64, 2378112, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+192))
	w = at
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn3492(m, b+2352, l1, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	au = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	av = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	n = 5
	Fn9120(m, b+224, n)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = g + base.I32_trunc_sat_f64_u(aw)
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = au
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = av
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if o != 0 {
		goto g
	}
	P = Fn10115(m, 644392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(P)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn9394(m, b+2352, b+16, 2396904, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 2368
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	w = v
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto h
}
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, h, e, c, y, z, A, B, f, C, D, E, g int32
	var F, G, i, H, I, J, K int32
	var d, j, k, l, L, n, N, O, o, P, Q, R, p, S, T, U int64
	var V, W, X, Y, Z, q, aa, ab, ac, ad, ae, af, ag, ah, ai, r int64
	var aj, ak, al, am, an int64
	var ao, ap, aq, ar, s, t, as, at, au, av, u float64
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	c = h + e
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ao
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ap
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	Fn9918(m, b+272, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ar
	n = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 466240, 4230096)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(o+-1) {
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	g = h + E
	au = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = au
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	av = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = av
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn10157(m, b+208, b+80, 467416, 4230240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn9878(m, b+192, b+64, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
j:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(i)
	if i == 0 {
		goto k
	}
	if i != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto e
	}
k:
	Fn10017(m, 42, 97192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	f = h + B
	as = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	R = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	at = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = at
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn10157(m, b+208, b+128, 467440, 4230168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn9878(m, b+192, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	goto j
i:
	if o == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	A = Fn10003(m, b+144)
	a = m.M
	if A == 0 {
		goto d
	}
	goto c
e:
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	J = Fn10113(m, I+3840, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(J)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn9898(m, l0, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = b + 2352
	return
}
func Fn4374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, n, c, d, P, e, j, Q, o, p, q, R, S int32
	var r, f, T, g, k, U, s, t, u, V, W, v, h, X, i, l int32
	var Y, w, x, y, Z, aa, ab int32
	var z, ac, ad, ae, af, A, B, ag, ah, ai, aj, ak, al, am, an, C int64
	var D, E, F, G, H, ao, ap, aq, ar, as, at, au, av, I, J, aw int64
	var ax, ay, az, K int64
	var aA, aB, aC, aD, aE, aF float64
	L = m.G0
	b = L - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(N-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = P
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + Q
	p = j & 65535
	q = p << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	aB = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aB
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn9881(m, b+224, b+160, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	r = 0
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = T
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + U
	t = k & 65535
	u = t << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	aD = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aD
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	E = 4683506667709530112
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9933(m, b+224, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = X
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[29])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + Y
	x = l & 65535
	y = x << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	aF = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aF
q:
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9881(m, b+224, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto r
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
s:
	m.G0 = b + 2320
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aA)
	goto g
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9162(m, b+224, b+176, 444040, 3939504)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aC)
	goto k
d:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn9162(m, b+224, b+128, 241168, 3939576)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aE)
	goto o
e:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn9162(m, b+224, b+32, 444040, 3939648)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
r:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto s
}
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, e, z, f, A, B, C, D, E, F, G, g int32
	var H, I, J, K int32
	var c, L, N, O, P, h, Q, R, S, i, j, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, d, ag, ah, k, ai, l, n, o int64
	var p, aj, ak, al, am, q, r, an, ao, ap, aq int64
	var ar, as, s, t, u, at float64
	v = m.G0
	b = v - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	Fn10157(m, b+464, b+304, 97528, 3558048)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	e = Fn10129(m, b+288, 105472, 19)
	a = m.M
	if e != 0 {
		goto e
	}
	s = base.F64_convert_i32_u(e)
	d = 2
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	if 1 < uint64(d+-1) {
		goto g
	}
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto b
	}
d:
	m.G0 = b + 2528
	return
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ar = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ar
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	Fn10157(m, b+432, b+272, 376, 3558120)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	Fn8763(m, b+384, b+256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	j = 4688764944630415360
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn9218(m, b+416, b+240, b+224, b+208)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Fn10157(m, b+400, b+192, 169440, 3558192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn9870(m, b+352, b+176, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	s = as
	d = af
	goto f
b:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	g = G + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	at = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn10157(m, b+352, b+112, 376, 3558264)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn8763(m, b+336, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	p = 4688764944630415360
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn9218(m, b+352, b+80, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
g:
	if d == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	F = Fn10003(m, b+128)
	a = m.M
	if F != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn4733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, c, h, x, y, z, A, B, C, D, E, i, d int32
	var F, e, g, G, j, k, l, H, I, J int32
	var f, n, K, L, N, o, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, p, q, au, av, aw, ax, r int64
	var ay, s, t, az, aA float64
	u = m.G0
	b = u - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	ay = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	Fn10157(m, b+368, b+288, 445376, 3852240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if y != 6 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn8778(m, b+320, b+192)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(o+-1) {
		goto h
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+320))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto c
	}
d:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn9870(m, b+304, b+80, b+64, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	i = 0
	az = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 7 {
		goto i
	}
	d = i
j:
	if d == 0 {
		e = i
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
k:
	if e == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[30])))
	if int32(uint32(g)>>16) != e {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + G
	k = g & 65535
	l = k << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	aA = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aA
l:
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9881(m, b+304, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
n:
	m.G0 = b + 2464
	return
a:
	return
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	Fn10157(m, b+336, b+272, 96720, 6220824)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	Fn9876(m, b+304, b+256, b+240, b+224, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+352, b+160, 96720, 3852312)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn9876(m, b+304, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
h:
	if o == 0 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	z = Fn10003(m, b+176)
	a = m.M
	if z == 0 {
		goto d
	}
	goto c
i:
	d = base.I32_trunc_sat_f64_u(az)
	goto j
f:
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	Fn9162(m, b+304, b+32, 268064, 3852384)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto n
}
func Fn4781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, j, n, d, o, k, p, F, q, G, e, l, H int32
	var r, s, t, I, J, K, L, N, O, P, Q, f, g, u, v, R int32
	var c, S, T, U, V, w, x, W, X, Y, Z, y, aa, ab, ac, ad int64
	var ae, af, h, ag, ah, ai, aj, ak, al, am, an, i, ao, ap, aq, ar int64
	var z, as, at, au int64
	var av, aw, A, B float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	j = 0
	n = Fn10106(m, j, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + d
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto f
	}
	k = j
g:
	p = d + k
	F = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
b:
	q = 0
	if k == q {
		e = q
		goto h
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	e = G
h:
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+3489792+e<<2&28)))
	if int32(uint32(l)>>16) != e {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = d + H
	s = l & 65535
	t = s << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	aw = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aw
i:
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn9870(m, b+304, b+224, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(y+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+304))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
k:
	m.G0 = b + 2448
	return
a:
	return
f:
	k = base.I32_trunc_sat_f64_u(av)
	goto g
e:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn9162(m, b+320, b+240, 305272, 3489792)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
c:
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if L == 0 {
		goto l
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn10157(m, b+352, b+160, 111680, 3489864)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	Fn9881(m, b+336, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn9870(m, b+320, b+112, b+96, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	if y == 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	K = Fn10003(m, b+176)
	a = m.M
	if K != 0 {
		goto k
	}
	goto c
l:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	Fn9881(m, b+368, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = Fn10049(m, F, 72)
	a = m.M
	g = d + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	u = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn10109(m, f, v, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(f)
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	Fn9301(m, b+320, b+u, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, u, v, w, x, y, d, z, A, B, C, D, E, F, G int32
	var H int32
	var c, g, I, J, K, L, h, i, N, O, P, Q, R, S, T, j int64
	var U, V, W, X, k, Y, Z, aa, ab, e, l, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, f, n, al, am, an, ao, ap, aq, ar, as, at, o int64
	var p, q, au, r, s, av, aw float64
	t = m.G0
	b = t - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+432)) < 131073 {
		goto e
	}
	Fn8678(m, b+432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	p = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto c
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	d = y + l1
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = au
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	Fn10157(m, b+384, b+272, 128488, 2761008)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	Fn10157(m, b+368, b+256, 97528, 2761080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn9878(m, b+416, b+240, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(j+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+416))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto d
	}
i:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = av
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn9924(m, b+320, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aw
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9933(m, b+320, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto j
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
b:
	m.G0 = b + 2480
	return
a:
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto k
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto b
f:
	if g == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	w = Fn10003(m, b+288)
	a = m.M
	if w != 0 {
		goto g
	}
	goto c
k:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto b
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
h:
	if j == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	C = Fn10003(m, b+208)
	a = m.M
	if C != 0 {
		goto i
	}
	goto d
l:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto b
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto b
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, d, c, w, f, x, y, z, g, A, B, C, D int32
	var E int32
	var h, i, j, F, G, H, I, J, K, L, k, l, N, O, P, Q int64
	var R, S, n, o, p, q, T, U, r, V, W, X, Y, Z, aa, ab int64
	var ac, ad, e, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, s, aq, ar, as float64
	t = m.G0
	b = t - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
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
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	al = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = al
	if i != 6 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + w
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	am = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn8974(m, b+2432, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	if o != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_add(s, float64(38))
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9072(m, b+304, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = n
	if n&4294967167 != 67 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
i:
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4691462596409163776
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	as = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4693256655788310528
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4693256587068833792
	Fn10143(m, b+352, 5, b+224)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto j
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2448
	return
a:
	return
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	Fn10157(m, b+2432, b+208, 26152, 6257256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = an
	k = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + z
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ao
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn9876(m, b+2432, b+192, b+176, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
e:
	p = 4630544841867001856
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9558(m, b+2432, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aq
	if r&4294967167 != 67 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	goto g
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn9072(m, b+304, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto k
}
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, g, f, h, A, i, j, B, C, D, E, F int32
	var G, H, I, J, K, L, N int32
	var c, k, l, O, P, Q, R, S, T, U, V, W, X, Y, Z, e int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, n, o, p, q, d, r, s int64
	var aj, ak, al, am, t int64
	var an, u, v, ao float64
	w = m.G0
	b = w - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+448)) < 131073 {
		goto d
	}
	Fn8678(m, b+448)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, z, 1)
	a = m.M
	h = g + f
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = an
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(l+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto e
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 6 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae&4294967167 != 67 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4692603752039841792
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4692604988990423040
	Fn10143(m, b+400, 3, b+304)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	s = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn9118(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn10015(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2496
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = base.B2i32(2 < uint32(i&-5)) & base.B2i32(i&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(j)
	if j == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	Fn9551(m, b+432, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	E = Fn10113(m, D+4543, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(E)
	ao = *(*float64)(unsafe.Add(a, uint32(b)+432))
	F = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ao))+12))
	if F == C {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	Fn10157(m, b+384, b+192, 167048, 4423200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn9870(m, b+400, b+176, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
h:
	if l == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	A = Fn10003(m, b+224)
	a = m.M
	if A == 0 {
		goto b
	}
	goto e
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	Fn9190(m, b+400, b+128, b+112, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn9072(m, b+352, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, n, c, d, P, e, j, Q, o, p, q, R, S int32
	var r, f, T, g, k, U, s, t, u, V, W, v, h, X, i, l int32
	var Y, w, x, y, Z, aa, ab int32
	var z, ac, ad, ae, af, A, B, ag, ah, ai, aj, ak, al, am, an, C int64
	var D, E, F, G, H, ao, ap, aq, ar, as, at, au, av, I, J, aw int64
	var ax, ay, az, K int64
	var aA, aB, aC, aD, aE, aF float64
	L = m.G0
	b = L - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(N-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = P
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + Q
	p = j & 65535
	q = p << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	aB = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aB
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn9881(m, b+224, b+160, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	r = 0
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = T
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[33])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + U
	t = k & 65535
	u = t << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	aD = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aD
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	E = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9933(m, b+224, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = X
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[34])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + Y
	x = l & 65535
	y = x << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	aF = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aF
q:
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9881(m, b+224, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto r
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
s:
	m.G0 = b + 2320
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aA)
	goto g
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9162(m, b+224, b+176, 444040, 3952392)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aC)
	goto k
d:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn9162(m, b+224, b+128, 241168, 3952464)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aE)
	goto o
e:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn9162(m, b+224, b+32, 444040, 3952536)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
r:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto s
}
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, d, A, f, B, C, D, e, E, F, G, H int32
	var h, I, J, K, L, N, i, O, j, k, l, g, P int32
	var c, Q, R, n, S, T, U, V, W, X, Y, Z, o, aa, ab, ac int64
	var ad, ae, af, ag, p, ah, ai, aj, ak, al, am, an, q, ao, ap, r int64
	var aq, ar, as, at, au, av, aw int64
	var ax, s, ay, az, t, aA, aB, aC, u, v float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	Fn10157(m, b+352, b+224, 97168, 5363304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if A != 7 {
		goto c
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(ax) != 0 {
		goto c
	}
	o = 7
	t = float64(0)
f:
	e = d + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	aA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aA
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn10157(m, b+336, b+160, 142488, 5363448)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn206(m, b+288, F, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + H
	aB = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aB
	p = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn10157(m, b+240, b+112, 188824, 5363520)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn10157(m, b+272, b+96, 127048, 5363592)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if K != 72 {
		goto g
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+272))
	L = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aC))))
	v = base.F64_convert_i32_u(L)
h:
	if base.F64_eq(v, float64(0)) != 0 {
		goto d
	}
e:
	j = 0
	k = Fn10106(m, j, 2)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn10109(m, k, j, b+64)
	a = m.M
	l = 1
	g = k
i:
	*(*int32)(unsafe.Add(a, uint32(d+g))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(g)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = b + 2416
		return
	}
a:
	return
c:
	n = 37
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = s
	f = d + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	ay = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ay
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn10157(m, b+304, b+208, 97168, 5363376)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn5778(m, b+240, C, b+192, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	az = *(*float64)(unsafe.Add(a, uint32(b)+240))
	o = Z
	t = az
	goto f
d:
	i = 0
	O = Fn10106(m, i, 2)
	a = m.M
	l = i
	g = O
	goto i
j:
	if base.I32_wrap_i64(q) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto e
	}
	goto d
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn9872(m, b+240, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+240))
	q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if q != 1 {
		goto j
	}
	v = u
	goto h
}
func Fn5937(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, r, s, e, c, t, u, v, w, x, y, z, A, B, C int32
	var f, D, E, F, G, H int32
	var d, j, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var g, X, Y, h, Z, k, l, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, n, ak, al, o int64
	var p, i, am, an, ao float64
	q = m.G0
	a = q - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(r-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	c = e + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+624)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	p = *(*float64)(unsafe.Add(b, uint32(c)+616))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = p
	if j != 72 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(p))+12))
	if t == 0 {
		goto h
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	Fn10157(m, a+288, a+160, 212544, 4490880)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	Fn9881(m, a+304, a+144, a+128)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+624)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	i = *(*float64)(unsafe.Add(b, uint32(c)+616))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = i
	if g != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 1
	z = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(i))))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(z)
	f = a + 288
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 1
	am = *(*float64)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_add(am, float64(-1))
j:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	Fn9878(m, a+272, a+32, a+16)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if n == 0 {
		goto k
	}
	if n != 7 {
		goto e
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		goto e
	}
k:
	E = 195
	*(*uint8)(unsafe.Add(b, uint32(c)+656)) = uint8(E)
	*(*int64)(unsafe.Add(b, uint32(c)+648)) = 4683535255011852288
f:
	Fn10056(m, l1)
	b = m.M
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	m.G0 = a + 2384
	return
a:
	return
g:
	R = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = S
	Fn10157(m, a+256, a+208, 212544, 6255816)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = W
	Fn9881(m, a+240, a+192, a+176)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	P = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	Fn8734(m, a+304, a+112)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
i:
	X = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	Fn9872(m, a+240, a+96)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = h
	Z = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Z
	if base.I32_wrap_i64(h) != 4 {
		goto l
	}
	k = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	aa = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	Fn9070(m, a+240, 1, a+64, a+48)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ad
	goto j
l:
	if h == 1 {
		f = a + 288
		goto d
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = af
	Fn9067(m, a+240, a+80)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = a + 240
	goto d
e:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = al
	Fn8719(m, a+240, a)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+240))
	if base.F64_eq(ao, float64(0)) == 0 {
		G = 195
		*(*uint8)(unsafe.Add(b, uint32(c)+656)) = uint8(G)
		*(*int64)(unsafe.Add(b, uint32(c)+648)) = 4693151033952567296
		goto f
	}
	H = 195
	*(*uint8)(unsafe.Add(b, uint32(c)+656)) = uint8(H)
	*(*int64)(unsafe.Add(b, uint32(c)+648)) = 4693150621635706880
	goto f
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, z, h, A, d, B, C, D, E, F, e, G, H int32
	var I, J int32
	var c, K, L, i, j, k, N, f, O, P, Q, l, R, S, T, U int64
	var V, W, X, Y, n, Z, aa, g, o, p, ab, ac, ad, ae, af, ag int64
	var q, r, ah, ai, aj, ak, s int64
	var al, t, am, an, u, v, ao, ap float64
	w = m.G0
	b = w - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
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
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	Fn10157(m, b+432, b+272, 128032, 5892072)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if A == 5 {
		goto b
	}
	d = h + l1
	al = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = al
	i = 37
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = t
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	am = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn9876(m, b+384, b+256, b+240, b+224, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if l == 0 {
		goto d
	}
	if l != 7 {
		goto f
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto d
	}
f:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	Fn10157(m, b+368, b+192, 128032, 5892144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn6065(m, b+352, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Fn9886(m, b+320, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(n+-1) {
		goto g
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+320))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2512
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = h + l1
	ao = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ao
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	ap = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ap
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn9876(m, b+400, b+112, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn10157(m, b+288, b+48, 111736, 5892216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9901(m, b+288, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
g:
	if n == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	F = Fn10003(m, b+128)
	a = m.M
	if F != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B int32
	var c, C, D, E, F, G, H, d, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, e, f, an, ao, ap, aq, g int64
	var h, i float64
	j = m.G0
	b = j - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(k-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	l = m.ExcPending
	if l != 0 {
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
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	Fn10157(m, b+432, b+304, 98080, 4053624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	Fn9881(m, b+352, b+288, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(d+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
b:
	m.G0 = b + 2496
	return
a:
	return
d:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	Fn10157(m, b+416, b+240, 130592, 4053696)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	r = Fn10129(m, b+224, 127160, 4)
	a = m.M
	if r == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn10157(m, b+400, b+208, 435256, 4053768)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	Fn10157(m, b+384, b+192, 214592, 4053840)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn10157(m, b+368, b+176, 131176, 4053912)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9870(m, b+336, b+160, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto j
	}
	e = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
f:
	if d == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	p = Fn10003(m, b+256)
	a = m.M
	if p == 0 {
		goto e
	}
	goto d
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn10157(m, b+400, b+112, 435256, 4053984)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn10157(m, b+384, b+96, 214592, 4054056)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn10157(m, b+368, b+80, 127160, 4054128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn9870(m, b+336, b+64, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto b
}
func Fn6190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, e, f, A, B, C, h, i, D, l, c, E, F int32
	var n, G, H, o, d, I, J, p, K, L, N int32
	var g, q, O, r, s, P, Q, R, S, T, t, U, u, V, W, X int64
	var Y, Z, v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, j, ao, w, ap, aq, ar, k, as, at, au float64
	x = m.G0
	b = x - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	an = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = an
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+320, b+160, 487464, 5182368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = float64(0)
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		w = j
		goto d
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = base.F64_convert_i32_u(base.B2i32(r != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0))
d:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.B2i32(s == 0) == 0 {
		goto e
	}
	k = j
	h = 7
c:
	i = Fn10106(m, 0, 2)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	l = 3
	Fn9120(m, b+288, l)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = e + base.I32_trunc_sat_f64_u(at)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(D)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	F = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if n != 0 {
		goto f
	}
	G = Fn10115(m, 681120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(G)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn9394(m, b+256, b+128, 2438376, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	Fn10112(m, i, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+i))) = 1
	o = 3
	Fn9120(m, b+272, o)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = e + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(h)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	J = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694097644744605696
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(i)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if p != 0 {
		goto h
	}
	K = Fn10115(m, 681160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(K)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9394(m, b+256, b+80, 2438448, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9876(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
		am = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = am
		m.G0 = b + 2400
		return
	}
a:
	return
e:
	if s != 7 {
		goto j
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		k = j
		h = 7
		goto c
	}
j:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if P&4294967167 != 67 {
		goto k
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
l:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4662254757212061696
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	aq = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4694097850903035904
	Fn10143(m, b+256, 3, b+208)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = ar
	h = C
	goto c
k:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn9072(m, b+256, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto i
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, p, c, g, S, h, k, T, q, r, s, U int32
	var V, W, t, e, X, i, l, Y, u, v, w, x, Z, y, f, aa int32
	var j, n, ab, z, A, B, C, ac, ad, ae int32
	var D, E, af, ag, o, ah, ai, aj, ak, al, F, G, d, H, I, am int64
	var an, ao, ap, aq, J, ar, as, at, au, av, aw int64
	var K, L, ax, N, ay, az, aA float64
	O = m.G0
	b = O - 2304
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(E+-1) {
		goto j
	}
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 895488)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto l
	}
	g = p
m:
	if g == 0 {
		h = p
		goto n
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
n:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[43])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + T
	r = k & 65535
	s = r << 3
	*(*int64)(unsafe.Add(a, uint32(q+s+k&65528)+8)) = 0
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))) = uint8(U)
o:
	F = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn8869(m, b+208, b+96, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = o
	t = 0
	if o == 7 {
		goto p
	}
	e = t
q:
	if e == 0 {
		i = t
		goto r
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	i = X
r:
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[44])))
	if int32(uint32(l)>>16) != i {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Y = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + Y
	v = l & 65535
	w = 3
	x = v << (uint(w) % 32)
	ay = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(u+x+l&65528)+8)) = ay
	*(*uint8)(unsafe.Add(a, uint32(u+v+x&524224))) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < uint32(w) {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	y = 0
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto s
	}
	f = y
t:
	if f == 0 {
		j = y
		goto u
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	j = aa
u:
	if j == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[45])))
	if int32(uint32(n)>>16) != j {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + ab
	A = n & 65535
	B = 3
	C = A << (uint(B) % 32)
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(z+C+n&65528)+8)) = aA
	*(*uint8)(unsafe.Add(a, uint32(z+A+C&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(B) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 2304
	return
j:
	if E == 0 {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	R = Fn10003(m, b+144)
	a = m.M
	if R == 0 {
		goto e
	}
	goto d
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g = base.I32_trunc_sat_f64_u(ax)
	goto m
f:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	Fn9166(m, b+2288, b+128, 895448, b+112, 6119232, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
p:
	e = base.I32_trunc_sat_f64_u(N)
	goto q
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn9166(m, b+2288, b+48, 593160, b+32, 6119304, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto h
s:
	f = base.I32_trunc_sat_f64_u(az)
	goto t
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn9166(m, b+2288, b+16, 895464, b, 6119376, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6758(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I int32
	var c, J, d, e, f, K, L, N, g, O, P, h, Q, R, S, T int64
	var i, U, V, W, X, Y, Z, j, aa, ab, ac, ad, ae, af, k, ag int64
	var ah, ai, l, n, aj, ak, al, am, an, ao int64
	var ap, aq, o, p, q, r, ar, as, at float64
	s = m.G0
	b = s - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	if d == c {
		goto d
	}
	if d != 7 {
		goto g
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto d
	}
g:
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	f = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	Fn9883(m, b+336, b+224, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if N != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	aq = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(aq, float64(1))
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn9877(m, l0, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(i+-1) {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto e
	}
b:
	m.G0 = b + 2416
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	Fn9558(m, b+320, b+192, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto i
e:
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn9913(m, b+272, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(j+-1) {
		goto k
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+272))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto f
	}
	goto b
j:
	if i == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	y = Fn10003(m, b+128)
	a = m.M
	if y == 0 {
		goto b
	}
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(ar))))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(D)
m:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	Fn9067(m, b+256, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	if base.I32_wrap_i64(k) != 4 {
		goto n
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn9010(m, b+256, 1, float64(0), as)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
o:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn9874(m, b+256, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
k:
	if j == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	A = Fn10003(m, b+80)
	a = m.M
	if A == 0 {
		goto b
	}
	goto f
l:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9872(m, b+352, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	at = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_neg(at)
	goto o
}
func Fn6859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, g, c, i, E, F, G, H, k, I, J, K, l int32
	var L, n, d, o, N, O, P int32
	var e, Q, R, p, S, q, T, U, h, r, V, s, W, X, t, u int64
	var f, v, Y, Z, w, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var x int64
	var j, y, al, z, A, am, an, ao, ap, aq, ar float64
	B = m.G0
	b = B - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto f
	}
	y = float64(0)
	if base.F64_gt(j, y)|base.F64_lt(j, y) == 1 {
		goto d
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	k = g + H
	am = *(*float64)(unsafe.Add(a, uint32(k)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = am
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	V = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	Fn9881(m, l0, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	m.G0 = b + 2448
	return
a:
	return
e:
	an = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = an
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	Fn10157(m, b+352, b+176, 217536, 4122312)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	l = g + K
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	ao = *(*float64)(unsafe.Add(a, uint32(l)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ao
	t = 4680779878872645632
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn8872(m, b+2432, b+160, b+144, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = 2
	Fn9120(m, b+320, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = g + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aq
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	if o != 0 {
		goto h
	}
	N = Fn10115(m, 460048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(N)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn9394(m, b+2432, b+112, 2272488, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn9876(m, b+2432, b+80, b+64, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto g
d:
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	al = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn6848(m, b+2432, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(q+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
	goto e
f:
	if i&255 == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	E = Fn10003(m, b+224)
	a = m.M
	if E == 0 {
		goto b
	}
	goto d
j:
	if q == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	G = Fn10003(m, b+192)
	a = m.M
	if G != 0 {
		goto e
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
}
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, k, c, d, C, e, f, D, l, n, o, E, F int32
	var G, H, I, J, K, g, L, N, h, O int32
	var p, P, Q, R, S, i, T, q, U, V, W, X, j, Y, Z, aa int64
	var ab, ac, ad, r, ae, af, ag, ah, ai, aj, ak, al, s, am, an, ao int64
	var ap, aq, ar, as, at int64
	var au, av, aw, ax, t, u, ay, v, w, x, y float64
	z = m.G0
	b = z - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if P == 7 {
		goto j
	}
	d = k
k:
	if d == 0 {
		e = k
		goto l
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
l:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[47])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + D
	n = f & 65535
	o = n << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	av = *(*float64)(unsafe.Add(a, uint32(l+o+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = av
m:
	i = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	if i == 0 {
		goto n
	}
	if i != 7 {
		goto f
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		goto f
	}
n:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
o:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+208))
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto p
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+208))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto g
	}
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(s+-1) {
		goto q
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+208))
	y = float64(0)
	h = base.F64_gt(x, y) | base.F64_lt(x, y)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(h)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto r
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2288
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(au)
	goto k
e:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	Fn9162(m, b+192, b+176, 214592, 4155288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9878(m, b+208, b+160, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto o
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn8719(m, b+192, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_eq(ay, float64(0)) != 0 {
		goto b
	}
	if base.I32_wrap_i64(j) != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	I = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ax))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(I)
t:
	r = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(r+-1) {
		goto u
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+224))
	w = float64(0)
	g = base.F64_gt(v, w) | base.F64_lt(v, w)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(g)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto v
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn10004(m, l0, b+64, b+48)
	a = m.M
	goto c
p:
	if j == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	G = Fn10003(m, b+128)
	a = m.M
	if G == 0 {
		goto b
	}
	goto g
s:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn9872(m, b+224, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto t
u:
	if base.B2i32(r == 0) != 0 {
		g = 0
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	K = Fn10003(m, b+80)
	a = m.M
	g = K
	goto i
v:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto c
q:
	if base.B2i32(s == 0) != 0 {
		h = 0
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	N = Fn10003(m, b+32)
	a = m.M
	h = N
	goto h
r:
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto c
}
func Fn7050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, l, c, e, F, f, i, G, n, o, p, H int32
	var I, J, j, K, q, g, L, h, k, N, r, s, t, O, P, Q int32
	var d, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, u int64
	var af, ag, v, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var w, x, au, av, aw, ax, ay, az, y int64
	var aA, aB, z, A, aC, aD float64
	B = m.G0
	b = B - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn10157(m, b+256, b+176, 127936, 3882624)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X == 7 {
		goto f
	}
	e = l
g:
	if e == 0 {
		f = l
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = F
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[48])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + G
	o = i & 65535
	p = o << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	aB = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aB
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Fn10157(m, b+224, b+144, 171392, 3882768)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(u+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+272))
	A = float64(0)
	j = base.F64_gt(z, A) | base.F64_lt(z, A)
d:
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(j)
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9876(m, b+192, b+112, b+96, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	q = 0
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto k
	}
	g = q
l:
	if g == 0 {
		h = q
		goto m
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = L
m:
	if h == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[49])))
	if int32(uint32(k)>>16) != h {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + N
	s = k & 65535
	t = s << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	aD = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aD
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	Fn9870(m, b+192, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		goto o
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
p:
	m.G0 = b + 2336
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aA)
	goto g
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn9162(m, b+192, b+160, 443768, 3882696)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	if base.B2i32(u == 0) != 0 {
		j = 0
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	J = Fn10003(m, b+128)
	a = m.M
	j = J
	goto d
k:
	g = base.I32_trunc_sat_f64_u(aC)
	goto l
e:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn9162(m, b+192, b+48, 443768, 3882840)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
o:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto p
}
func Fn7098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, s, t, u, v, w, x int32
	var c, f, y, z, g, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av int64
	var aw, h, i, j, k float64
	l = m.G0
	b = l - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	aw = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aw
	if f != 6 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	Fn8778(m, b+336, b+224)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(g+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto d
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9876(m, b+384, b+96, b+80, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
j:
	d = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	if 1 < uint64(d+-1) {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+400))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto l
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn10004(m, l0, b+16, b)
	a = m.M
m:
	m.G0 = b + 2480
	return
a:
	return
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	Fn10157(m, b+352, b+320, 96720, 6234792)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn9933(m, b+400, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	Fn10157(m, b+368, b+192, 96720, 4154352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Fn9933(m, b+384, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto i
h:
	if g == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	q = Fn10003(m, b+208)
	a = m.M
	if q == 0 {
		goto e
	}
	goto d
b:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	goto f
k:
	if d == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	w = Fn10003(m, b+32)
	a = m.M
	if w != 0 {
		goto f
	}
	goto b
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto m
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, f, w, x, y int32
	var c, e, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, d, g, Q, R, S, T, U, V, W, X, Y, Z, aa, h int64
	var i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq int64
	var ar, j, k, as float64
	l = m.G0
	b = l - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if e == c {
		goto d
	}
	if e != 7 {
		goto f
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto d
	}
f:
	if base.I32_wrap_i64(e) != 9 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	Fn8799(m, b+368, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
h:
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn10157(m, b+336, b+176, 222232, 3758568)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn10157(m, b+304, b+160, 222240, 3758640)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Fn10157(m, b+272, b+144, 437736, 3758712)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	g = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	if 1 < uint64(d+-1) {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	Fn7166(m, b+240, l1, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto j
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2448
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	Fn10157(m, b+368, b+208, 46288, 3758496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	f = v + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	as = *(*float64)(unsafe.Add(a, uint32(f)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = as
	goto e
i:
	if d == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	u = Fn10003(m, b+128)
	a = m.M
	if u != 0 {
		goto e
	}
	goto b
j:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto k
}
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, f, w, x, y int32
	var c, e, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, d, g, Q, R, S, T, U, V, W, X, Y, Z, aa, h int64
	var i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq int64
	var ar, j, k, as float64
	l = m.G0
	b = l - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if e == c {
		goto d
	}
	if e != 7 {
		goto f
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto d
	}
f:
	if base.I32_wrap_i64(e) != 9 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	Fn8799(m, b+368, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
h:
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn10157(m, b+336, b+176, 222232, 3755544)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn10157(m, b+304, b+160, 222240, 3755616)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Fn10157(m, b+272, b+144, 437736, 3755688)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	g = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	if 1 < uint64(d+-1) {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	i = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	Fn7166(m, b+240, l1, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto j
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2448
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	Fn10157(m, b+368, b+208, 46288, 3755472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	f = v + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	as = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = as
	goto e
i:
	if d == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	u = Fn10003(m, b+128)
	a = m.M
	if u != 0 {
		goto e
	}
	goto b
j:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto k
}
func Fn7448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var r, a, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var c, d, f, g, h, F, G, H, I, i, J, K, L, N, O, P int64
	var Q, R, S, T, e, j, k, U, V, l, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, n, o, p, q float64
	r = m.G0
	a = r - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(s-(a+496)) < 131073 {
		goto d
	}
	Fn8678(m, a+496)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	u = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if u != 7 {
		goto h
	}
	ao = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto i
	}
h:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	g = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = g
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	Fn9511(m, a+480, a+336, a+320, a+304, a+288)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = I
	Fn8778(m, a+400, a+272)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(i+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+400))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
f:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = an
	Fn8800(m, l0, a+176, a+160)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = a + 2544
	return
a:
	return
i:
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	k = 4693740578343485440
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	Fn9329(m, a+480, a+144, a+128)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	Fn8778(m, a+352, a+112)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(l+-1) {
		goto k
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+352))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
g:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	Fn8800(m, l0, a+16, a)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	L = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = N
	Fn10157(m, a+464, a+240, 97168, 5395128)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = T
	Fn9870(m, l0, a+224, a+208, a+192)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	if i == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = K
	w = Fn10003(m, a+256)
	b = m.M
	if w == 0 {
		goto f
	}
	goto e
c:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	Fn10157(m, a+464, a+80, 97168, 5395200)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = af
	Fn9870(m, l0, a+64, a+48, a+32)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	if l == 0 {
		goto g
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	A = Fn10003(m, a+96)
	b = m.M
	if A == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn7452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, d, I, c, J, K, L, f, N, O, P int32
	var g, Q, R, S, h, T, U, V, i, j, W, X, Y, Z, k, aa int32
	var l, n, ab, ac, ad, ae, o, af, ag, p, q, ah, ai, r, s, aj int64
	var ak, t, u, al, am, v, w, an, ao, x, y, ap, aq, z int64
	var A, B, C, ar, e float64
	D = m.G0
	b = D - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(n+-1) {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto f
	}
b:
	e = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2384
	return
e:
	return
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn10157(m, b+320, b+192, 97528, 5397360)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if d|128 != 195 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+320))
	c = I + base.I32_trunc_sat_f64_u(ar)
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	switch J + -13 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 5:
		goto k
	case 10:
		goto l
	}
a:
	e = float64(0)
	goto c
g:
	C = float64(1)
	if n == 0 {
		e = C
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	G = Fn10003(m, b+208)
	a = m.M
	if G == 0 {
		e = C
		goto c
	}
	goto f
i:
	if d != 195 {
		goto m
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = Y
n:
	if k != 67 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	z = 4681537442384183296
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	aa = Fn10130(m, b+176, b+160)
	a = m.M
	if aa != 0 {
		goto b
	}
	goto a
h:
	if d != 195 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = U
p:
	j = i & 65535
	if j == 78 {
		goto q
	}
	if j != 66 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	v = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	W = Fn10130(m, b+112, b+96)
	a = m.M
	if W != 0 {
		goto b
	}
	goto a
k:
	if d != 195 {
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = R
s:
	if h != 70 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	t = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	T = Fn10130(m, b+80, b+64)
	a = m.M
	if T != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto t
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = O
u:
	if g != 65 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	r = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Q = Fn10130(m, b+48, b+32)
	a = m.M
	if Q != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto v
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = K
w:
	if f != 79 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	p = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	N = Fn10130(m, b+16, b)
	a = m.M
	if N != 0 {
		goto b
	}
	goto a
v:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = L
	goto w
t:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = P
	goto u
r:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = S
	goto s
o:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = V
	goto p
q:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	x = 4681765591046946816
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	X = Fn10130(m, b+144, b+128)
	a = m.M
	if X != 0 {
		goto b
	}
	goto a
m:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = Z
	goto n
}
func Fn7526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, A, c, i, B, C, D, E, F, G, H, j, d, I int32
	var e, f, J, k, l, n, K, L, N int32
	var O, o, p, P, Q float64
	var q, R, S, T, r, s, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, t, ak, al, u, v, am, an, ao, ap, aq int64
	var ar, as, at, g, h, w, x, au, av, aw, ax int64
	y = m.G0
	b = y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	O = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = O
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	Fn10157(m, b+400, b+288, 376, 2968008)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	Fn8763(m, b+368, b+272)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	s = 4687667494586941440
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Fn9218(m, b+384, b+256, b+240, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn9924(m, l0, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(t+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
b:
	m.G0 = b + 2496
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		goto h
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = 4683475331628138496
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn9166(m, b+432, b+96, 139696, b+80, 2968080, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	j = 0
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto i
	}
	d = j
j:
	if d == 0 {
		e = j
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
k:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + J
	l = f & 65535
	n = l << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Q = *(*float64)(unsafe.Add(a, uint32(k+n+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Q
f:
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	w = 4683932453587386368
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9876(m, b+320, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	if t == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	F = Fn10003(m, b+112)
	a = m.M
	if F == 0 {
		goto b
	}
	goto d
i:
	d = base.I32_trunc_sat_f64_u(P)
	goto j
e:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn9162(m, b+320, b+64, 244464, 2968152)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, d, s, t, u, v, w, x, y, z, A, B int32
	var c, e, f, g, C, D, E, F, G, h, H, I, J, K, i, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av int64
	var aw, j, k, l, n float64
	o = m.G0
	b = o - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(p-(b+496)) < 131073 {
		goto d
	}
	Fn8678(m, b+496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	d = r + l1
	aw = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	f = 4692888044515098624
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	Fn9933(m, b+400, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(h+-1) {
		goto h
	}
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto e
	}
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9901(m, b+400, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 2544
	return
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if u != 6 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	Fn8778(m, b+384, b+192)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(i+-1) {
		goto j
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto c
	}
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn9870(m, b+400, b+80, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	if h == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	t = Fn10003(m, b+288)
	a = m.M
	if t == 0 {
		goto f
	}
	goto e
i:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn10157(m, b+448, b+272, 96720, 6254304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn9876(m, b+400, b+256, b+240, b+224, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Fn10157(m, b+464, b+160, 96720, 4478208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn9876(m, b+400, b+144, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
j:
	if i == 0 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	v = Fn10003(m, b+176)
	a = m.M
	if v == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn8070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, q, g, Q, R, S, T, U, w, x, r, h, V int32
	var W, X, Y, d, y, Z, i, aa, ab, z, A, s, j, ac, ad, ae int32
	var af, e, B, ag, k, t, C, ah, l, n, D, ai, aj, ak, E, F int32
	var u, o, al, am, an, ao, f, G, ap, p, aq int32
	var c, H, I, ar, as, at, au, av, aw, ax, ay, az, aA, J, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, v, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, K, aV, aW, aX, aY, aZ, L int64
	var a0, a1, a2 float64
	N = m.G0
	b = N - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(O-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	g = q + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a0
	H = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	Fn9876(m, b+448, b+320, b+304, b+288, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if R != 72 {
		goto d
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	S = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(a2))+12))
	if S == 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn10157(m, b+416, b+160, 435512, 5893080)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	r = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	V = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	if uint32(V) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))) = h + x
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(h)>>4)))) = uint8(X)
	d = h
g:
	y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Z + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn10109(m, d, 0, b+144)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	Fn10109(m, d, 1, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(d)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn9870(m, b+384, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2544
	return
a:
	return
d:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn10157(m, b+400, b+256, 435512, 6314712)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[8]))))
	u = E * 12
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if uint32(al) <= uint32(o) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = o + F
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	an = 72
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(o)>>4)))) = uint8(an)
	f = o
i:
	G = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ap + f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn10109(m, f, 0, b+240)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	Fn10109(m, f, 1, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(f)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9870(m, b+336, b+208, b+192, b+176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
e:
	ab = 2
	z = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[8]))))
	s = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	if uint32(ac) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9]))) = j + A
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(j)>>4)))) = uint8(ae)
	e = j
k:
	B = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ag + e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	t = 0
	Fn10109(m, e, t, b+64)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	C = 1
	Fn10109(m, e, C, b+48)
	a = m.M
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(e)
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	l = Fn10049(m, ah, 72)
	a = m.M
	n = q + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	D = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + D
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	Fn10109(m, l, t, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn8742(m, b+384, b+D, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
f:
	Y = Fn10019(m, x, 72)
	a = m.M
	d = Y
	goto g
j:
	af = Fn10019(m, A, 72)
	a = m.M
	e = af
	goto k
h:
	ao = Fn10019(m, F, 72)
	a = m.M
	f = ao
	goto i
}
func Fn8133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, f, g, e, u, h, v, w, x, y, d, z, A int32
	var B, C, D, E, F, G, H, I, J, K int32
	var c, L, N, i, O, P, Q, j, k, R, S, T, U, V, W, X int64
	var Y, l, Z, aa, ab, ac, ad, n, ae, af, ag, ah, ai, o, aj, ak int64
	var al, am, an, p, ao, ap, aq, q int64
	var ar float64
	r = m.G0
	b = r - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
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
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	f = 2
	Fn9120(m, b+368, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = g + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	if h != 0 {
		goto c
	}
	v = Fn10115(m, 449280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(v)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn9394(m, b+256, b+224, 2265072, b+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	k = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn9304(m, b+256, b+192, b+176, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	z = Fn10113(m, d+3333, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(z)
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(h)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn9166(m, b+384, b+144, 99632, b+128, 3980040, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn10113(m, d+3331, 0)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(D)
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn9166(m, b+256, b+112, 105704, b+96, 3980112, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	F = Fn10113(m, d+3334, 0)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(F)
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn9166(m, b+256, b+80, 101984, b+64, 3981264, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	H = Fn10113(m, d+3332, 0)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(H)
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9166(m, b+256, b+48, 108672, b+32, 3981624, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	J = Fn10113(m, d+3335, 0)
	a = m.M
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(J)
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9166(m, b+256, b+16, 101816, b, 3982632, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2448
	return
}
func Fn8139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, j, n, o, h, I, J, p, K, L, e, i, N int32
	var c, q, O, P, Q, R, S, T, U, V, W int32
	var d, X, r, s, Y, Z, aa, ab, ac, ad, ae, af, ag, t, ah, ai int64
	var aj, ak, al, am, an, ao, u, v, w, ap, k, x, y, z, A, aq int64
	var l, B, C, ar, as, at, au, av, aw, ax, ay int64
	var az, f, g, aA, D, E float64
	F = m.G0
	b = F - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	n = j + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	az = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = az
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+304, 2)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = base.I32_trunc_sat_f64_u(g)
	h = j + o
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4692700783940993024
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(J)
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	if p != 0 {
		goto j
	}
	K = Fn10115(m, 522000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn9394(m, b+224, b+176, 2317704, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	e = b + 208
	i = b + 144
	N = m.G0
	c = N - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto l
	}
	if q != 33 {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	Fn8721(m, c+32, c+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(t+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+208))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(p)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aA))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+288, 2)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn10157(m, b+272, b+112, 376, 4452216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9306(m, b+224, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = r + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto p
	}
	w = v
q:
	k = w
h:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	y = x + -1
	if 3 < uint64(y) {
		goto c
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto s
	}
	A = z
t:
	l = A
i:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn9895(m, b+256, b+64, b+48, b+32, 2, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto u
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10004(m, l0, b+16, b)
	a = m.M
v:
	m.G0 = b + 2384
	return
n:
	if t == 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	R = Fn10003(m, b+128)
	a = m.M
	if R == 0 {
		goto g
	}
	goto f
b:
	k = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
o:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	ap = Fn9997(m, f)
	a = m.M
	k = ap
	goto h
p:
	w = 9221120237041090560
	goto q
c:
	l = x<<43 | base.I64_extend_i32_u(o) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	aq = Fn9997(m, g)
	a = m.M
	l = aq
	goto i
s:
	A = 9221120237041090560
	goto t
u:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto v
}
func Fn8816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, J, b, u, h, K, v, w, x, y, n, L, k, z, i, N int32
	var O, P, A, Q, o, R, B, C, p, S, D, d, T, U int32
	var E, q, e, F, V, W, X, Y, f, Z, aa, ab, ac, r, ad, ae int64
	var af, c, s, ag, ah, ai, aj, ak, al, am, an int64
	var ao, G, j, l, t, ap, g, aq, H float64
	I = 0
	E = 0
	J = m.G0
	b = J - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = u + base.I32_trunc_sat_f64_u(ao)
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	G = base.F64_convert_i32_u(K)
	j = base.F64_add(G, G)
	if base.F64_gt(j, float64(-2.147483649e+09)) == I {
		goto d
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto d
	}
	x = base.I32_trunc_sat_f64_s(j)
g:
	y = 0
	n = Fn10106(m, y, x)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == y {
		goto h
	}
	l = float64(0)
	k = 0
i:
	if -1 < k {
		i = k
		goto j
	}
	if base.F64_gt(l, float64(0)) != 0 {
		goto k
	}
	z = 0
l:
	i = z
j:
	if 2147483646 < uint32(i) {
		goto e
	}
	if base.F64_ne(l, base.F64_convert_i32_u(i)) != 0 {
		goto e
	}
	t = float64(0)
	q = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(N) <= uint32(i) {
		g = t
		f = q
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(O) <= uint32(i) {
		g = t
		f = q
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+P+i<<3)))
	if e == 0 {
		g = t
		f = q
		goto a
	}
	if 18444492273895866367 < uint64(e) {
		goto m
	}
	g = base.F64_reinterpret_i64(e)
	f = 1
a:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	o = base.I32_wrap_i64(f)
	if o&-129 == 67 {
		goto c
	}
	if o < 6 {
		goto c
	}
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g) == 0) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	Fn9290(m, b+336, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if base.I32_wrap_i64(r) != 6 {
		goto n
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	B = b + 336
	Fn10120(m, B, n, b+128)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10120(m, B, n, b+112)
	a = m.M
	C = k + 1
	if C < k {
		goto o
	}
	p = C
p:
	H = base.F64_convert_i32_s(p)
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(H, base.F64_convert_i32_u(S)) != 0 {
		l = H
		k = p
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4680900275395887104
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(n)
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	D = 0
	d = Fn10106(m, D, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn10112(m, d, D, b+96)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn10112(m, d, 1, b+80)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn10112(m, d, 2, b+64)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn10112(m, d, 3, b+48)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn10112(m, d, 4, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn10112(m, d, 5, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn10112(m, d, 6, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 352
	return
d:
	if base.F64_lt(j, float64(0)) != 0 {
		goto q
	}
	v = 2147483647
r:
	if base.F64_ne(j, j) != 0 {
		goto s
	}
	w = v
t:
	x = w
	goto g
q:
	v = -2147483648
	goto r
s:
	w = 0
	goto t
n:
	Fn10017(m, 42, 68808)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 68760)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = -1
	goto l
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = ap
	f = Y
	goto a
e:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = l
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn9290(m, b+336, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto f
m:
	if e&4398046511104 != 0 {
		A = b + 336
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	f = int64(uint64(e)>>43) & 255
	goto a
b:
	return
o:
	p = 2147483647
	goto p
}
func Fn8914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var h, i, K, L, N, j, O, k, l, P, Q, R, n, S, T, o int64
	var U, V, W, p, X, Y, Z, q, aa, r, s, ab, ac, ad, t, ae int64
	var af, u, ag, ah, ai int64
	var aj, a, ak, al, am, an, ao, ap, aq, v, w, x, ar, as, at, au int32
	var av, y, z, A, aw, ax int32
	var B, ay, az, aA, aB, c, C, f, D, E, F, aC, aD, aE, d, G float64
	var g, H, I, J, e float64
	h = 0
	aj = m.G0
	a = aj - 256
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	if 4294965248 <= uint32(l3+-57344) {
		goto f
	}
	e = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 256
	return
f:
	if 56319 < uint32(l3) {
		goto g
	}
	B = base.F64_convert_i32_s(l2 + 1)
	ak = *(*int32)(unsafe.Add(b, _consts[0]))
	ay = *(*float64)(unsafe.Add(b, uint32(l1)))
	al = *(*int32)(unsafe.Add(b, uint32(ak+base.I32_trunc_sat_f64_u(ay))))
	if base.F64_eq(B, base.F64_convert_i32_s(al)) != 0 {
		goto c
	}
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = B
	K = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	Fn8877(m, a+192, a+64, a+48)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if base.I32_wrap_i64(j) != 4 {
		goto h
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	k = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4679099275349590016
	l = k & 4294967295
	if l == 4 {
		n = l
		goto i
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Q
	Fn9067(m, a+208, a+16)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	R = int64(*(*uint32)(unsafe.Add(b, uint32(a)+216)))
	n = R
i:
	S = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	Fn9067(m, a+240, a)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = o
	U = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = U
	if base.I32_wrap_i64(o) != 4 {
		goto d
	}
	if n != 4 {
		goto d
	}
	az = *(*float64)(unsafe.Add(b, uint32(a)+208))
	aA = *(*float64)(unsafe.Add(b, uint32(a)+224))
	Fn9010(m, a+240, 6, az, aA)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+240))
	E = aB
j:
	if base.F64_ne(E, float64(56320)) != 0 {
		goto k
	}
	F = float64(0)
l:
	e = F
	goto b
c:
	e = float64(1)
	goto b
e:
	Fn10017(m, 42, 6552)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 6552)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l2 == 0 {
		goto c
	}
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_s(l2 + -1)
	X = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p
	Fn8877(m, a+192, a+144, a+128)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if base.I32_wrap_i64(q) != 4 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aa
	r = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4679099275349590016
	s = r & 4294967295
	if s == 4 {
		t = s
		goto n
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	Fn9067(m, a+208, a+96)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ad = int64(*(*uint32)(unsafe.Add(b, uint32(a)+216)))
	t = ad
n:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = af
	Fn9067(m, a+240, a+80)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = u
	ag = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ag
	if base.I32_wrap_i64(u) != 4 {
		goto e
	}
	if t != 4 {
		goto e
	}
	aC = *(*float64)(unsafe.Add(b, uint32(a)+208))
	aD = *(*float64)(unsafe.Add(b, uint32(a)+224))
	Fn9010(m, a+240, 6, aC, aD)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+240))
	I = aE
o:
	if base.F64_ne(I, float64(55296)) != 0 {
		goto p
	}
	J = float64(0)
q:
	e = J
	goto b
a:
	return
h:
	if j == 1 {
		v = a + 192
		goto r
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	Fn9067(m, a+240, a+32)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = a + 240
r:
	c = *(*float64)(unsafe.Add(b, uint32(v)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
t:
	E = base.F64_convert_i32_u(x & 64512)
	goto j
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		w = 0
		goto u
	}
	C = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), C)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto v
	}
	D = f
w:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
u:
	x = w
	goto t
v:
	D = base.F64_add(f, C)
	goto w
k:
	F = float64(1)
	goto l
m:
	if q == 1 {
		y = a + 192
		goto x
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	Fn9067(m, a+240, a+112)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = a + 240
x:
	d = *(*float64)(unsafe.Add(b, uint32(y)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
z:
	I = base.F64_convert_i32_u(A & 64512)
	goto o
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		z = 0
		goto A
	}
	G = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), G)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto B
	}
	H = g
C:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
A:
	A = z
	goto z
B:
	H = base.F64_add(g, G)
	goto C
p:
	J = float64(1)
	goto q
}
func Fn9100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, ax, b, p, c, q, O, r, s, z, ay, az, aA, P, aB, Q int32
	var R, k, S, T, U, V, aC, g, l, aD, aE, aF, A, aG, W, B int32
	var t, aH, aI, X, aJ, aK, aL, aM, Y, C, Z, aa, D, u, aN, aO int32
	var aP, ab, aQ, h, n, aR, aS, aT, E, aU, ac, F, v, aV, aW, ad int32
	var aX, aY, aZ, a0, w, x, G, H, ae, i, y, I, a1, a2, a3, af int32
	var a4, ag, ah, ai, aj, ak, al, am, an, J, ao, a5, a6, ap, aq, a7 int32
	var a8 int32
	var a9, ba, ar, o, bb, as, d, j float64
	var e, bc, K, bd, be, at, bf, bg, bh, bi, au, bj, bk, bl, bm, av int64
	var bn, bo, f, bp, L, bq, br, aw, bs, bt int64
	_, _, _, _, _, _ = aE, aJ, aM, aS, aX, a0
	N = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = p + base.I32_trunc_sat_f64_u(a9)
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < 1 {
		Y = N
		C = N
		goto e
	}
	O = 0
	r = O
	s = O
	z = p
n:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ay) <= uint32(r) {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(az) <= uint32(r) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(z+aA)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
p:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
q:
	o = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		goto r
	}
	if base.F64_lt(o, float64(0)) != 0 {
		goto f
	}
	if base.F64_gt(o, float64(1.114111e+06)) != 0 {
		goto f
	}
	if base.F64_le(o, float64(65535)) == 0 {
		goto s
	}
	Q = s + 1
	if Q < s {
		goto t
	}
	R = Q
u:
	k = R
v:
	S = r + 1
	if q != S {
		r = S
		s = k
		z = z + 8
		goto n
	}
	T = k << 1
	U = T + 6
	if uint32(U) < 8193 {
		Y = T
		C = k
		goto e
	}
	V = 67
	aC = m.G0
	g = aC - 32
	m.G0 = g
	l = U
g:
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	if aD != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto g
f:
	Fn10017(m, 45, 20248)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 45, 20248)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = 0
	H = p + x
	if G < w {
		goto x
	}
	ae = G
y:
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
	if q < 1 {
		goto z
	}
	i = G
	y = 0
	I = p
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(a1) <= uint32(y) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(a2) <= uint32(y) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(I+a3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
C:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
D:
	d = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_le(d, float64(65535)) == 0 {
		goto E
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	ai = base.I32_trunc_sat_f64_s(d)
G:
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(H+i<<(uint(aj)%32))+4)) = uint16(ai)
	ak = i + aj
	if ak < i {
		goto H
	}
	al = ak
I:
	ap = al
J:
	aq = y + 1
	if q != aq {
		i = ap
		y = aq
		I = I + 8
		goto A
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
	m.G0 = b + 64
	return
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+13)>>3))+uint32(_consts[58]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[8]))))
	D = Z * 12
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	if uint32(aN) <= uint32(u) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9]))) = u + aa
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	aP = 67
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(u)>>4)))) = uint8(aP)
	w = C
	x = u
	goto c
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	Fn9062(m, b+32, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto q
b:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	goto h
o:
	if e&4398046511104 == 0 {
		goto L
	}
	P = b + 48
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+48))
	K = bc
	ar = ba
M:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	if base.I32_wrap_i64(K) != 1 {
		goto h
	}
	goto p
L:
	K = int64(uint64(e)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto M
a:
	return
s:
	k = s + 2
	goto v
t:
	R = 2147483647
	goto u
N:
	w = k
	x = X
	goto c
O:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aK
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	bk = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bk) >> 20)
	aL = *(*int32)(unsafe.Add(a, _consts[61]))
	aM = Fn9991(m, aL, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = t + W
	aI = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(t)>>4)))) = uint8(V)
	X = t
	goto i
w:
	aE = 0
	bh = *(*int64)(unsafe.Add(a, _consts[62]))
	bi = *(*int64)(unsafe.Add(a, _consts[63]))
	au = bh + bi
	bj = Fn10050(m)
	a = m.M
	if au < bj {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, au)
	a = m.M
Q:
	if !(uint32(l) < 8193) {
		aF = Fn10052(m, l, V)
		a = m.M
		X = aF
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[58]))))
	aG = Fn10048(m, A)
	a = m.M
	if aG == 0 {
		goto O
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[8]))))
	B = A * 12
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	aH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if uint32(aH) <= uint32(t) {
		l = W
		goto g
	}
	goto P
K:
	ab = 67
	aQ = m.G0
	h = aQ - 32
	m.G0 = h
	n = aa
j:
	aR = *(*int32)(unsafe.Add(a, _consts[57]))
	if aR != 0 {
		goto R
	}
	Fn10023(m)
	a = m.M
	goto j
S:
	w = C
	x = ad
	goto c
T:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bo = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bo) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[61]))
	a0 = Fn9991(m, aZ, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9]))) = v + ac
	aW = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(v)>>4)))) = uint8(ab)
	ad = v
	goto k
R:
	aS = 0
	bl = *(*int64)(unsafe.Add(a, _consts[62]))
	bm = *(*int64)(unsafe.Add(a, _consts[63]))
	av = bl + bm
	bn = Fn10050(m)
	a = m.M
	if av < bn {
		goto V
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, av)
	a = m.M
V:
	if !(uint32(n) < 8193) {
		aT = Fn10052(m, n, ab)
		a = m.M
		ad = aT
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[58]))))
	aU = Fn10048(m, E)
	a = m.M
	if aU == 0 {
		goto T
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[8]))))
	F = E * 12
	v = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	if uint32(aV) <= uint32(v) {
		n = ac
		goto j
	}
	goto U
x:
	ae = w
	goto y
l:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	Fn9062(m, b+32, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto D
d:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	goto l
B:
	if f&4398046511104 == 0 {
		goto W
	}
	af = b + 48
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+48))
	L = bp
	as = bb
X:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	if base.I32_wrap_i64(L) != 1 {
		goto l
	}
	goto C
W:
	L = int64(uint64(f)>>43) & 255
	as = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto X
E:
	j = base.F64_add(d, float64(-65536))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto m
	}
	J = base.I32_trunc_sat_f64_s(j)
Y:
	ao = H + i<<1
	a5 = J&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(ao)+6)) = uint16(a5)
	a6 = int32(uint32(J)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(ao)+4)) = uint16(a6)
	ap = i + 2
	goto J
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto Z
	}
	ag = 2147483647
aa:
	if base.F64_ne(d, d) != 0 {
		goto ab
	}
	ah = ag
ac:
	ai = ah
	goto G
Z:
	ag = -2147483648
	goto aa
ab:
	ah = 0
	goto ac
H:
	al = 2147483647
	goto I
m:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ad
	}
	am = 2147483647
ae:
	if base.F64_ne(j, j) != 0 {
		goto af
	}
	an = am
ag:
	J = an
	goto Y
ad:
	am = -2147483648
	goto ae
af:
	an = 0
	goto ag
}
func Fn9454(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var b, N, c, p, q, O, P, j, k, Q, r, R, S, T, s, aE int64
	var t, U int64
	var V, W, u, v, X, l, w, Y, h, Z, aa, x, f, y, aF, n int32
	var ab, aG, ac int32
	var z, ad, A, ae, B, af, ag, aH, aI, ah, ai, aj, C, ak, al, am float64
	var an, aJ, aK, ao, ap, d, D, E, aq, aL, aM, F, aN, aO, aP, aQ float64
	var aR, aS, ar, G, H, I, as, aT, aU, aV, at, au, av, aW, aX, i float64
	var J, aY, aZ, a0, a1, a2, K, aw, L, ax, g, o, ay, az, aA, aB float64
	var aC, aD, e float64
	_, _ = aF, aG
	b = base.I64_reinterpret_f64(l1)
	N = 52
	V = base.I32_wrap_i64(int64(uint64(b)>>(uint(N)%64))) & 2047
	W = V + -1086
	c = base.I64_reinterpret_f64(l0)
	u = base.I32_wrap_i64(int64(uint64(c) >> (uint(N) % 64)))
	if uint32(u+-2047) < 4294965250 {
		goto g
	}
	if 4294967167 < uint32(W) {
		k = c
		f = 0
		goto b
	}
g:
	p = b << 1
	if uint64(p+-1) < 18437736874454810623 {
		goto h
	}
	z = float64(1)
	if c == 4607182418800017408 {
		e = z
		goto a
	}
	if p == 0 {
		e = z
		goto a
	}
	q = c << 1
	if 18437736874454810624 < uint64(q) {
		goto i
	}
	if uint64(p) < 18437736874454810625 {
		goto j
	}
i:
	return base.F64_add(l0, l1)
a:
	return e
b:
	Q = -134217728
	ah = base.F64_reinterpret_i64(b & Q)
	r = k + -4604531861337669632
	R = k - r&-4503599627370496
	ai = base.F64_reinterpret_i64((R + 2147483648) & -4294967296)
	y = base.I32_wrap_i64(int64(uint64(r)>>45)) & 127 << 5
	aj = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	C = base.F64_add(base.F64_mul(ai, aj), float64(-1))
	aF = 0
	ak = *(*float64)(unsafe.Add(a, _consts[65]))
	al = base.F64_mul(C, ak)
	am = base.F64_mul(C, al)
	S = 52
	an = base.F64_convert_i64_s(r >> (uint(S) % 64))
	aJ = *(*float64)(unsafe.Add(a, _consts[66]))
	aK = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	ao = base.F64_add(base.F64_mul(an, aJ), aK)
	ap = base.F64_mul(aj, base.F64_sub(base.F64_reinterpret_i64(R), ai))
	d = base.F64_add(C, ap)
	D = base.F64_add(ao, d)
	E = base.F64_add(am, D)
	aq = base.F64_mul(ak, d)
	aL = *(*float64)(unsafe.Add(a, _consts[68]))
	aM = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	F = base.F64_mul(d, aq)
	aN = *(*float64)(unsafe.Add(a, _consts[70]))
	aO = *(*float64)(unsafe.Add(a, _consts[71]))
	aP = *(*float64)(unsafe.Add(a, _consts[72]))
	aQ = *(*float64)(unsafe.Add(a, _consts[73]))
	aR = *(*float64)(unsafe.Add(a, _consts[74]))
	aS = *(*float64)(unsafe.Add(a, _consts[75]))
	ar = base.F64_add(base.F64_add(base.F64_add(am, base.F64_sub(D, E)), base.F64_add(base.F64_mul(ap, base.F64_add(al, aq)), base.F64_add(base.F64_add(base.F64_mul(an, aL), aM), base.F64_add(d, base.F64_sub(ao, D))))), base.F64_mul(base.F64_mul(d, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(d, aN), aO)), base.F64_add(base.F64_mul(d, aP), aQ))), base.F64_add(base.F64_mul(d, aR), aS))))
	G = base.F64_add(E, ar)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & Q)
	I = base.F64_mul(ah, H)
	T = base.I64_reinterpret_f64(I)
	n = base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))) & 2047
	if uint32(n+-969) < 63 {
		ab = n
		goto e
	}
	if 968 < uint32(n) {
		goto k
	}
	if f != 0 {
		goto l
	}
	as = float64(1)
m:
	return as
h:
	if uint64(c<<1+-1) < 18437736874454810623 {
		goto n
	}
	A = base.F64_mul(l0, l0)
	if -1 < c {
		B = A
		goto o
	}
	v = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(v) < 1023 {
		l = 0
		goto c
	}
	if 1075 < uint32(v) {
		l = 2
		goto c
	}
	O = int64(1) << (uint(base.I64_extend_i32_u(1075-v)) % 64)
	if (O+-1)&b != 0 {
		l = 0
		goto c
	}
	if O&b == 0 {
		goto p
	}
	X = 1
q:
	l = X
c:
	if l == 1 {
		goto r
	}
	ae = A
s:
	B = ae
o:
	if -1 < b {
		e = B
		goto a
	}
	return base.F64_div(float64(1), B)
j:
	if q == 9214364837600034816 {
		e = z
		goto a
	}
	if base.B2i32(uint64(q) < 9214364837600034816)^base.B2i32(b < 0) != 0 {
		goto t
	}
	ad = base.F64_mul(l1, l1)
u:
	return ad
t:
	ad = float64(0)
	goto u
n:
	if -1 < c {
		j = c
		aa = u
		x = 0
		goto f
	}
	w = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(w) < 1023 {
		h = 0
		goto d
	}
	if 1075 < uint32(w) {
		h = 2
		goto d
	}
	P = int64(1) << (uint(base.I64_extend_i32_u(1075-w)) % 64)
	if (P+-1)&b != 0 {
		h = 0
		goto d
	}
	if P&b == 0 {
		goto v
	}
	Y = 1
w:
	h = Y
d:
	if h != 0 {
		goto x
	}
	af = base.F64_sub(l0, l0)
	return base.F64_div(af, af)
p:
	X = 2
	goto q
r:
	ae = base.F64_neg(A)
	goto s
f:
	if 4294967167 < uint32(W) {
		goto y
	}
	ag = float64(1)
	if j == 4607182418800017408 {
		e = ag
		goto a
	}
	if uint32(V) < 958 {
		e = ag
		goto a
	}
	if base.B2i32(b < 0) == base.B2i32(4607182418800017408 < uint64(j)) {
		goto z
	}
	aH = Fn9451(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return aH
x:
	if h == 1 {
		goto A
	}
	Z = 0
B:
	j = base.I64_reinterpret_f64(l0) & 9223372036854775807
	aa = u & 2047
	x = Z
	goto f
v:
	Y = 2
	goto w
A:
	Z = 262144
	goto B
y:
	if aa != 0 {
		k = j
		f = x
		goto b
	}
	k = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 + -234187180623265792
	f = x
	goto b
z:
	aI = Fn9451(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return aI
e:
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[76]))
	at = *(*float64)(unsafe.Add(a, _consts[77]))
	au = base.F64_add(base.F64_mul(I, aV), at)
	av = base.F64_sub(au, at)
	aW = *(*float64)(unsafe.Add(a, _consts[78]))
	aX = *(*float64)(unsafe.Add(a, _consts[79]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ah), H), base.F64_mul(l1, base.F64_add(base.F64_add(ar, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(av, aW), base.F64_add(base.F64_mul(av, aX), I)))
	J = base.F64_mul(i, i)
	aY = *(*float64)(unsafe.Add(a, _consts[80]))
	aZ = *(*float64)(unsafe.Add(a, _consts[81]))
	a0 = *(*float64)(unsafe.Add(a, _consts[82]))
	a1 = *(*float64)(unsafe.Add(a, _consts[83]))
	s = base.I64_reinterpret_f64(au)
	ac = base.I32_wrap_i64(s) << 4 & 2032
	a2 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[84])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, aY), aZ)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a0), a1)), base.F64_add(a2, i)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[85])))
	t = aE + (s+base.I64_extend_i32_u(f))<<45
	if ab != 0 {
		goto C
	}
	if s&2147483648 != 0 {
		goto D
	}
	aw = base.F64_reinterpret_i64(t + -4544132024016830464)
	aC = base.F64_mul(base.F64_add(base.F64_mul(aw, K), aw), float64(5.486124068793689e+303))
E:
	return aC
k:
	if uint32(n) < 1033 {
		ab = 0
		goto e
	}
	if -1 < T {
		goto F
	}
	aT = Fn9451(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aT
l:
	as = float64(-1)
	goto m
F:
	aU = Fn9451(m, f, float64(3.105036184601418e+231))
	a = m.M
	return aU
C:
	aD = base.F64_reinterpret_i64(t)
	e = base.F64_add(base.F64_mul(aD, K), aD)
	goto a
D:
	U = t + 4602678819172646912
	L = base.F64_reinterpret_i64(U)
	ax = base.F64_mul(L, K)
	g = base.F64_add(ax, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) == 0 {
		aB = g
		goto G
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	o = float64(1)
I:
	ay = base.F64_add(g, o)
	az = base.F64_sub(base.F64_add(ay, base.F64_add(base.F64_add(ax, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(o, ay)))), o)
	if base.F64_eq(az, float64(0)) != 0 {
		goto J
	}
	aA = az
K:
	aB = aA
G:
	aC = base.F64_mul(aB, float64(2.2250738585072014e-308))
	goto E
H:
	o = float64(-1)
	goto I
J:
	aA = base.F64_reinterpret_i64(U & int64(-9223372036854775807-1))
	goto K
}
func Fn9478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, t, i, u, v, w, j, x, y, z, k, A, B, C, D, E int64
	var F, G, H, I, J, K, L, N, O, e, d, P, Q, R, S, T int64
	var U, V, l, W, X, Y, Z, aa int64
	var ab, b, ac, ad, ae, af, n, ag, ah, ai, aj int32
	var o, p, q, f, g, ak, al, am, h, r, s float64
	c = 0
	ab = m.G0
	b = ab - 464
	m.G0 = b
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
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(p, float64(0)) == 0 {
		s = o
		goto d
	}
	q = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	f = o
	g = float64(0)
e:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	Fn9189(m, b+336, b+288, b+272)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(ak, float64(0)) != 0 {
		h = f
		goto b
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = g
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	Fn9193(m, b+432, b+256, b+240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if t != 6 {
		goto f
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = g
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn9933(m, b+416, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
f:
	if base.F64_gt(q, float64(0)) == 0 {
		goto c
	}
	L = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if L != 72 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_add(q, float64(-1))
	al = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = base.I32_trunc_sat_f64_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(n)
	ag = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ag)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn9478(m, b+336, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+336))
	h = am
b:
	r = base.F64_add(g, float64(1))
	if base.F64_lt(r, p) != 0 {
		f = h
		g = r
		goto e
	}
	s = h
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 464
	return
g:
	Fn10017(m, 42, 59576)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if base.F64_ge(f, float64(9.007199254740991e+15)) != 0 {
		goto g
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = f
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	Fn9291(m, b+336, b+144, b+128, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = base.F64_add(f, float64(1))
	goto b
}
func Fn9617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, w, ao, ap, l, aq, J, n, K, L, N, ar, c, j, as int32
	var at, au, x, av, O, y, o, aw, ax, P, ay, az, aA, aB, Q, R int32
	var z, p, aC, aD, aE, S, aF, d, k, aG, aH, aI, A, aJ, T, B int32
	var q, aK, aL, U, aM, aN, aO, aP, r, V, W, C, D, X, aQ, Y int32
	var aR, aS, E, Z, aT, aU, aV, aW, aX int32
	var s, aY, aZ, a0, a1, a2, a3, a4, a5, a6, aa, a7, a8, a9, ba, ab int64
	var bb, bc, bd, be, bf, bg, ac, bh, bi, bj, ad, bk int64
	var bl, ae, af, bm, F, bn, bo, e, G, ag, ah, f, bp, bq, g, H float64
	var ai, aj, h, i, ak, t, al, u, v, I, am float64
	_, _, _, _, _, _ = at, ay, aB, aH, aM, aP
	an = m.G0
	b = an - 144
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto m
	}
	if w == 67 {
		goto n
	}
	if w != 0 {
		goto f
	}
	Fn10017(m, 42, 5944)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(F))))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(Z)
o:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aU != 1 {
		goto p
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = bn
q:
	G = float64(0)
	if base.F64_gt(e, G)|base.F64_lt(e, G) != 1 {
		f = G
		goto c
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	f = e
c:
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW != 1 {
		goto s
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = bp
t:
	H = float64(0)
	if base.F64_gt(g, H)|base.F64_lt(g, H) != 1 {
		h = H
		goto d
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	h = g
d:
	i = base.F64_convert_i32_s(Z)
	if base.F64_lt(f, float64(0)) == 0 {
		t = f
		goto g
	}
	ak = base.F64_add(f, i)
	if base.F64_lt(ak, float64(0)) == 0 {
		t = ak
		goto g
	}
	t = float64(0)
g:
	if base.F64_lt(h, float64(0)) == 0 {
		u = h
		goto h
	}
	al = base.F64_add(h, i)
	if base.F64_lt(al, float64(0)) == 0 {
		u = al
		goto h
	}
	u = float64(0)
h:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	if base.F64_gt(t, i) != 0 {
		goto v
	}
	v = t
w:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = v
	if base.F64_gt(u, i) != 0 {
		goto x
	}
	I = u
y:
	if base.F64_gt(v, I) != 0 {
		goto z
	}
	am = I
A:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = am
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	bk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9567(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
B:
	Fn10017(m, 42, 5944)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aR
	F = bm
	goto b
f:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY&4294967167 != 67 {
		goto C
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
D:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a4
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq != 195 {
		E = l
		F = ae
		goto b
	}
	J = l + base.I32_trunc_sat_f64_u(ae)
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	K = n << 1
	L = K + 6
	if uint32(L) < 8193 {
		goto E
	}
	N = 67
	ar = m.G0
	c = ar - 32
	m.G0 = c
	j = L
i:
	as = *(*int32)(unsafe.Add(a, _consts[57]))
	if as != 0 {
		goto F
	}
	Fn10023(m)
	a = m.M
	goto i
m:
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto B
	}
	goto f
a:
	return
C:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	Fn9072(m, b+128, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto D
e:
	V = l + r
	*(*int32)(unsafe.Add(a, uint32(V))) = n
	if n == 0 {
		goto G
	}
	W = 4
	C = V + W
	D = J + W
	X = n
H:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aQ)
	Y = X + -1
	if Y != 0 {
		C = C + 2
		D = D + 1
		X = Y
		goto H
	}
G:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	af = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(l1))) = af
	E = l
	F = af
	goto b
E:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+13)>>3))+uint32(_consts[58]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[8]))))
	z = Q * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aC) <= uint32(p) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = p + R
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = 67
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(p)>>4)))) = uint8(aE)
	r = p
	goto e
J:
	r = P
	goto e
K:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = az
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	a8 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(a8) >> 20)
	aA = *(*int32)(unsafe.Add(a, _consts[61]))
	aB = Fn9991(m, aA, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = c + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = o + O
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(o)>>4)))) = uint8(N)
	P = o
	goto j
F:
	at = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[62]))
	a6 = *(*int64)(unsafe.Add(a, _consts[63]))
	aa = a5 + a6
	a7 = Fn10050(m)
	a = m.M
	if aa < a7 {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, aa)
	a = m.M
M:
	if !(uint32(j) < 8193) {
		au = Fn10052(m, j, N)
		a = m.M
		P = au
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[58]))))
	av = Fn10048(m, x)
	a = m.M
	if av == 0 {
		goto K
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	y = x * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aw) <= uint32(o) {
		j = O
		goto i
	}
	goto L
I:
	S = 67
	aF = m.G0
	d = aF - 32
	m.G0 = d
	k = R
k:
	aG = *(*int32)(unsafe.Add(a, _consts[57]))
	if aG != 0 {
		goto N
	}
	Fn10023(m)
	a = m.M
	goto k
O:
	r = U
	goto e
P:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	bc = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bc) >> 20)
	aO = *(*int32)(unsafe.Add(a, _consts[61]))
	aP = Fn9991(m, aO, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = d + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = q + T
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(q)>>4)))) = uint8(S)
	U = q
	goto l
N:
	aH = 0
	a9 = *(*int64)(unsafe.Add(a, _consts[62]))
	ba = *(*int64)(unsafe.Add(a, _consts[63]))
	ab = a9 + ba
	bb = Fn10050(m)
	a = m.M
	if ab < bb {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, ab)
	a = m.M
R:
	if !(uint32(k) < 8193) {
		aI = Fn10052(m, k, S)
		a = m.M
		U = aI
		goto l
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[58]))))
	aJ = Fn10048(m, A)
	a = m.M
	if aJ == 0 {
		goto P
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[8]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if uint32(aK) <= uint32(q) {
		k = T
		goto k
	}
	goto Q
p:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	Fn9062(m, b+128, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = bo
	goto q
r:
	ag = float64(0)
	ah = base.F64_trunc(e)
	if base.F64_eq(ah, ag) != 0 {
		f = ag
		goto c
	}
	f = ah
	goto c
s:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn9062(m, b+128, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = bq
	goto t
u:
	ai = float64(0)
	aj = base.F64_trunc(g)
	if base.F64_eq(aj, ai) != 0 {
		h = ai
		goto d
	}
	h = aj
	goto d
v:
	v = i
	goto w
x:
	I = i
	goto y
z:
	am = v
	goto A
}
func Fn9720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var l, n, d, o, L, N int32
	var c, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, p, ab int64
	var ac, q, g, ad, ae, r, s, af, ag, t, e, u, ah, ai, aj, ak int64
	var v, al, am, an int64
	var ao, ap, i, h, j, aq, k, f, ar, as float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn9677(m, b+352, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn10115(m, 1142576)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn10157(m, b+336, b+176, 1141424, 6345888)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if C != 0 {
		goto d
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto d
	}
	i = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = i
	j = i
g:
	if base.F64_eq(j, float64(0)) != 0 {
		goto e
	}
	f = j
	e = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	J = Fn10115(m, 1142648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(J)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn9675(m, b+304, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 2
	Fn9120(m, b+256, l)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = n + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = f
	as = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = as
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	if o != 0 {
		goto h
	}
	L = Fn10115(m, 1142712)
	a = m.M
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(L)
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9394(m, b+256, b+16, 6330840, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.G0 = b + 2416
	return
a:
	return
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn9698(m, b+256, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	af = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn9878(m, b+240, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	I = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if I|base.I32_trunc_sat_f64_u(aq) != 0 {
		goto j
	}
	k = float64(1)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = k
	f = k
	e = t
	goto b
l:
	if base.I32_wrap_i64(g) != 1 {
		f = h
		e = g
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = h
		e = g
		goto b
	}
	goto e
m:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Fn9558(m, b+320, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+320))
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if g != 1 {
		goto l
	}
	j = h
	goto g
d:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(A)
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn10157(m, l0, b+160, 1141424, 6345960)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn9674(m, b+288, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if aa != 1 {
		goto m
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.F64_add(ap, float64(1))
	goto f
j:
	k = float64(7)
	goto k
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
}
