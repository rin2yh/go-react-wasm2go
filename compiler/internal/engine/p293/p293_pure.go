package p293

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p292"
	"unsafe"
)

func Fn278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, r, c, d, N, e, k, O, s, t, u, P, Q int32
	var v, f, R, g, l, S, w, x, y, T, U, z, h, V, i, n int32
	var W, A, B, C, X, Y int32
	var Z, aa, D, E, ab, ac, F, G, ad, ae, H, I, j float64
	var af, ag, ah, ai, o, aj, ak, al, am, an, ao, ap, p, aq, ar, as int64
	var at, au, av, aw, q, ax, ay, az int64
	J = m.G0
	b = J - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+128)) < 131073 {
		goto f
	}
	Fn8678(m, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if af == 7 {
		goto j
	}
	d = r
k:
	if d == 0 {
		e = r
		goto l
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = N
l:
	if e == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(k)>>16) != e {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	s = c + O
	t = k & 65535
	u = t << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	aa = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aa
m:
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	if 1 < uint64(o+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+112))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto c
	}
o:
	j = float64(306992)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2176
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(Z)
	goto k
g:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn9162(m, b+96, b+80, 486320, 4344648)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
c:
	v = 0
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto p
	}
	f = v
q:
	if f == 0 {
		g = v
		goto r
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
r:
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(l)>>16) != g {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	w = c + S
	x = l & 65535
	y = x << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ac = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ac
s:
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	if 1 < uint64(p+-1) {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+112))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto e
	}
u:
	j = float64(486016)
	goto d
n:
	if o == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Q = Fn10003(m, b+64)
	a = m.M
	if Q != 0 {
		goto o
	}
	goto c
p:
	f = base.I32_trunc_sat_f64_u(ab)
	goto q
h:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn9162(m, b+96, b+48, 486336, 4344720)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto s
e:
	z = 0
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto v
	}
	h = z
w:
	if h == 0 {
		i = z
		goto x
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = V
x:
	if i == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[4])))
	if int32(uint32(n)>>16) != i {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + W
	B = n & 65535
	C = B << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	ae = *(*float64)(unsafe.Add(a, uint32(A+C+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ae
y:
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	ax = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	if 1 < uint64(q+-1) {
		goto z
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+112))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto b
	}
A:
	j = float64(486056)
	goto d
t:
	if p == 0 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	U = Fn10003(m, b+32)
	a = m.M
	if U != 0 {
		goto u
	}
	goto e
v:
	h = base.I32_trunc_sat_f64_u(ad)
	goto w
i:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn9162(m, b+96, b+16, 486352, 4344792)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto y
b:
	j = float64(468040)
	goto d
z:
	if q == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Y = Fn10003(m, b)
	a = m.M
	if Y != 0 {
		goto A
	}
	goto b
	goto b
}
func Fn314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, o, c, e, J, f, k, K, p, q, r, L, N int32
	var s, g, O, h, l, P, t, u, v, Q, R, w, i, S, j, n int32
	var T, x, y, z, U, V int32
	var d, W, X, Y, Z, A, B, aa, ab, ac, ad, ae, af, C, D, ag int64
	var ah, ai, aj, ak, al, am, an, E, F, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az float64
	G = m.G0
	b = G - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = J
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + K
	q = k & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	av = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = av
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn9881(m, b+256, b+160, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto k
	}
	g = s
l:
	if g == 0 {
		h = s
		goto m
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
m:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + P
	u = l & 65535
	v = u << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ax = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ax
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9870(m, b+224, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto o
	}
	i = w
p:
	if i == 0 {
		j = w
		goto q
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = S
q:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + T
	y = n & 65535
	z = y << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	az = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = az
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(au)
	goto h
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	Fn9162(m, b+192, b+176, 264848, 3380568)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aw)
	goto l
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn9162(m, b+192, b+128, 264936, 3380640)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
o:
	i = base.I32_trunc_sat_f64_u(ay)
	goto p
e:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	Fn9162(m, b+192, b+64, 293528, 3380712)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, j, C, k, l, D, E, g, n, c, F, G int32
	var o, H, I, p, d, q, J, K, L int32
	var f, r, N, s, O, P, Q, R, S, T, U, V, h, t, u, W int64
	var X, Y, Z, aa, v, w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an int64
	var ao, ap, x, y, aq, i, ar, as float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	ao = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn10157(m, b+288, b+192, 487464, 5229816)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != s {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.F64_ge(ap, float64(0))
	if k != 0 {
		goto c
	}
	if k != 0 {
		goto f
	}
	x = float64(0)
g:
	h = 2
	i = x
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	g = Fn10106(m, 0, 2)
	a = m.M
	n = 3
	Fn9120(m, b+256, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = e + base.I32_trunc_sat_f64_u(ar)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	G = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 684504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9394(m, b+2368, b+128, 2442048, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	p = 4
	Fn9120(m, b+240, p)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693782978260631552
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if q != 0 {
		goto j
	}
	J = Fn10115(m, 684544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+2368, b+80, 2442120, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = an
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn8863(m, b+2368, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = V
	i = aq
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	l = Fn10149(m, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(l) <= 1 {
		goto c
	}
	if uint32(l) < 2 {
		goto l
	}
	y = float64(0)
m:
	h = 2
	i = y
	goto d
f:
	x = float64(1)
	goto g
l:
	y = float64(1)
	goto m
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
}
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, d, x, y, z, A, B, C, D, E, F int32
	var c, i, G, e, H, I, J, K, j, L, N, k, O, l, n, f int64
	var P, Q, R, S, h, T, U, V, o, W, g, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag int64
	var ah, p, q, ai, r, s, aj float64
	t = m.G0
	b = t - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	d = w + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ah = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	Fn10157(m, b+400, b+240, 103928, 2937264)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn9870(m, b+384, b+224, b+208, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(j+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+384))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	h = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	if 1 < uint64(h+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+384))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto c
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto i
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2480
	return
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	ai = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ai
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+336, b+160, 99080, 2937336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn9870(m, b+288, b+144, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	goto e
g:
	if j == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	z = Fn10003(m, b+176)
	a = m.M
	if z != 0 {
		goto e
	}
	goto b
c:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aj = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn10157(m, b+320, b+80, 6328, 2937408)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn9870(m, b+368, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
h:
	if h == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	C = Fn10003(m, b+96)
	a = m.M
	if C != 0 {
		goto f
	}
	goto c
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto j
}
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var r, f, P, g, k, Q, s, t, u, R, S, v, h, T, i, l int32
	var U, w, x, y, V, W int32
	var X, Y, Z, aa, ab, ac, z, A, ad, ae, af, ag, ah, ai, aj, ak int64
	var B, C, al, am, an, ao, ap, aq, D, E, F, G, ar, as, at, au int64
	var av, aw, ax, ay, az, aA float64
	H = m.G0
	b = H - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto g
	}
	d = n
h:
	if d == 0 {
		e = n
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
i:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[10])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	aw = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aw
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn9870(m, b+208, b+160, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto k
	}
	f = r
l:
	if f == 0 {
		g = r
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = P
m:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[11])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	ay = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
n:
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9881(m, b+208, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto o
	}
	h = v
p:
	if h == 0 {
		i = v
		goto q
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = T
q:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[12])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + U
	x = l & 65535
	y = x << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	aA = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aA
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = 4681439036093497344
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(av)
	goto h
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn9162(m, b+208, b+176, 295504, 3445224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(ax)
	goto l
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn9162(m, b+208, b+112, 268064, 3445296)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(az)
	goto p
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9162(m, b+208, b+64, 245008, 3445368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, i, e, y, z, j, A, B, f, g, k, C, D int32
	var E int32
	var d, l, F, n, h, G, H, I, J, o, K, L, c, p, N, O int64
	var P, Q, R, S, T, U, q, r, s, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae int64
	var af, ag, t, ah, ai, u float64
	v = m.G0
	b = v - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = i + l1
	af = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn10157(m, b+416, b+208, 487464, 4376112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		goto c
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = base.I32_trunc_sat_f64_u(ag)
	if j != 0 {
		goto c
	}
	if j != 0 {
		goto e
	}
	t = float64(1)
f:
	o = 2
	u = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = u
	B = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	f = Fn10049(m, B, 72)
	a = m.M
	g = i + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn10109(m, f, k, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(f)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn9185(m, b+384, b+128, b+112, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if Q&4294967167 != 67 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
d:
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4692370518135799808
	Fn10143(m, b+352, 3, b+224)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9876(m, b+336, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
		m.G0 = b + 2496
		return
	}
a:
	return
c:
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	ah = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn9870(m, b+336, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = J
	u = ai
	goto g
e:
	t = float64(0)
	goto f
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn9072(m, b+336, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, o, c, e, J, f, k, K, p, q, r, L, N int32
	var s, g, O, h, l, P, t, u, v, Q, R, w, i, S, j, n int32
	var T, x, y, z, U, V int32
	var d, W, X, Y, Z, A, B, aa, ab, ac, ad, ae, af, C, D, ag int64
	var ah, ai, aj, ak, al, am, an, E, F, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az float64
	G = m.G0
	b = G - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = J
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[14])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + K
	q = k & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	av = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = av
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn9881(m, b+256, b+160, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto k
	}
	g = s
l:
	if g == 0 {
		h = s
		goto m
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
m:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[15])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + P
	u = l & 65535
	v = u << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ax = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ax
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn9870(m, b+224, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto o
	}
	i = w
p:
	if i == 0 {
		j = w
		goto q
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = S
q:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[16])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + T
	y = n & 65535
	z = y << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	az = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = az
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(au)
	goto h
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	Fn9162(m, b+192, b+176, 244960, 3358464)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aw)
	goto l
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn9162(m, b+192, b+128, 278232, 3358536)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
o:
	i = base.I32_trunc_sat_f64_u(ay)
	goto p
e:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	Fn9162(m, b+192, b+64, 278256, 3358608)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, j, c, d, u, e, g, v, k, l, n, w, x int32
	var y, z, A, B, C, D, E, F, G, H int32
	var f, I, J, K, L, N, O, h, i, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, o, p, an, ao, ap, aq, ar, as, q int64
	var at, au float64
	r = m.G0
	b = r - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
h:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[17])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + v
	l = g & 65535
	n = l << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	au = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = au
d:
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	Fn9933(m, b+272, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn10157(m, b+352, b+160, 139696, 6031752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	z = Fn10129(m, b+144, 606096, 13)
	a = m.M
	if z == 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn10157(m, b+336, b+128, 150880, 6031824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+320, b+112, 139696, 6031896)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	C = Fn10129(m, b+96, 102208, 10)
	a = m.M
	if C == 0 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn10157(m, b+272, b+80, 693920, 6031968)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn10157(m, b+272, b+64, 150880, 6032040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn10157(m, b+304, b+48, 183536, 6032112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn10157(m, b+288, b+32, 593888, 6032184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9887(m, b+272, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2416
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(at)
	goto g
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	Fn9162(m, b+272, b+256, 872040, 6031680)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, o, c, e, J, f, k, K, p, q, r, L, N int32
	var s, g, O, h, l, P, t, u, v, Q, R, w, i, S, j, n int32
	var T, x, y, z, U, V int32
	var d, W, X, Y, Z, A, B, aa, ab, ac, ad, ae, af, C, D, ag int64
	var ah, ai, aj, ak, al, am, an, E, F, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az float64
	G = m.G0
	b = G - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = J
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[18])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + K
	q = k & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	av = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = av
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn9881(m, b+256, b+160, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto k
	}
	g = s
l:
	if g == 0 {
		h = s
		goto m
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
m:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + P
	u = l & 65535
	v = u << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ax = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ax
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9870(m, b+224, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto o
	}
	i = w
p:
	if i == 0 {
		j = w
		goto q
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = S
q:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[20])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + T
	y = n & 65535
	z = y << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	az = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = az
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(au)
	goto h
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	Fn9162(m, b+192, b+176, 264848, 3634368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aw)
	goto l
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn9162(m, b+192, b+128, 264936, 3634440)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
o:
	i = base.I32_trunc_sat_f64_u(ay)
	goto p
e:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	Fn9162(m, b+192, b+64, 310008, 3634512)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, e, x int32
	var y, z, A, B int32
	var c, f, C, D, E, F, G, H, d, I, g, h, J, K, L, N int64
	var O, P, Q, R, i, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var aj, ak float64
	j = m.G0
	a = j - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto c
	}
d:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	Fn10157(m, a+416, a+256, 96504, 4320456)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	Fn10157(m, a+400, a+240, 225600, 4320528)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	Fn10157(m, a+384, a+224, 475936, 4320600)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[21]))
	if q != 0 {
		goto e
	}
	r = Fn10115(m, 478872)
	b = m.M
	d = 72
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(r)
	s = Fn10115(m, 478920)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = I
	Fn9552(m, a+288, a+208)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 4684437129424535552
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	Fn9136(m, a+288, a+192, a+176, a+160, 0)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn9552(m, a+288, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, _consts[21])) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, _consts[22])) = R
e:
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	e = w + l1
	ak = *(*float64)(unsafe.Add(b, uint32(e)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = ak
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	Fn10157(m, a+336, a+128, 125840, 4320672)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	Fn10157(m, a+320, a+112, 220888, 4320744)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	Fn10157(m, a+304, a+96, 317152, 4320816)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[22]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[21]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2480
		return
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, q, c, g, J, h, k, K, r, s, t, L, N int32
	var O, P, l, u, i, Q, j, n, R, v, w, x, S, T, U, o int32
	var d int32
	var y, V, W, X, Y, p, Z, aa, ab, e, ac, z, ad, ae, af, ag int64
	var ah, ai, A, B, aj, ak, C int64
	var al, am, an, f, D, E, ao, ap, F float64
	G = m.G0
	b = G - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V == 7 {
		goto k
	}
	g = q
l:
	if g == 0 {
		h = q
		goto m
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = J
m:
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[23])))
	if int32(uint32(k)>>16) != h {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + K
	s = k & 65535
	t = s << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = W
	am = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = am
n:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	if p == 0 {
		goto e
	}
	if p != 7 {
		goto o
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto e
	}
o:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn10157(m, b+2208, b+80, 97528, 3471720)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = f
	e = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn1479(m, b+2208, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(z+-1) {
		goto p
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
g:
	if e != 1 {
		goto q
	}
	o = base.F64_eq(f, float64(12))
h:
	d = o ^ 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 2224
	return
a:
	return
k:
	g = base.I32_trunc_sat_f64_u(al)
	goto l
d:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn9162(m, b+2208, b+96, 245536, 3471648)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
e:
	Fn10017(m, 42, 96968)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e != 1 {
		goto r
	}
	if base.F64_eq(f, float64(99)) != 0 {
		goto i
	}
	d = 1
	goto b
p:
	if z == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	P = Fn10003(m, b+48)
	a = m.M
	if P == 0 {
		goto g
	}
	goto f
i:
	u = 0
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if af == 7 {
		goto s
	}
	i = u
t:
	if i == 0 {
		j = u
		goto u
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Q
u:
	if j == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[24])))
	if int32(uint32(n)>>16) != j {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	v = c + R
	w = n & 65535
	x = w << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ag
	ap = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ap
v:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9881(m, b+112, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if C != 1 {
		goto w
	}
	d = base.F64_eq(F, float64(102))
	goto b
r:
	l = 1
	if base.I32_wrap_i64(e) != l {
		d = l
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 99 {
		d = l
		goto b
	}
	goto i
s:
	i = base.I32_trunc_sat_f64_u(ao)
	goto t
j:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn9162(m, b+2208, b+32, 264792, 3471792)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto v
w:
	if base.I32_wrap_i64(C) != 1 {
		d = 0
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(F) == 102)
	goto b
q:
	if base.I32_wrap_i64(e) != 1 {
		o = 0
		goto h
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(f) == 12)
	goto h
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, z, A, h, c, d, B, e, g, C, i, j, k int32
	var D, E, F, G, l, H, I, J, K int32
	var f, L, N, n, O, P, Q, R, S, T, U, V, W, X, o, p int64
	var Y, Z, aa, ab, ac, ad, q, ae, af, ag, r, s, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, t int64
	var u, v, at, au, av float64
	w = m.G0
	b = w - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn1618(m, b+2416, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(n+-1) {
		goto g
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto c
	}
d:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	l = G + l1
	av = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = av
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn10157(m, b+352, b+128, 376, 3610536)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	Fn8763(m, b+288, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4688372418979299328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	Fn9218(m, b+336, b+96, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9876(m, b+320, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2432
	return
a:
	return
c:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q == 7 {
		goto i
	}
	d = h
j:
	if d == 0 {
		e = h
		goto k
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
k:
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(g)>>16) != e {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + C
	j = g & 65535
	k = j << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	au = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = au
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Fn10157(m, b+336, b+208, 133880, 3610464)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	Fn9876(m, b+320, b+192, b+176, b+160, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
g:
	if n == 0 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	A = Fn10003(m, b+240)
	a = m.M
	if A == 0 {
		goto d
	}
	goto c
i:
	d = base.I32_trunc_sat_f64_u(at)
	goto j
e:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn9162(m, b+320, b+224, 269432, 3610392)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var v, a, w, x, y, g, z, A, B, C, D, E, F, G int32
	var H float64
	var c, h, I, J, K, d, i, j, k, l, L, N, O, P, e, n int64
	var o, p, q, Q, R, S, T, f, r, s, t, u, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad int64
	v = m.G0
	a = v - 2656
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(w-(a+608)) < 131073 {
		goto b
	}
	Fn8678(m, a+608)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	g = y + l1
	H = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = H
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	I = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = K
	Fn9870(m, a+576, a+304, a+288, a+272)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	i = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	j = 4694609673565765632
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	Fn9329(m, a+560, a+256, a+240)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	l = 4663697316467703808
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	L = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = P
	Fn9898(m, a+544, a+224, a+208, a+192)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	n = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	o = 4694609742285242368
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	Fn9329(m, a+528, a+176, a+160)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	q = 4686476173738246144
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	Q = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	Fn9898(m, a+512, a+144, a+128, a+112)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	r = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	s = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	Fn9329(m, a+496, a+96, a+80)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	U = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	Fn9898(m, a+480, a+64, a+48, a+32)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if G == 0 {
		goto c
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ab
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2656
	return
a:
	return
c:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ad
	goto d
}
func Fn2266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, h, d, e, w, f, g, x, i, j, k, y, z int32
	var A, B, l, C, D, E, F, n, G, H, I int32
	var c, J, K, L, N, O, P, Q, R, o, S, T, p, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, q, ae, af, ag, ah, ai, aj, ak, al int64
	var am int64
	var an, ao, r, s, ap, aq, ar float64
	t = m.G0
	b = t - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = w
h:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + x
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	ao = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ao
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	Fn10157(m, b+288, b+176, 162928, 3233472)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(o+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+288))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
k:
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn10157(m, b+256, b+144, 162928, 3233616)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	E = Fn10129(m, b+128, 96616, 6)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	n = d + F
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aq = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aq
	if E == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+208, b+112, 275168, 3233688)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 2368
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(an)
	goto g
e:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn9162(m, b+208, b+192, 245448, 3233400)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
b:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	l = d + B
	ap = *(*float64)(unsafe.Add(a, uint32(l)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ap
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn10157(m, b+208, b+80, 275216, 3233544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
j:
	if o == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	A = Fn10003(m, b+160)
	a = m.M
	if A != 0 {
		goto k
	}
	goto b
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn10157(m, b+208, b+96, 275120, 3233760)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, b, ad, ae, L, c, af, ag, N, O, P, Q, ah, ai, g, h int32
	var l, n, s, t, u, v, C, D, E, F, aj int32
	var ak, d, R, al, am, o, p, w, x, y, e, f float64
	var S, an, i, ao, ap, j, T, k, U, q, r, V, W, X, aq, z int64
	var A, B, G, H, I, Y, Z, ar, J, aa, ab, as, K, at, au, av int64
	var aw, ax, ay int64
	ac = m.G0
	b = ac - 2240
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	c = L + l1
	ak = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ak
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	an = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	Fn10157(m, b+2224, b+72, 262352, 4383528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = d
	if 1 < uint64(i+-1) {
		goto h
	}
	R = float64(0)
	if base.F64_gt(d, R)|base.F64_lt(d, R) != 1 {
		goto b
	}
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	U = 255
	q = base.I64_extend_i32_u(g) & U
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	r = base.I64_extend_i32_u(h) & U
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	o = *(*float64)(unsafe.Add(a, uint32(c)+40))
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	V = i + -1
	if 3 < uint64(V) {
		s = g
		z = i
		w = d
		t = l
		A = q
		u = h
		B = r
		v = n
		x = o
		y = p
		goto a
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		s = g
		z = i
		w = d
		t = l
		A = q
		u = h
		B = r
		v = n
		x = o
		y = p
		goto a
	case 3:
		goto j
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto k
	}
	X = W
l:
	C = g
	G = X
	D = l
	H = q
	E = h
	I = r
	F = n
	e = o
	f = p
e:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	switch E&255 + -1 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
o:
	J = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
f:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	switch C&255 + -1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	}
r:
	K = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
g:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	at = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	Fn9927(m, l0, 2, F+4358, b+40, D, b+24, b+8, 3, b+88)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		m.G0 = b + 2240
		return
	}
d:
	return
a:
	C = s
	G = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	D = t
	H = A
	E = u
	I = B
	F = v
	e = x
	f = y
	goto e
b:
	N = 0
	O = Fn10106(m, N, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+O))) = N
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	T = 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	al = *(*float64)(unsafe.Add(a, uint32(c)+40))
	am = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	s = P
	z = 72
	w = base.F64_convert_i32_u(O)
	t = ai
	A = base.I64_extend_i32_u(P) & T
	u = Q
	B = base.I64_extend_i32_u(Q) & T
	v = ah
	x = al
	y = am
	goto a
h:
	if i == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	ag = Fn10003(m, b+56)
	a = m.M
	if ag != 0 {
		goto i
	}
	goto b
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		s = g
		z = 4
		w = d
		t = l
		A = q
		u = h
		B = r
		v = n
		x = o
		y = p
		goto a
	}
s:
	aq = Fn9997(m, d)
	a = m.M
	C = g
	G = aq
	D = l
	H = q
	E = h
	I = r
	F = n
	e = o
	f = p
	goto e
k:
	X = 9221120237041090560
	goto l
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto o
	}
t:
	ar = Fn9997(m, f)
	a = m.M
	J = ar
	goto f
m:
	Y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Y) {
		goto u
	}
	Z = Y
v:
	J = Z
	goto f
u:
	Z = 9221120237041090560
	goto v
q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto r
	}
w:
	as = Fn9997(m, e)
	a = m.M
	K = as
	goto g
p:
	aa = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aa) {
		goto x
	}
	ab = aa
y:
	K = ab
	goto g
x:
	ab = 9221120237041090560
	goto y
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, k, d, e, f, F, g, j, G, l, n, o, H int32
	var I, J, p, K, L, N, O int32
	var h, P, Q, R, S, T, q, r, i, U, V, W, X, s, Y, Z int64
	var aa, ab, ac, ad, t, u, v, c, w, x, y, ae, af, ag, ah, ai int64
	var aj, z int64
	var ak, al, am, A, B, an float64
	C = m.G0
	b = C - 2480
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	ak = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ak
	al = *(*float64)(unsafe.Add(a, uint32(l3)))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Q == 7 {
		goto e
	}
	f = k
f:
	if f == 0 {
		g = k
		goto g
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = F
g:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[30])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	l = d + G
	n = j & 65535
	o = n << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = R
	am = *(*float64)(unsafe.Add(a, uint32(l+o+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = am
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn9876(m, b+336, b+160, b+144, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(s+-1) {
		goto i
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+336))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto b
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
l:
	m.G0 = b + 2480
	return
a:
	return
e:
	f = base.I32_trunc_sat_f64_u(al)
	goto f
d:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn9162(m, b+2464, b+176, 214592, 4181136)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
b:
	an = *(*float64)(unsafe.Add(a, uint32(e)+24))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = an
	if p&127 != 67 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
n:
	t = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4691726066882969600
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	Fn10143(m, b+352, 3, b+256)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	y = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn9125(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn10015(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if s == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	J = Fn10003(m, b+96)
	a = m.M
	if J != 0 {
		goto j
	}
	goto b
m:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	Fn9072(m, b+304, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
k:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto l
}
func Fn2869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, e, x int32
	var y, z, A, B int32
	var c, f, C, D, E, F, G, H, d, I, g, h, J, K, L, N int64
	var O, P, Q, R, i, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var aj, ak float64
	j = m.G0
	a = j - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto c
	}
d:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	Fn10157(m, a+416, a+256, 96504, 4321752)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	Fn10157(m, a+400, a+240, 368, 4321824)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	Fn10157(m, a+384, a+224, 3152, 4321896)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[31]))
	if q != 0 {
		goto e
	}
	r = Fn10115(m, 479360)
	b = m.M
	d = 72
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(r)
	s = Fn10115(m, 479408)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = I
	Fn9552(m, a+288, a+208)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 4684437129424535552
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	Fn9136(m, a+288, a+192, a+176, a+160, 0)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn9552(m, a+288, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, _consts[31])) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, _consts[32])) = R
e:
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	e = w + l1
	ak = *(*float64)(unsafe.Add(b, uint32(e)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = ak
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	Fn10157(m, a+336, a+128, 125840, 4321968)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	Fn10157(m, a+320, a+112, 133880, 4322040)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	Fn10157(m, a+304, a+96, 317152, 4322112)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[31]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2480
		return
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var r, f, P, g, k, Q, s, t, u, R, S, v, h, T, i, l int32
	var U, w, x, y, V, W int32
	var X, Y, Z, aa, ab, ac, z, A, ad, ae, af, ag, ah, ai, aj, ak int64
	var B, C, al, am, an, ao, ap, aq, D, E, F, G, ar, as, at, au int64
	var av, aw, ax, ay, az, aA float64
	H = m.G0
	b = H - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto g
	}
	d = n
h:
	if d == 0 {
		e = n
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
i:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	aw = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aw
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn9870(m, b+208, b+160, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto k
	}
	f = r
l:
	if f == 0 {
		g = r
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = P
m:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	ay = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
n:
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9881(m, b+208, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto o
	}
	h = v
p:
	if h == 0 {
		i = v
		goto q
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = T
q:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[35])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + U
	x = l & 65535
	y = x << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	aA = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aA
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = 4681557233593483264
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(av)
	goto h
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn9162(m, b+208, b+176, 295504, 3444792)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(ax)
	goto l
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn9162(m, b+208, b+112, 268064, 3444864)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(az)
	goto p
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9162(m, b+208, b+64, 245008, 3444936)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, j, C, k, l, D, E, g, n, c, F, G int32
	var o, H, I, p, d, q, J, K, L int32
	var f, r, N, s, O, P, Q, R, S, T, U, V, h, t, u, W int64
	var X, Y, Z, aa, v, w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an int64
	var ao, ap, x, y, aq, i, ar, as float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	ao = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn10157(m, b+288, b+192, 487464, 4590168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != s {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.F64_ge(ap, float64(0))
	if k != 0 {
		goto c
	}
	if k != 0 {
		goto f
	}
	x = float64(0)
g:
	h = 2
	i = x
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	g = Fn10106(m, 0, 2)
	a = m.M
	n = 3
	Fn9120(m, b+256, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = e + base.I32_trunc_sat_f64_u(ar)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	G = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 608032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9394(m, b+2368, b+128, 2363136, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	p = 4
	Fn9120(m, b+240, p)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693353825128415232
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	if q != 0 {
		goto j
	}
	J = Fn10115(m, 608072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+2368, b+80, 2363208, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = an
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn8863(m, b+2368, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = V
	i = aq
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	l = Fn10149(m, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(l) <= 1 {
		goto c
	}
	if uint32(l) < 2 {
		goto l
	}
	y = float64(0)
m:
	h = 2
	i = y
	goto d
f:
	x = float64(1)
	goto g
l:
	y = float64(1)
	goto m
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, j, C, k, l, D, E, g, n, c, F, G int32
	var o, H, I, p, d, q, J, K, L int32
	var f, r, N, s, O, P, Q, R, S, T, U, V, h, t, u, W int64
	var X, Y, Z, aa, v, w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an int64
	var ao, ap, x, y, aq, i, ar, as float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	ao = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn10157(m, b+288, b+192, 487464, 4642152)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != s {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.F64_ge(ap, float64(0))
	if k != 0 {
		goto c
	}
	if k != 0 {
		goto f
	}
	x = float64(0)
g:
	h = 2
	i = x
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	g = Fn10106(m, 0, 2)
	a = m.M
	n = 3
	Fn9120(m, b+256, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = e + base.I32_trunc_sat_f64_u(ar)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	G = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 621584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9394(m, b+2368, b+128, 2377824, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	p = 4
	Fn9120(m, b+240, p)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693586096959782912
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if q != 0 {
		goto j
	}
	J = Fn10115(m, 621624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+2368, b+80, 2377896, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = an
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn8863(m, b+2368, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = V
	i = aq
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	l = Fn10149(m, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(l) <= 1 {
		goto c
	}
	if uint32(l) < 2 {
		goto l
	}
	y = float64(0)
m:
	h = 2
	i = y
	goto d
f:
	x = float64(1)
	goto g
l:
	y = float64(1)
	goto m
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, j, C, k, l, D, E, g, n, c, F, G int32
	var o, H, I, p, d, q, J, K, L int32
	var f, r, N, s, O, P, Q, R, S, T, U, V, h, t, u, W int64
	var X, Y, Z, aa, v, w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an int64
	var ao, ap, x, y, aq, i, ar, as float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	ao = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn10157(m, b+288, b+192, 487464, 4891200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != s {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.F64_ge(ap, float64(0))
	if k != 0 {
		goto c
	}
	if k != 0 {
		goto f
	}
	x = float64(0)
g:
	h = 2
	i = x
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	g = Fn10106(m, 0, 2)
	a = m.M
	n = 3
	Fn9120(m, b+256, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = e + base.I32_trunc_sat_f64_u(ar)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	G = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 655224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9394(m, b+2368, b+128, 2410080, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	p = 4
	Fn9120(m, b+240, p)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693875062359457792
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if q != 0 {
		goto j
	}
	J = Fn10115(m, 655264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+2368, b+80, 2410152, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = an
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn8863(m, b+2368, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = V
	i = aq
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	l = Fn10149(m, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(l) <= 1 {
		goto c
	}
	if uint32(l) < 2 {
		goto l
	}
	y = float64(0)
m:
	h = 2
	i = y
	goto d
f:
	x = float64(1)
	goto g
l:
	y = float64(1)
	goto m
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
}
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, y, i, z, e, g, A, c, j, B, C, D, E int32
	var F, G, H, I, J, K, L int32
	var d, k, N, O, P, Q, R, S, T, l, U, V, W, X, Y, Z int64
	var aa, ab, n, o, p, q, ac, h, r, s, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, t, u, f float64
	v = m.G0
	b = v - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	av = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn10157(m, b+384, b+248, 6328, 4261200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	e = b + 288
	g = b + 232
	A = m.G0
	c = A - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	Fn8721(m, c+32, c+16)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(aw))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[42]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(D)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+368, 4)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn10157(m, b+352, b+200, 376, 4261272)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn9306(m, b+272, b+184, b+168)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = n + -1
	if 3 < uint64(o) {
		goto b
	}
	switch base.I32_wrap_i64(o) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	p = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(p) {
		goto l
	}
	q = p
m:
	h = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn9895(m, b+336, b+152, b+136, b+120, 1, b+264)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn10157(m, b+320, b+104, 470680, 4261344)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn9876(m, b+304, b+88, b+72, b+56, b+40)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn10004(m, l0, b+24, b+8)
	a = m.M
o:
	m.G0 = b + 2464
	return
j:
	if l == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	E = Fn10003(m, b+216)
	a = m.M
	if E == 0 {
		goto f
	}
	goto e
b:
	h = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	ac = Fn9997(m, f)
	a = m.M
	h = ac
	goto g
l:
	q = 9221120237041090560
	goto m
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto o
}
func Fn3499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, j, C, k, l, D, E, g, n, c, F, G int32
	var o, H, I, p, d, q, J, K, L int32
	var f, r, N, s, O, P, Q, R, S, T, U, V, h, t, u, W int64
	var X, Y, Z, aa, v, w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an int64
	var ao, ap, x, y, aq, i, ar, as float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	ao = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn10157(m, b+288, b+192, 487464, 4548552)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != s {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.F64_ge(ap, float64(0))
	if k != 0 {
		goto c
	}
	if k != 0 {
		goto f
	}
	x = float64(0)
g:
	h = 2
	i = x
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	g = Fn10106(m, 0, 2)
	a = m.M
	n = 3
	Fn9120(m, b+256, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = e + base.I32_trunc_sat_f64_u(ar)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	G = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 594544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9394(m, b+2368, b+128, 2348160, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	p = 4
	Fn9120(m, b+240, p)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693353825128415232
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if q != 0 {
		goto j
	}
	J = Fn10115(m, 594584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+2368, b+80, 2348232, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = an
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn8863(m, b+2368, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = V
	i = aq
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	l = Fn10149(m, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(l) <= 1 {
		goto c
	}
	if uint32(l) < 2 {
		goto l
	}
	y = float64(0)
m:
	h = 2
	i = y
	goto d
f:
	x = float64(1)
	goto g
l:
	y = float64(1)
	goto m
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
}
func Fn3664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, e, c, d, t, g, u, v, w, h, x, y, z int32
	var A, f, B, C, D, E, F, G, H, I, J, K, L int32
	var i, j, k, N, O, P, Q, R, S, T, U, V, l, W, n, o int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, p int64
	var at, au, av float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = at
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	g = e + t
	au = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = au
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	Fn10157(m, b+272, b+240, 127168, 5838072)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn9876(m, b+256, b+224, b+208, b+192, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	h = e + w
	av = *(*float64)(unsafe.Add(a, uint32(h)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = av
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	Fn10157(m, b+256, b+160, 127168, 5838144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	B = Fn10113(m, f+7127, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(B)
	if z == A {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn9166(m, b+256, b+80, 56584, b+64, 5838288, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = Fn10113(m, f+7128, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(E)
	if D == 0 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn9166(m, b+256, b+48, 56576, b+32, 5838432, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = Fn10113(m, f+7129, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(H)
	if G == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9166(m, b+256, b+16, 725056, b, 5838576, 1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 2352
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, e, x int32
	var y, z, A, B int32
	var c, f, C, D, E, F, G, H, d, I, g, h, J, K, L, N int64
	var O, P, Q, R, i, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var aj, ak float64
	j = m.G0
	a = j - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto c
	}
d:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	Fn10157(m, a+416, a+256, 96504, 4321320)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	Fn10157(m, a+400, a+240, 368, 4321392)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	Fn10157(m, a+384, a+224, 3152, 4321464)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[47]))
	if q != 0 {
		goto e
	}
	r = Fn10115(m, 479264)
	b = m.M
	d = 72
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(r)
	s = Fn10115(m, 479312)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = I
	Fn9552(m, a+288, a+208)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 4684437129424535552
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	Fn9136(m, a+288, a+192, a+176, a+160, 0)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn9552(m, a+288, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, _consts[47])) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, _consts[48])) = R
e:
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	e = w + l1
	ak = *(*float64)(unsafe.Add(b, uint32(e)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = ak
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	Fn10157(m, a+336, a+128, 125840, 4321536)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	Fn10157(m, a+320, a+112, 133880, 4321608)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	Fn10157(m, a+304, a+96, 317152, 4321680)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[47]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2480
		return
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, b, x, y, e, d, z, A, B, f, C, D, E, F, G, H int32
	var I int32
	var c, g, h, J, K, L, N, O, P, Q, R, i, S, T, U, V int64
	var W, j, X, Y, Z, aa, k, ab, ac, l, n, ad, ae, o, p, af int64
	var ag, q, r, ah, ai int64
	var s, t, aj, ak, u, v float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+368)) < 131073 {
		goto f
	}
	Fn8678(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	g = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h != 1 {
		goto h
	}
	if g != 1 {
		goto a
	}
	if base.F64_eq(s, t) != 0 {
		goto d
	}
a:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = B + l1
	aj = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aj
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn10157(m, b+320, b+144, 112408, 2692536)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn9878(m, b+352, b+128, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if j == 0 {
		goto e
	}
	if j != 7 {
		goto i
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto e
	}
i:
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn9889(m, b+288, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(k+-1) {
		goto j
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+288))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto g
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto k
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2416
	return
c:
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto l
	}
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto b
h:
	e = base.I32_wrap_i64(g)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto m
	}
	if e&-129 == 67 {
		goto n
	}
m:
	if d != e {
		goto a
	}
	if d != 4 {
		goto o
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	z = Fn10146(m, b+240, b+224)
	a = m.M
	if z == 0 {
		goto d
	}
	goto a
o:
	if base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(t) {
		goto d
	}
	goto a
n:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	A = Fn10130(m, b+208, b+192)
	a = m.M
	if A == 0 {
		goto a
	}
	goto d
g:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto p
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
j:
	if k == 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	F = Fn10003(m, b+64)
	a = m.M
	if F == 0 {
		goto e
	}
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, h, k, A, B, C, D, E, F, G, l, d, n int32
	var H, I, e int32
	var c, o, J, K, L, f, g, N, O, P, Q, R, S, T, U, p int64
	var q, V, W, r, X, Y, s, Z, aa, ab, ac, ad, t, ae, af, ag int64
	var ah, ai int64
	var aj, i, j, ak, u, v, w, al, am, an float64
	x = m.G0
	b = x - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	k = h + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	aj = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn9878(m, b+224, b+192, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if f == 0 {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if f != 7 {
		g = f
		j = i
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		g = f
		j = i
		goto d
	}
g:
	g = 7
	j = float64(0)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	if base.I32_wrap_i64(g) != 7 {
		goto e
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto e
	}
	e = b + 288
f:
	ah = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2384
	return
a:
	return
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+320, b+160, 760424, 5717184)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn9878(m, b+304, b+144, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn10157(m, b+224, b+112, 760432, 5717256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9878(m, b+272, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(r+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
i:
	w = float64(723208)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = w
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9878(m, b+224, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+224))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	l = 2
	Fn9120(m, b+240, l)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = h + base.I32_trunc_sat_f64_u(am)
	an = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = al
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	if n != 0 {
		goto k
	}
	H = Fn10115(m, 800144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(H)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn9394(m, b+224, b+16, 2520528, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = b + 240
	goto f
b:
	w = float64(797888)
	goto j
h:
	if r == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	F = Fn10003(m, b+64)
	a = m.M
	if F != 0 {
		goto i
	}
	goto b
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	e = b + 240
	goto f
}
func Fn4734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, n, c, d, F, e, h, G, o, p, q, H int32
	var I, r, f, J, g, i, K, s, t, u, L, N, O, P int32
	var v, w, Q, R, S, T, U, V, W, X, j, k, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, l, x, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, y int64
	var z, A, au, av, aw, ax float64
	B = m.G0
	b = B - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(w+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto d
	}
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2320
	return
a:
	return
d:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 7 {
		goto i
	}
	d = n
j:
	if d == 0 {
		e = n
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
k:
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(h)>>16) != e {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + G
	p = h & 65535
	q = p << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	av = *(*float64)(unsafe.Add(a, uint32(o+q+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = av
l:
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn9876(m, b+208, b+160, b+144, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto m
	}
	f = r
n:
	if f == 0 {
		g = r
		goto o
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
o:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[51])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + K
	t = i & 65535
	u = t << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ax = *(*float64)(unsafe.Add(a, uint32(s+u+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ax
p:
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	if base.I32_wrap_i64(l) != 9 {
		goto q
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn8799(m, b+224, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9876(m, b+208, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	if w == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	E = Fn10003(m, b+192)
	a = m.M
	if E == 0 {
		goto b
	}
	goto d
i:
	d = base.I32_trunc_sat_f64_u(au)
	goto j
e:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn9162(m, b+208, b+176, 451224, 4004592)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	f = base.I32_trunc_sat_f64_u(aw)
	goto n
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn9162(m, b+208, b+96, 441472, 4004664)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
q:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	Fn10157(m, b+224, b+80, 46288, 4004736)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, y, i, z, e, g, A, c, j, B, C, D, E int32
	var F, G, H, I, J, K, L int32
	var d, k, N, O, P, Q, R, S, T, l, U, V, W, X, Y, Z int64
	var aa, ab, n, o, p, q, ac, h, r, s, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, t, u, f float64
	v = m.G0
	b = v - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	av = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn10157(m, b+384, b+248, 6328, 4261488)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	e = b + 288
	g = b + 232
	A = m.G0
	c = A - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	Fn8721(m, c+32, c+16)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(aw))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[42]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(D)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+368, 4)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn10157(m, b+352, b+200, 376, 4261560)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn9306(m, b+272, b+184, b+168)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = n + -1
	if 3 < uint64(o) {
		goto b
	}
	switch base.I32_wrap_i64(o) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	p = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(p) {
		goto l
	}
	q = p
m:
	h = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn9895(m, b+336, b+152, b+136, b+120, 1, b+264)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn10157(m, b+320, b+104, 470696, 4261632)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn9876(m, b+304, b+88, b+72, b+56, b+40)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn10004(m, l0, b+24, b+8)
	a = m.M
o:
	m.G0 = b + 2464
	return
j:
	if l == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	E = Fn10003(m, b+216)
	a = m.M
	if E == 0 {
		goto f
	}
	goto e
b:
	h = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	ac = Fn9997(m, f)
	a = m.M
	h = ac
	goto g
l:
	q = 9221120237041090560
	goto m
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto o
}
func Fn4925(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, s int32
	var c, e, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, f, g, d, aa, ab, ac, ad, ae, af int64
	var ag float64
	h = m.G0
	a = h - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	j = m.ExcPending
	if j != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	ag = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		goto c
	}
e:
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	Fn10157(m, a+368, a+96, 271072, 3116688)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	Fn10157(m, a+352, a+80, 271056, 3116760)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	Fn10157(m, a+336, a+64, 162928, 3116832)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if z&4294967167 != 67 {
		goto f
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
g:
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if G&4294967167 != 67 {
		goto h
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = I
i:
	L = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if O&4294967167 != 67 {
		goto j
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
k:
	T = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if V&4294967167 != 67 {
		goto l
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = X
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4688404579694411776
	aa = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4688411726519992320
	ac = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4688412001397899264
	ae = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = 4688412551153713152
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4688412963470573568
	Fn10143(m, l0, 9, a+112)
	b = m.M
	m.G0 = a + 2432
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = D
	Fn9072(m, a+256, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	J = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	Fn9072(m, a+256, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	R = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	Fn9072(m, a+256, a+16)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
l:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	Fn9072(m, a+256, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var k, a, l, n, e, d, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A int32
	var c, f, B, C, D, E, F, g, G, H, h, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al int64
	var am, i, j, an, ao float64
	k = m.G0
	a = k - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(l-(a+416)) < 131073 {
		goto b
	}
	Fn8678(m, a+416)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 37
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	am = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	B = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
	Fn10157(m, a+352, a+256, 521016, 4453008)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = F
	Fn9906(m, a+400, a+240, a+224)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(g+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+400))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 0
f:
	A = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if A == 0 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	Fn10004(m, l0, a+16, a)
	b = m.M
h:
	m.G0 = a + 2464
	return
a:
	return
c:
	h = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	an = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	Fn10157(m, a+336, a+192, 522024, 4453080)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+408))
	if s != 72 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+400))
	t = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(ao))+12))
	if t == 0 {
		goto j
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	Fn10157(m, a+288, a+128, 212544, 4453152)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Fn9881(m, a+304, a+112, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
k:
	S = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = T
l:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = af
	Fn9870(m, a+384, a+64, a+48, a+32)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
e:
	if g == 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	q = Fn10003(m, a+208)
	b = m.M
	if q == 0 {
		goto d
	}
	goto c
i:
	U = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	Fn10157(m, a+272, a+176, 212544, 6252504)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Z
	Fn9881(m, a+320, a+160, a+144)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
j:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = R
	Fn8734(m, a+304, a+80)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
g:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(l0))) = al
	goto h
}
func Fn5341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, g, d, B, C, D, E, j, k, F, G, H, I int32
	var J, h, e, K, L int32
	var c, l, N, O, P, Q, R, n, S, T, o, U, V, W, X, Y int64
	var p, Z, aa, ab, f, ac, ad, q, r, s, t, u, ae, v int64
	var af, w, x, ag, i float64
	y = m.G0
	b = y - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	af = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn10157(m, b+432, b+208, 721248, 5620704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Fn10157(m, b+416, b+192, 721928, 5620776)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	Fn10157(m, b+400, b+176, 473728, 5620848)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(n+-1) {
		goto e
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+400))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto b
	}
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
f:
	m.G0 = b + 2512
	return
a:
	return
b:
	j = 0
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+k))) = j
	ag = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ag
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	Fn10157(m, b+368, b+144, 721248, 5620920)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn10157(m, b+352, b+128, 721928, 5620992)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn10157(m, b+336, b+112, 473728, 5621064)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = i
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn9212(m, b+288, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	h = Fn10049(m, J, 72)
	a = m.M
	e = g + h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(h)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn9301(m, b+288, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = i
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn8869(m, l0, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
e:
	if n == 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	E = Fn10003(m, b+160)
	a = m.M
	if E == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, g, d, B, C, D, E, j, k, F, G, H, I int32
	var J, h, e, K, L int32
	var c, l, N, O, P, Q, R, n, S, T, o, U, V, W, X, Y int64
	var p, Z, aa, ab, f, ac, ad, q, r, s, t, u, ae, v int64
	var af, w, x, ag, i float64
	y = m.G0
	b = y - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	af = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn10157(m, b+432, b+208, 721248, 5623656)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Fn10157(m, b+416, b+192, 721928, 5623728)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	Fn10157(m, b+400, b+176, 473728, 5623800)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(n+-1) {
		goto e
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+400))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto b
	}
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
f:
	m.G0 = b + 2512
	return
a:
	return
b:
	j = 0
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+k))) = j
	ag = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ag
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	Fn10157(m, b+368, b+144, 721248, 5623872)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn10157(m, b+352, b+128, 721928, 5623944)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn10157(m, b+336, b+112, 473728, 5624016)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = i
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn9212(m, b+288, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	h = Fn10049(m, J, 72)
	a = m.M
	e = g + h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(h)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn9301(m, b+288, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = i
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn8869(m, l0, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
e:
	if n == 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	E = Fn10003(m, b+160)
	a = m.M
	if E == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, y, i, z, e, g, A, c, j, B, C, D, E int32
	var F, G, H, I, J, K, L int32
	var d, k, N, O, P, Q, R, S, T, l, U, V, W, X, Y, Z int64
	var aa, ab, n, o, p, q, ac, h, r, s, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, t, u, f float64
	v = m.G0
	b = v - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	av = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn10157(m, b+384, b+248, 6328, 4260624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	e = b + 288
	g = b + 232
	A = m.G0
	c = A - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	Fn8721(m, c+32, c+16)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(aw))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[42]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(D)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+368, 4)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn10157(m, b+352, b+200, 376, 4260696)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn9306(m, b+272, b+184, b+168)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = n + -1
	if 3 < uint64(o) {
		goto b
	}
	switch base.I32_wrap_i64(o) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	p = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(p) {
		goto l
	}
	q = p
m:
	h = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn9895(m, b+336, b+152, b+136, b+120, 1, b+264)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn10157(m, b+320, b+104, 470624, 4260768)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn9876(m, b+304, b+88, b+72, b+56, b+40)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn10004(m, l0, b+24, b+8)
	a = m.M
o:
	m.G0 = b + 2464
	return
j:
	if l == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	E = Fn10003(m, b+216)
	a = m.M
	if E == 0 {
		goto f
	}
	goto e
b:
	h = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	ac = Fn9997(m, f)
	a = m.M
	h = ac
	goto g
l:
	q = 9221120237041090560
	goto m
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto o
}
func Fn5600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, j, C, k, l, D, E, g, n, c, F, G int32
	var o, H, I, p, d, q, J, K, L int32
	var f, r, N, s, O, P, Q, R, S, T, U, V, h, t, u, W int64
	var X, Y, Z, aa, v, w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an int64
	var ao, ap, x, y, aq, i, ar, as float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	ao = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn10157(m, b+288, b+192, 487464, 5013600)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != s {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.F64_ge(ap, float64(0))
	if k != 0 {
		goto c
	}
	if k != 0 {
		goto f
	}
	x = float64(0)
g:
	h = 2
	i = x
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	g = Fn10106(m, 0, 2)
	a = m.M
	n = 3
	Fn9120(m, b+256, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = e + base.I32_trunc_sat_f64_u(ar)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	G = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 666776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9394(m, b+2368, b+128, 2422896, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	p = 4
	Fn9120(m, b+240, p)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1208420291
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693875062359457792
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = v
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = base.F64_convert_i32_u(g)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	if q != 0 {
		goto j
	}
	J = Fn10115(m, 666816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+2368, b+80, 2422968, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = an
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn8863(m, b+2368, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = V
	i = aq
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	l = Fn10149(m, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(l) <= 1 {
		goto c
	}
	if uint32(l) < 2 {
		goto l
	}
	y = float64(0)
m:
	h = 2
	i = y
	goto d
f:
	x = float64(1)
	goto g
l:
	y = float64(1)
	goto m
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
}
func Fn5624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, i, k, E, e, h, F, c, l, G, H, I, J int32
	var K, L, N, n, f, O, o, P, Q, R, S int32
	var d, T, U, V, W, X, p, Y, Z, aa, ab, q, ac, ad, ae, af int64
	var ag, ah, ai, aj, r, s, t, ak, j, u, v, al, am, w, x, an int64
	var ao, ap, aq, ar, as, at, au, av, y int64
	var aw, g, ax, z, A, ay float64
	B = m.G0
	b = B - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	aw = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aw
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	Fn10157(m, b+272, b+216, 316048, 5270712)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	g = *(*float64)(unsafe.Add(a, uint32(b)+272))
	e = b + 256
	h = b + 200
	F = m.G0
	c = F - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 6 {
		goto h
	}
	if l != 33 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	Fn8721(m, c+32, c+16)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(q+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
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
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(ax))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[42]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+336, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn10157(m, b+320, b+168, 376, 5270784)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn9306(m, b+272, b+152, b+136)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = p + -1
	if 3 < uint64(r) {
		goto b
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	s = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(s) {
		goto l
	}
	t = s
m:
	j = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Fn9895(m, b+304, b+120, b+104, b+88, 1, b+248)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 2
	Fn9120(m, b+288, n)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = i + base.I32_trunc_sat_f64_u(ay)
	O = 1794
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(O)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	if o != 0 {
		goto n
	}
	P = Fn10115(m, 693752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+232)) = base.F64_convert_i32_u(P)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn9394(m, b+272, b+72, 2455728, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
o:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	Fn5615(m, b+272, b+40, b+24, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2416
	return
j:
	if q == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	J = Fn10003(m, b+184)
	a = m.M
	if J == 0 {
		goto f
	}
	goto e
b:
	j = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
k:
	if base.F64_ge(g, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
l:
	t = 9221120237041090560
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto o
}
func Fn5626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, i, j, g, h, C, c, k, D, E, F, G, H int32
	var I, J, K, L, l, e, n, N, O, P, Q int32
	var d, o, R, S, T, U, V, p, W, X, Y, Z, aa, ab, ac, ad int64
	var q, r, ae, af, s, t, f, u, ag, ah, v, ai, aj, ak, al, am int64
	var an, ao, ap, aq, w int64
	var ar, as, x, y, at, au, av float64
	z = m.G0
	b = z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = i + l1
	ar = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ar
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	g = b + 352
	h = b + 248
	C = m.G0
	c = C - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k == 6 {
		goto f
	}
	if k != 33 {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	Fn8721(m, c+32, c+16)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	Fn8779(m, g, c)
	a = m.M
c:
	m.G0 = c + 48
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(p+-1) {
		goto h
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+352))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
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
f:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(as))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[42]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(F)>>4) & 1)
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto c
d:
	Fn9120(m, b+416, 4)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	Fn10157(m, b+400, b+216, 376, 5274096)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn9306(m, b+336, b+200, b+184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = -2251799813685248
	q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	Fn9895(m, b+384, b+168, b+152, b+136, 0, b+328)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn5625(m, b+336, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	at = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn9121(m, b+336, b+120, b+104, b+88)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	l = 2
	Fn9120(m, b+368, l)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = i + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = au
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = at
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	if n != 0 {
		goto i
	}
	N = Fn10115(m, 694456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = base.F64_convert_i32_u(N)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	Fn9394(m, b+336, b+72, 2456448, b+56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn5615(m, b+336, b+40, b+24, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2496
	return
h:
	if p == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	G = Fn10003(m, b+232)
	a = m.M
	if G == 0 {
		goto e
	}
	goto d
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(n)
	goto j
}
func Fn5677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, j, C, k, l, D, E, g, n, c, F, G int32
	var o, H, I, p, d, q, J, K, L int32
	var f, r, N, s, O, P, Q, R, S, T, U, V, h, t, u, W int64
	var X, Y, Z, aa, v, w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an int64
	var ao, ap, x, y, aq, i, ar, as float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	ao = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn10157(m, b+288, b+192, 487464, 4848792)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != s {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.F64_ge(ap, float64(0))
	if k != 0 {
		goto c
	}
	if k != 0 {
		goto f
	}
	x = float64(0)
g:
	h = 2
	i = x
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	g = Fn10106(m, 0, 2)
	a = m.M
	n = 3
	Fn9120(m, b+256, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = e + base.I32_trunc_sat_f64_u(ar)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	G = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 644504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9394(m, b+2368, b+128, 2396976, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	p = 4
	Fn9120(m, b+240, p)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693782978260631552
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	if q != 0 {
		goto j
	}
	J = Fn10115(m, 644544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+2368, b+80, 2397048, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = an
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn8863(m, b+2368, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = V
	i = aq
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	l = Fn10149(m, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(l) <= 1 {
		goto c
	}
	if uint32(l) < 2 {
		goto l
	}
	y = float64(0)
m:
	h = 2
	i = y
	goto d
f:
	x = float64(1)
	goto g
l:
	y = float64(1)
	goto m
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, i, d, e, B, f, h, C, j, k, l, D, E int32
	var F, n, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, o, p, g, q, r, S, T, s, U int64
	var V, t, W, X, Y, u, v, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am int64
	var an, ao, w, x, ap float64
	y = m.G0
	b = y - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto e
	}
	e = i
f:
	if e == 0 {
		f = i
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = B
g:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[62])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + C
	k = h & 65535
	l = k << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	ao = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ao
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	q = 4687650727034617856
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	r = 4687651276790431744
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn9876(m, b+304, b+208, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(s+-1) {
		goto i
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+304))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
j:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn10157(m, b+400, b+128, 368, 2965128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
k:
	m.G0 = b + 2464
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(an)
	goto f
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	Fn9162(m, b+320, b+224, 244760, 2964984)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
b:
	n = d + l1
	ap = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ap
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn10157(m, b+352, b+112, 376, 2965056)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn8763(m, b+256, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	v = 4687653750691594240
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9218(m, b+336, b+80, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
i:
	if s == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	F = Fn10003(m, b+144)
	a = m.M
	if F != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn6053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, j, C, k, l, D, E, g, n, c, F, G int32
	var o, H, I, p, d, q, J, K, L int32
	var f, r, N, s, O, P, Q, R, S, T, U, V, h, t, u, W int64
	var X, Y, Z, aa, v, w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an int64
	var ao, ap, x, y, aq, i, ar, as float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = e + l1
	ao = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn10157(m, b+288, b+192, 487464, 5886528)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != s {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.F64_ge(ap, float64(0))
	if k != 0 {
		goto c
	}
	if k != 0 {
		goto f
	}
	x = float64(0)
g:
	h = 2
	i = x
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	g = Fn10106(m, 0, 2)
	a = m.M
	n = 3
	Fn9120(m, b+256, n)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = e + base.I32_trunc_sat_f64_u(ar)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	G = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 862800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9394(m, b+2368, b+128, 2569344, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	p = 4
	Fn9120(m, b+240, p)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695658057902850048
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	if q != 0 {
		goto j
	}
	J = Fn10115(m, 862840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9394(m, b+2368, b+80, 2569416, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = an
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn8863(m, b+2368, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = V
	i = aq
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	l = Fn10149(m, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(l) <= 1 {
		goto c
	}
	if uint32(l) < 2 {
		goto l
	}
	y = float64(0)
m:
	h = 2
	i = y
	goto d
f:
	x = float64(1)
	goto g
l:
	y = float64(1)
	goto m
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
}
func Fn6099(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, f, e, q, g, r, s, t, u, h, v, j, w int32
	var x, y, z, A, B, C int32
	var c, D, E, F, G, H, I, J, K, k, L, N, O, P, Q, R int64
	var S, T, l, U, V, W, i, X, Y, Z, aa, ab, ac, ad, d, ae int64
	var af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap float64
	_ = A
	n = m.G0
	b = n - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + q
	ak = *(*float64)(unsafe.Add(a, uint32(g)+1592))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ak
	al = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = al
	Fn9120(m, b+512, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	F = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn9876(m, b+496, b+288, b+272, b+256, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = am
	k = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	L = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	Fn10157(m, b+464, b+224, 430584, 5434512)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	Fn10157(m, b+448, b+208, 430584, 5434584)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn9891(m, b+432, b+192, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+432))
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	Fn9120(m, b+432, 2)
	a = m.M
	ao = *(*float64)(unsafe.Add(a, uint32(b)+432))
	h = f + base.I32_trunc_sat_f64_u(ao)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = an
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 710544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(w)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn9394(m, b+384, b+160, 2469768, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn9876(m, b+416, b+128, b+112, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	ap = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ap
	z = *(*int32)(unsafe.Add(a, _consts[29]))
	A = Fn10113(m, z+7566, l1)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn6098(m, l0, b+64, B, b+48, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 2608
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(j)
	goto d
}
func Fn6121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, p, c, d, L, e, l, N, q, r, s, O, t int32
	var f, P, g, n, Q, u, v, w, R, S, T, x, h, U, i, o int32
	var V, y, z, A, W, X, Y int32
	var Z, aa, B, ab, ac, ad float64
	var ae, af, ag, ah, j, C, ai, aj, ak, al, D, E, k, F, G, am int64
	var an, ao, ap, aq, ar, as, at, au, H int64
	I = m.G0
	b = I - 2304
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto h
	}
	d = p
i:
	if d == 0 {
		e = p
		goto j
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = L
j:
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[66])))
	if int32(uint32(l)>>16) != e {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + N
	r = l & 65535
	s = r << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = af
	aa = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = aa
k:
	j = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	B = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if j != 1 {
		goto l
	}
	if base.F64_ne(B, float64(0)) != 0 {
		goto c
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
	d = base.I32_trunc_sat_f64_u(Z)
	goto i
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	Fn9162(m, b+2288, b+128, 441560, 3777216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
m:
	Fn10017(m, 42, 96824)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = 0
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto n
	}
	f = t
o:
	if f == 0 {
		g = t
		goto p
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = P
p:
	if g == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[67])))
	if int32(uint32(n)>>16) != g {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + Q
	v = n & 65535
	w = v << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aj
	ac = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ac
q:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	k = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9933(m, b+2288, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	x = 0
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto r
	}
	h = x
s:
	if h == 0 {
		i = x
		goto t
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
t:
	if i == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[68])))
	if int32(uint32(o)>>16) != i {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	y = c + V
	z = o & 65535
	A = z << 3
	*(*int64)(unsafe.Add(a, uint32(y+A+o&65528)+8)) = 0
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))) = uint8(W)
	goto b
l:
	if base.I32_wrap_i64(j) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto b
	}
	goto c
n:
	f = base.I32_trunc_sat_f64_u(ab)
	goto o
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn9162(m, b+2288, b+112, 441968, 3777288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(ad)
	goto s
g:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn9166(m, b+2288, b+16, 441560, b, 3777360, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, l, d, e, E, f, i, F, n, o, p, G, H int32
	var q, g, I, h, j, J, r, s, t, K, L, N, O, P, Q, R int32
	var k, S int32
	var c, T, U, V, W, u, v, X, Y, Z, aa, w, x, ab, ac, y int64
	var z, ad, ae, A, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq float64
	B = m.G0
	b = B - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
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
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[69])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + F
	o = i & 65535
	p = o << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	am = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = am
i:
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn10157(m, b+256, b+128, 263232, 3014808)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto j
	}
	g = q
k:
	if g == 0 {
		h = q
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = I
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[70])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + J
	s = j & 65535
	t = s << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	ao = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ao
m:
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn10157(m, b+224, b+96, 263232, 3014952)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if N != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	O = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ap))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(O)
	k = b + 208
e:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	aq = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_add(aq, float64(-1))
o:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9878(m, l0, b+16, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 2336
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(al)
	goto g
c:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn9162(m, b+176, b+144, 245536, 3014736)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(an)
	goto k
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	Fn9162(m, b+176, b+112, 245536, 3014880)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
n:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	Fn9872(m, b+208, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if base.I32_wrap_i64(y) != 4 {
		goto p
	}
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9070(m, b+192, 1, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	if y == 1 {
		k = b + 208
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn9067(m, b+176, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = b + 176
	goto e
}
func Fn6659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var r, f, P, g, k, Q, s, t, u, R, S, v, h, T, i, l int32
	var U, w, x, y, V, W int32
	var X, Y, Z, aa, ab, ac, z, A, ad, ae, af, ag, ah, ai, aj, ak int64
	var B, C, al, am, an, ao, ap, aq, D, E, F, G, ar, as, at, au int64
	var av, aw, ax, ay, az, aA float64
	H = m.G0
	b = H - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto g
	}
	d = n
h:
	if d == 0 {
		e = n
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
i:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[71])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	aw = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aw
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn9870(m, b+208, b+160, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto k
	}
	f = r
l:
	if f == 0 {
		g = r
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = P
m:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[72])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	ay = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
n:
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9881(m, b+208, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto o
	}
	h = v
p:
	if h == 0 {
		i = v
		goto q
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = T
q:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[73])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + U
	x = l & 65535
	y = x << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	aA = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aA
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = 4681560532128366592
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(av)
	goto h
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn9162(m, b+208, b+176, 295504, 3445008)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(ax)
	goto l
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn9162(m, b+208, b+112, 268064, 3445080)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(az)
	goto p
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9162(m, b+208, b+64, 245008, 3445152)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, e, x int32
	var y, z, A, B int32
	var c, f, C, D, E, F, G, H, d, I, g, h, J, K, L, N int64
	var O, P, Q, R, i, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var aj, ak float64
	j = m.G0
	a = j - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto c
	}
d:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	Fn10157(m, a+416, a+256, 96504, 4320888)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	Fn10157(m, a+400, a+240, 225600, 4320960)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	Fn10157(m, a+384, a+224, 475936, 4321032)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[74]))
	if q != 0 {
		goto e
	}
	r = Fn10115(m, 479128)
	b = m.M
	d = 72
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(r)
	s = Fn10115(m, 479176)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = I
	Fn9552(m, a+288, a+208)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 4684437129424535552
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	Fn9136(m, a+288, a+192, a+176, a+160, 0)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn9552(m, a+288, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, _consts[74])) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, _consts[75])) = R
e:
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	e = w + l1
	ak = *(*float64)(unsafe.Add(b, uint32(e)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = ak
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	Fn10157(m, a+336, a+128, 125840, 4321104)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	Fn10157(m, a+320, a+112, 220888, 4321176)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	Fn10157(m, a+304, a+96, 317152, 4321248)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[74]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2480
		return
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, e, x int32
	var y, z, A, B int32
	var c, f, C, D, E, F, G, H, d, I, g, h, J, K, L, N int64
	var O, P, Q, R, i, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var aj, ak float64
	j = m.G0
	a = j - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto c
	}
d:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	Fn10157(m, a+416, a+256, 96504, 4320024)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	Fn10157(m, a+400, a+240, 225600, 4320096)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	Fn10157(m, a+384, a+224, 475936, 4320168)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[76]))
	if q != 0 {
		goto e
	}
	r = Fn10115(m, 478752)
	b = m.M
	d = 72
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(r)
	s = Fn10115(m, 478800)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = I
	Fn9552(m, a+288, a+208)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 4684437129424535552
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	Fn9136(m, a+288, a+192, a+176, a+160, 0)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn9552(m, a+288, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, _consts[76])) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, _consts[77])) = R
e:
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	e = w + l1
	ak = *(*float64)(unsafe.Add(b, uint32(e)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = ak
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	Fn10157(m, a+336, a+128, 125840, 4320240)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	Fn10157(m, a+320, a+112, 220888, 4320312)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	Fn10157(m, a+304, a+96, 317152, 4320384)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2480
		return
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, j, e, d, f, C, k, D, E, F, G, c, H int32
	var l, I, n, o, J, K, L, N, O, P, Q, R int32
	var p, q, S, T, U, r, s, V, W, X, Y, t, Z, g, aa, ab int64
	var ac, ad, u, h, ae, v, w, i, af, x, ag, ah, ai, aj, y int64
	var ak, al, am, an, ao float64
	z = m.G0
	b = z - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	j = 2
	e = Fn10114(m, l1, j)
	a = m.M
	Fn9120(m, b+320, j)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = d + base.I32_trunc_sat_f64_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	if k != 0 {
		goto c
	}
	D = Fn10115(m, 211704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(D)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn9394(m, b+336, b+192, 2189472, b+176)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn9304(m, b+336, b+160, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	if base.I32_wrap_i64(t) == 0 {
		goto e
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	Fn9166(m, b+256, b+112, 6328, b+96, 2925096, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	c = d + e
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	l = d + H
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	al = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn9881(m, b+256, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = am
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(n)
	o = d + n
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+560)))
	an = *(*float64)(unsafe.Add(a, uint32(o)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn9881(m, b+256, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+256))
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ao
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[29]))
	N = Fn10113(m, L+1146, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(N)
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O == K {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9166(m, b+336, b+16, 6328, b, 2925744, 1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2400
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, v, g, h, l, N, n, o, w, p, c, x, O int32
	var P, y, Q, R, S, T, U, z, V, j, W, X, Y int32
	var f, Z, aa, ab, ac, d, ad, q, A, ae, af, r, ag, ah, s, e int64
	var B, C, ai, aj, i, D, ak, al, am, an, ao, E int64
	var F, ap, aq, G, ar, t, u, H, I, k, as float64
	J = m.G0
	b = J - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+240)) < 131073 {
		goto g
	}
	Fn8678(m, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	F = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(l)
	if l == 72 {
		n = v
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	Fn9115(m, b+208, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn10116(m, b+96)
	a = m.M
	ap = *(*float64)(unsafe.Add(a, uint32(b)+208))
	n = base.I32_trunc_sat_f64_u(ap)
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
	d = *(*int64)(unsafe.Add(a, uint32(g+P+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto l
	}
	t = base.F64_reinterpret_i64(d)
	r = 1
h:
	j = c + 1
	k = t
	i = r
d:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	as = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn7121(m, b+160, W, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		c = j
		goto j
	}
a:
	return
c:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if am != 0 {
		goto m
	}
	if n == 0 {
		goto n
	}
m:
	Fn10117(m)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn9116(m, b+160, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
n:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2288
	return
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn9207(m, b+160, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	u = *(*float64)(unsafe.Add(a, uint32(b)+160))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(S) < 3 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(T) <= 2 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+U)+16))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(C+-1) {
		goto p
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+128))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		j = c
		k = u
		i = s
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(w)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn9424(m, b+160, b+32, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = ar
	r = af
	goto h
l:
	if d&4398046511104 == 0 {
		goto q
	}
	y = b + 160
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+160))
	G = aq
	q = ad
r:
	if base.I32_wrap_i64(q) != 0 {
		t = G
		r = q
		goto h
	}
	goto b
q:
	G = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	q = int64(uint64(d)>>43) & 255
	goto r
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	goto f
o:
	if e&4398046511104 != 0 {
		z = b + 128
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
p:
	if C == 0 {
		j = c
		k = u
		i = s
		goto d
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	V = Fn10003(m, b+64)
	a = m.M
	if V != 0 {
		goto c
	}
	j = c
	k = u
	i = s
	goto d
}
func Fn7274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, h, f, i, g, e, j, x, y, z, A, d int32
	var B, C, D, E, F, G, H, I, J, K, L, k, N int32
	var c, O, P, l, Q, R, S, n, o, T, U, V, W, X, Y, Z int64
	var aa, p, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak, r, al, am int64
	var an, ao, ap, s int64
	var aq float64
	t = m.G0
	b = t - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	w = 0
	h = 1
	f = Fn10114(m, w, h)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	i = 2
	Fn9120(m, b+320, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+320))
	e = g + base.I32_trunc_sat_f64_u(aq)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	if j != 0 {
		goto c
	}
	x = Fn10115(m, 585312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(x)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	Fn9394(m, b+224, b+192, 2342616, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn9304(m, b+224, b+160, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[29]))
	B = Fn10113(m, d+5054, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto d
e:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn9166(m, b+336, b+112, 585336, b+96, 4501896, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn10113(m, d+5055, 0)
	a = m.M
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn9166(m, b+224, b+80, 585392, b+64, 4502616, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	H = Fn10113(m, d+5056, 0)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(H)
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9166(m, b+224, b+48, 585416, b+32, 4503048, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	J = Fn10113(m, d+5057, f)
	a = m.M
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(J)
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9166(m, b+224, b+16, 585440, b, 4503480, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	L = Fn10113(m, d+5052, 0)
	a = m.M
	k = g + f
	N = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_convert_i32_u(L)
	Fn10056(m, f)
	a = m.M
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2400
	return
}
func Fn7496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, j, d, e, f, D, k, E, F, G, H, l, I int32
	var J, K, L, N, c, n, o, O, p, q, P, Q int32
	var g, R, S, r, T, U, V, s, t, W, X, Y, Z, aa, ab, ac int64
	var ad, u, ae, af, ag, v, h, ah, w, x, i, ai, y, z int64
	var aj, ak, al, am, an float64
	A = m.G0
	b = A - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	j = 2
	d = Fn10114(m, l1, j)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	Fn9120(m, b+320, j)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = e + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(D)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	if k != 0 {
		goto c
	}
	E = Fn10115(m, 474240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	Fn9394(m, b+256, b+192, 2290992, b+176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn9304(m, b+256, b+160, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	I = Fn10113(m, l+3962, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(I)
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J == H {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9166(m, b+336, b+112, 474264, b+96, 4300224, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn10113(m, l+3964, d)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(L)
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn9166(m, b+256, b+80, 474344, b+64, 4300440, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	c = e + d
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(n)
	o = e + n
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2752)))
	ak = *(*float64)(unsafe.Add(a, uint32(o)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9881(m, b+256, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+256))
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = al
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(p)
	q = e + p
	x = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2784)))
	am = *(*float64)(unsafe.Add(a, uint32(q)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn9881(m, b+256, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = an
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2400
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, i, c, d, x, e, f, y, j, k, l, z, A int32
	var B, C, D, E, F, G, H, I, J int32
	var n, K, L, N, O, P, Q, g, h, R, S, T, U, o, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, p, q, ap, aq, ar, as, r int64
	var at, au, s, t float64
	u = m.G0
	b = u - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto f
	}
	d = i
g:
	if d == 0 {
		e = i
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
h:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[81])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + y
	k = f & 65535
	l = k << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	au = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = au
i:
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn9870(m, b+320, b+224, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(o+-1) {
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+320))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto b
	}
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2384
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(at)
	goto g
e:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn9162(m, b+256, b+240, 433120, 3738336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
k:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn10157(m, b+304, b+160, 268120, 3738408)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn10157(m, b+272, b+144, 430632, 3738480)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9870(m, b+256, b+128, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if F == 0 {
		goto k
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	Fn9166(m, b+256, b+80, 268120, b+64, 3738552, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn10157(m, b+256, b+48, 430656, 3738624)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9873(m, b+256, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
j:
	if o == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	B = Fn10003(m, b+176)
	a = m.M
	if B == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn7962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, o, c, d, N, e, j, O, p, q, r, P int32
	var Q, R, S, s, f, g, T, h, k, U, t, u, v, V, W, X int32
	var l int32
	var w, Y, Z, aa, ab, ac, ad, x, y, ae, af, z, ag, ah, ai, aj int64
	var ak, al, am, an, A, B, ao, ap, C, aq, ar int64
	var D, E, as, at, n, F, au, av, G, H, i float64
	I = m.G0
	b = I - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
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
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(w+-1) {
		goto j
	}
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	s = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto k
	}
	g = s
l:
	if g == 0 {
		h = s
		goto m
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = T
m:
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[82])))
	if int32(uint32(k)>>16) != h {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	t = f + U
	u = k & 65535
	v = u << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	av = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = av
n:
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9881(m, b+160, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(C+-1) {
		goto o
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+160))
	H = float64(0)
	l = base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1
h:
	i = base.F64_convert_i32_u(l)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2272
	return
a:
	return
e:
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa == 7 {
		goto p
	}
	d = o
q:
	if d == 0 {
		e = o
		goto r
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = N
r:
	if e == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[83])))
	if int32(uint32(j)>>16) != e {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + O
	q = j & 65535
	r = q << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	at = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = at
s:
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn9881(m, b+176, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(z+-1) {
		goto t
	}
	n = float64(0)
	F = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_gt(F, n)|base.F64_lt(F, n) != 1 {
		goto c
	}
	i = n
	goto b
j:
	if w == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	L = Fn10003(m, b+144)
	a = m.M
	if L == 0 {
		goto f
	}
	goto e
p:
	d = base.I32_trunc_sat_f64_u(as)
	goto q
i:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn9162(m, b+192, b+128, 268008, 3552000)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto s
c:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	Fn9907(m, b+192, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = float64(1)
	goto b
t:
	if z == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	R = Fn10003(m, b+80)
	a = m.M
	if R != 0 {
		i = float64(0)
		goto b
	}
	goto c
k:
	g = base.I32_trunc_sat_f64_u(au)
	goto l
g:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn9162(m, b+192, b+48, 268040, 3552072)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
o:
	if base.B2i32(C == 0) != 0 {
		l = 1
		goto h
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	X = Fn10003(m, b)
	a = m.M
	l = base.B2i32(X == 0)
	goto h
}
func Fn8756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, S, t, u, T, U, V, v, W, X, w, Y, Z, aa, x int64
	var g, j, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, k, y int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, b, h, l, aA, n, aB, aC, aD, aE, aF, aG, aH, z, A, B int32
	var C, D, E, i, F, G, o, aI, aJ, H, d, aK, c, I, p, aL int32
	var aM, aN, aO, J int32
	var aP, aQ, aR, aS, aT, aU, e, K, q, L, f, N, O, P, Q, aV float64
	var aW, R, aX float64
	r = 0
	az = m.G0
	b = az - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = h + base.I32_trunc_sat_f64_u(aP)
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aA + -1
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(h+aC)+4))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(s) != 4 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(n)
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	u = t & 4294967295
	if u == 4 {
		v = u
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn9067(m, b+160, b+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	v = V
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn9067(m, b+192, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	if base.I32_wrap_i64(w) != 4 {
		goto f
	}
	if v != 4 {
		goto f
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+160))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Fn9010(m, b+192, 6, aQ, aR)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = aS
m:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto g
	}
	D = base.I32_trunc_sat_f64_s(f)
n:
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = base.I32_wrap_i64(x)
	i = D
o:
	F = *(*int32)(unsafe.Add(a, uint32(h+aB+i<<2)))
	switch F + 1 {
	case 0:
		goto p
	case 1:
		J = -1
		goto h
	default:
	}
	g = *(*int64)(unsafe.Add(a, uint32(h+aD+F<<3+-8)))
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
i:
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	O = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if j != 1 {
		goto r
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(O, N) != 0 {
		goto d
	}
c:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	H = b + 192
	d = b + 16
	aK = m.G0
	c = aK - 112
	m.G0 = c
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if y != 1 {
		goto s
	}
	if k != 1 {
		goto a
	}
	if base.F64_ne(P, Q) != 0 {
		goto a
	}
e:
	R = float64(1)
t:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(H))) = R
	m.G0 = c + 112
	aX = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(aX, float64(0)) != 0 {
		goto d
	}
p:
	i = (i + 1) & n
	goto o
h:
	m.G0 = b + 208
	return J
d:
	J = i
	goto h
f:
	Fn10017(m, 42, 6552)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if s != 1 {
		goto u
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = aT
v:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	f = base.F64_convert_i32_s(A & n)
	goto m
b:
	return 0
u:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn9067(m, b+192, b+128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+192))
	e = aU
	goto v
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		z = 0
		goto y
	}
	K = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), K)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto z
	}
	L = q
A:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
y:
	A = z
	goto x
z:
	L = base.F64_add(q, K)
	goto A
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto B
	}
	B = 2147483647
C:
	if base.F64_ne(f, f) != 0 {
		goto D
	}
	C = B
E:
	D = C
	goto n
B:
	B = -2147483648
	goto C
D:
	C = 0
	goto E
q:
	if g&4398046511104 != 0 {
		G = b + 192
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
r:
	o = base.I32_wrap_i64(j)
	if o&-129 != 67 {
		goto F
	}
	if E&-129 == 67 {
		goto G
	}
F:
	if o != E {
		goto c
	}
	if o != 4 {
		goto H
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	aI = Fn10146(m, b+80, b+64)
	a = m.M
	if aI == 0 {
		goto d
	}
	goto c
H:
	if base.I32_trunc_sat_f64_u(O) == base.I32_trunc_sat_f64_u(N) {
		goto d
	}
	goto c
G:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	aJ = Fn10130(m, b+48, b+32)
	a = m.M
	if aJ == 0 {
		goto c
	}
	goto d
a:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 1 {
		goto j
	}
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	Fn8715(m, c+96, c+16)
	a = m.M
	aV = *(*float64)(unsafe.Add(a, uint32(c)+96))
	if base.F64_eq(aV, float64(0)) != 0 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay
	Fn8715(m, c+96, c)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(c)+96))
	if base.F64_ne(aW, float64(0)) != 0 {
		goto e
	}
j:
	R = float64(0)
	goto t
s:
	I = base.I32_wrap_i64(k)
	p = base.I32_wrap_i64(y)
	if p&-129 != 67 {
		goto I
	}
	if I&-129 == 67 {
		goto J
	}
I:
	if p != I {
		goto a
	}
	if p != 4 {
		goto K
	}
	an = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aq
	aL = Fn10146(m, c+80, c+64)
	a = m.M
	if aL == 0 {
		goto e
	}
	goto a
J:
	ar = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = au
	aM = Fn10130(m, c+48, c+32)
	a = m.M
	if aM != 0 {
		goto e
	}
	goto a
K:
	if base.I32_trunc_sat_f64_u(P) == base.I32_trunc_sat_f64_u(Q) {
		goto e
	}
	goto a
	goto a
}
func Fn8938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, g, k, l, n, Q, R, S, T, o, p, d, q, U, r int32
	var V, W, X, s, Y, Z, t, u, v, w, x, aa, y int32
	var z, A, B, ab, ac, ad, ae, af, ag, ah, ai, C, D, E, h, aj int64
	var ak, al, am, an, ao, F, ap, f, aq, e, ar, as, G, H, I int64
	var at, au, c, J, K, L, N, O, i, j float64
	_, _ = Y, Z
	P = m.G0
	b = P - 208
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z&4294967167 == 67 {
		goto l
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
a:
	m.G0 = b + 208
	return
l:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = g + base.I32_trunc_sat_f64_u(at)
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	n = base.I32_wrap_i64(z) & 255
	if n == 67 {
		goto m
	}
	if n != 195 {
		goto n
	}
	if l < 1 {
		goto o
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	c = base.F64_convert_i32_u(Q)
p:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	d = base.I32_trunc_sat_f64_s(c)
q:
	if 4294967285 < uint32(d+-58) {
		goto c
	}
	if d == 45 {
		goto c
	}
	if d == 73 {
		goto c
	}
	if d == 78 {
		goto c
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto a
f:
	au = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = au
	goto p
m:
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	Fn8877(m, b+192, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	goto f
n:
	Fn10017(m, 42, 408)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	Fn8876(m, b+192, b+112, b+96)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto f
	}
d:
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto r
	}
	o = 2147483647
s:
	if base.F64_ne(c, c) != 0 {
		goto t
	}
	p = o
u:
	d = p
	goto q
r:
	o = -2147483648
	goto s
t:
	p = 0
	goto u
c:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = 4647151865492930560
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	q = Fn10151(m, b+80, b+64)
	a = m.M
	if q != 2 {
		r = q
		goto v
	}
	if base.B2i32(h != 2)&base.B2i32(h != 1) != 0 {
		goto g
	}
	if h == 2 {
		goto w
	}
	K = J
x:
	if base.F64_ne(K, float64(0)) != 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+480))
	r = base.B2i32(U == 0)
v:
	if r != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 1 {
		goto y
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
z:
	L = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn9072(m, b+160, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	e = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	O = *(*float64)(unsafe.Add(a, uint32(b)+160))
	s = Fn10151(m, b+16, b)
	a = m.M
	if s != 2 {
		y = s
		goto h
	}
	Y = base.B2i32(base.I32_wrap_i64(f) == 2)
	if base.I32_wrap_i64(f) == 2 {
		goto A
	}
	i = N
B:
	Z = base.B2i32(base.I32_wrap_i64(e) == 2)
	if base.I32_wrap_i64(e) == 2 {
		goto C
	}
	j = O
D:
	if base.I32_wrap_i64(f) == 2 {
		goto E
	}
	G = f
F:
	t = base.I32_wrap_i64(G)
	if base.I32_wrap_i64(e) == 2 {
		goto G
	}
	H = e
H:
	u = base.I32_wrap_i64(H)
	if u&-129 != 67 {
		goto i
	}
	if t != 1 {
		goto i
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto b
	}
	v = base.I32_trunc_sat_f64_u(j)
	if v != 0 {
		x = v
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = L
	goto a
w:
	K = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(J))
	goto x
y:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn9062(m, b+192, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto z
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto a
h:
	if y == 0 {
		goto b
	}
	goto k
A:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(N))
	goto B
C:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(O))
	goto D
E:
	G = 1
	goto F
j:
	aa = *(*int32)(unsafe.Add(a, uint32(g+x)))
	y = base.B2i32(aa == 0)
	goto h
i:
	if u != 1 {
		goto b
	}
	if t&-129 != 67 {
		goto b
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto b
	}
	w = base.I32_trunc_sat_f64_u(i)
	if w == 0 {
		goto k
	}
	x = w
	goto j
G:
	H = 1
	goto H
}
func Fn9346(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[84]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[84])) = 1
	e = 4680766684733112320
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn9295(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4680780428628459520
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn9341(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	o = Fn9347(m)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn9136(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 87752
a:
	return 0
}
func Fn9366(m *base.Module) int32 {
	b := m.M
	var F, a, e, G, H, I, c, d, f, g, h, J, K, L, N, O int32
	var P, Q, R, S, T, i int32
	var j, k, l, n, o, U, p, q, r, s, V, W, t, u, v, w int64
	var X, Y, x, y, z, A, Z, aa, B, C, ab, ac, ad, ae, D, E int64
	var af, ag, ah, ai int64
	_ = P
	F = m.G0
	a = F - 496
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[87]))
	if e != 0 {
		i = e
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	I = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	c = Fn10049(m, I, 7)
	b = m.M
	d = H + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977169408
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[87])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(c)
	j = 4677731482884636672
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = j
	k = 4681221332791197696
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = o
	U = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	Fn9338(m, a+432, a+272, a+256, a+240, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 4679386797640253440
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = q
	r = 4681220233279569920
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = s
	V = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = W
	Fn9338(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 4679387897151881216
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = u
	v = 4681220783035383808
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	X = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Y
	Fn9338(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	z = 4681221882547011584
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	Z = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aa
	Fn9338(m, a+432, a+128, a+112, a+96, 10)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = 4635329916471083008
	O = *(*int32)(unsafe.Add(b, _consts[89]))
	if O != 0 {
		goto e
	}
	P = Fn9365(m)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = B
	C = 4680772182291251200
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	ab = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn9338(m, a+432, a+80, a+64, a+48, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = 4676873863814971392
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = E
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	af = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	Fn9338(m, a+432, a+32, a+16, a, 2)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, _consts[87]))
	i = T
b:
	m.G0 = a + 496
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9393(m *base.Module) int32 {
	b := m.M
	var F, a, e, G, H, I, c, d, f, g, h, J, K, L, N, O int32
	var P, Q, R, S, T, i int32
	var j, k, l, n, o, U, p, q, r, s, V, W, t, u, v, w int64
	var X, Y, x, y, z, A, Z, aa, B, C, ab, ac, ad, ae, D, E int64
	var af, ag, ah, ai int64
	_ = P
	F = m.G0
	a = F - 496
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[92]))
	if e != 0 {
		i = e
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	I = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	c = Fn10049(m, I, 7)
	b = m.M
	d = H + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977169408
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[92])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(c)
	j = 4678206471907835904
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = j
	k = 4681306544942350336
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = o
	U = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	Fn9338(m, a+432, a+272, a+256, a+240, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = q
	r = 4681305445430722560
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = s
	V = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = W
	Fn9338(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 4679383499105370112
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = u
	v = 4681305995186536448
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	X = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Y
	Fn9338(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	z = 4681307094698164224
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	Z = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aa
	Fn9338(m, a+432, a+128, a+112, a+96, 10)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = 4635329916471083008
	O = *(*int32)(unsafe.Add(b, _consts[93]))
	if O != 0 {
		goto e
	}
	P = Fn9392(m)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = B
	C = 4680779878872645632
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	ab = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn9338(m, a+432, a+80, a+64, a+48, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = 4676869465768460288
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = E
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	af = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	Fn9338(m, a+432, a+32, a+16, a, 2)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, _consts[92]))
	i = T
b:
	m.G0 = a + 496
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, n, g, j int32
	var H, I, u, p, J, K, L, N, O, P int64
	var q, c, v, w, x, y, r, k, z, A, o, d, B, C, D, E float64
	var s, l, h, e, f, i, Q, R, S, T, U, V, W, X, Y, Z float64
	var aa, ab, ac, ad, ae, af, t, ag, F float64
	G = m.G0
	b = G - 112
	m.G0 = b
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	n = b + 96
	u = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(n))) = u
	q = *(*float64)(unsafe.Add(a, uint32(b+48)))
	c = base.F64_add(base.F64_floor(base.F64_div(q, float64(3.1556952e+10))), float64(1970))
	v = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(c, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(c, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(c, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(c, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(v, q) == 0 {
		goto h
	}
	k = base.F64_add(c, float64(-1))
c:
	z = float64(400)
	if base.F64_eq(base.F64_sub(k, base.F64_mul(base.F64_floor(base.F64_div(k, z)), z)), float64(0)) != 0 {
		goto i
	}
	A = float64(100)
	if base.F64_eq(base.F64_sub(k, base.F64_mul(base.F64_floor(base.F64_div(k, A)), A)), float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_add(k, base.F64_mul(base.F64_floor(base.F64_mul(k, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto d
	}
i:
	*(*int64)(unsafe.Add(a, uint32(n))) = 4607182418800017408
d:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.F64_add(base.F64_floor(base.F64_div(o, float64(3.1556952e+10))), float64(1970))
	B = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(B, o) == 0 {
		goto j
	}
	l = base.F64_add(d, float64(-1))
e:
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	e = base.F64_sub(base.F64_floor(base.F64_div(o, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(l, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(l, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(l, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(l, float64(-1901)), float64(100))))))
	if base.F64_lt(e, float64(31)) != 0 {
		f = float64(0)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(59))) == 0 {
		goto k
	}
	f = float64(1)
a:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = f
	if base.F64_ne(f, float64(0)) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(e, float64(1))
m:
	m.G0 = b + 112
	return
h:
	w = float64(366)
	x = float64(400)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, x)), x)), float64(0)) != 0 {
		r = w
		goto f
	}
	y = float64(100)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, y)), y)), float64(0)) != 0 {
		goto n
	}
	if base.F64_eq(base.F64_add(c, base.F64_mul(base.F64_floor(base.F64_mul(c, float64(0.25))), float64(-4))), float64(0)) != 0 {
		r = w
		goto f
	}
n:
	r = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(r, float64(8.64e+07)), v), q) == 0 {
		k = c
		goto c
	}
	k = base.F64_add(c, float64(1))
	goto c
j:
	C = float64(366)
	D = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, D)), D)), float64(0)) != 0 {
		s = C
		goto g
	}
	E = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, E)), E)), float64(0)) != 0 {
		goto o
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		s = C
		goto g
	}
o:
	s = float64(365)
g:
	if base.F64_le(base.F64_add(base.F64_mul(s, float64(8.64e+07)), B), o) == 0 {
		l = d
		goto e
	}
	l = base.F64_add(d, float64(1))
	goto e
k:
	if base.F64_lt(e, base.F64_add(h, float64(90))) != 0 {
		f = float64(2)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(120))) != 0 {
		f = float64(3)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(151))) != 0 {
		f = float64(4)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(181))) != 0 {
		f = float64(5)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(212))) != 0 {
		f = float64(6)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(243))) != 0 {
		f = float64(7)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(273))) != 0 {
		f = float64(8)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(304))) != 0 {
		f = float64(9)
		goto a
	}
	if base.F64_lt(e, base.F64_add(h, float64(334))) != 0 {
		f = float64(10)
		goto a
	}
	f = float64(11)
	goto a
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	g = b + 32
	j = b + 16
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(i, float64(0)) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	Q = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(Q, float64(1))
b:
	goto m
p:
	if base.F64_ne(i, float64(1)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		R = *(*float64)(unsafe.Add(a, uint32(g)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(R, float64(-30))
		goto b
	}
	if base.F64_ne(i, float64(2)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		S = *(*float64)(unsafe.Add(a, uint32(g)))
		T = *(*float64)(unsafe.Add(a, uint32(j)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(S, float64(-58)), T)
		goto b
	}
	if base.F64_ne(i, float64(3)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		U = *(*float64)(unsafe.Add(a, uint32(g)))
		V = *(*float64)(unsafe.Add(a, uint32(j)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(U, float64(-89)), V)
		goto b
	}
	if base.F64_ne(i, float64(4)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		W = *(*float64)(unsafe.Add(a, uint32(g)))
		X = *(*float64)(unsafe.Add(a, uint32(j)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(W, float64(-119)), X)
		goto b
	}
	if base.F64_ne(i, float64(5)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		Y = *(*float64)(unsafe.Add(a, uint32(g)))
		Z = *(*float64)(unsafe.Add(a, uint32(j)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(Y, float64(-150)), Z)
		goto b
	}
	if base.F64_ne(i, float64(6)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		aa = *(*float64)(unsafe.Add(a, uint32(g)))
		ab = *(*float64)(unsafe.Add(a, uint32(j)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(aa, float64(-180)), ab)
		goto b
	}
	if base.F64_ne(i, float64(7)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		ac = *(*float64)(unsafe.Add(a, uint32(g)))
		ad = *(*float64)(unsafe.Add(a, uint32(j)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(ac, float64(-211)), ad)
		goto b
	}
	if base.F64_ne(i, float64(8)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		ae = *(*float64)(unsafe.Add(a, uint32(g)))
		af = *(*float64)(unsafe.Add(a, uint32(j)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(ae, float64(-242)), af)
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_ne(i, float64(9)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		ag = *(*float64)(unsafe.Add(a, uint32(g)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(ag, float64(-272)), t)
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_ne(i, float64(10)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(F, float64(-303)), t)
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(F, float64(-333)), t)
	goto b
}
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, j, k, v, w, d, e, x, y, l, z, A, B int32
	var C, f, g, n, D, o, E, F, h, i, G, H, I int32
	var c, J, K, p, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, q, Z, aa, ab, ac, ad, ae, af, r, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq int64
	var ar float64
	s = m.G0
	b = s - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 195 {
		goto e
	}
	if j == 72 {
		goto f
	}
	if j != 67 {
		goto g
	}
	k = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	d = Fn10049(m, w, 72)
	a = m.M
	e = v + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn10109(m, d, k, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(d)
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn9287(m, l0, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 2416
	return
a:
	return
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn10157(m, b+320, b+48, 1236528, 6359072)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	o = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	h = Fn10049(m, F, 72)
	a = m.M
	i = E + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	Fn10109(m, h, o, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(h)
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	Fn9232(m, l0, b+240, b+224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(ar))+12))
	if z == y {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn10157(m, b+336, b+208, 1236528, 6352880)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn9870(m, b+352, b+192, b+176, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	f = Fn10049(m, C, 72)
	a = m.M
	g = l + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn10109(m, f, n, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(f)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn9289(m, b+352, b+128, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, T, b, w, o, e, p, x, U, V, W, c, y, X, h, Y int32
	var z, Z, A, B, aa, ab, d, q, ac, C, i, ad, D, ae, E, F int32
	var af, ag, G, ah, ai, j, aj, ak, H, r, s, k, I, al, am, J int32
	var an, K, L, l, g, f, N, ao, ap, aq, ar, as, O, P, t, Q int32
	var R, at, u, au, av, aw, ax, v int32
	var ay, az float64
	var aA, aB, aC, aD, aE, aF, S, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP int64
	_, _, _ = ai, ak, al
	n = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	w = -1
	o = n
	e = n
	p = n
	x = n
l:
	if w == 1 {
		l = o
		g = e
		f = p
		N = x
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 4294967293 < uint32(U+-40) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	Fn10017(m, 42, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 64
	return v
c:
	goto n
a:
	as = int32(m.ExcTag)
	aP = int64(m.ExcVals[0])
	m.ExcPending = 0
	if as == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return 0
f:
	if N != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	ao = Fn10169(m, f, b, base.B2i32(l == 1))
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = g
	v = ao
	goto c
m:
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = W + base.I32_trunc_sat_f64_u(ay)
	if l2 != 2 {
		d = l2
		goto g
	}
	y = 2
	X = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if X != y {
		d = y
		goto g
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aB
	h = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if h == 0 {
		goto d
	}
	Y = 0
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	if z == Y {
		goto d
	}
	if uint32(h) < uint32(z) {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, _consts[96]))
	A = int32(uint32(h) >> 5)
	B = Z + A&134217472 + A&224
	aC = *(*int64)(unsafe.Add(a, uint32(B)))
	aD = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aD^-1) == 0 {
		goto d
	}
r:
	aa = *(*int32)(unsafe.Add(a, _consts[97]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(h)>>9)))) = uint8(ab)
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 38
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	d = 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if q != 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	Fn10017(m, 42, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
s:
	if d == 0 {
		goto t
	}
	if q == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	if d != 2 {
		goto i
	}
	C = c + 48
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(C))) = aF
u:
	i = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if i == 0 {
		goto e
	}
	ad = 0
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	if D == ad {
		goto e
	}
	if uint32(i) < uint32(D) {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, _consts[96]))
	E = int32(uint32(i) >> 5)
	F = ae + E&134217472 + E&224
	aG = *(*int64)(unsafe.Add(a, uint32(F)))
	aH = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(aH^-1) == 0 {
		goto e
	}
v:
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(i)>>9)))) = uint8(ag)
e:
	G = 1
	if d != G {
		v = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn10015(m, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
h:
	ai = 0
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = j + 1
	aj = *(*int32)(unsafe.Add(a, _consts[98]))
	if j < aj {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ak = 0
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	if H <= r {
		I = r
		goto w
	}
	s = r
x:
	if s != 0 {
		goto y
	}
	k = 8
z:
	if k < H {
		s = k
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = k
	I = k
w:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[99]))
	J = Fn8674(m, am, I*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[99])) = J
	if J != 0 {
		goto j
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = S
	goto u
t:
	if q != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	goto i
j:
	an = *(*int32)(unsafe.Add(a, _consts[99]))
	K = an + j*164
	L = b + 48
	if L == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	l = d
	g = j
	f = c
	N = 0
	goto f
y:
	k = s << 1
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[94])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	Fn10167(m, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = 3
	aM = *(*int64)(unsafe.Add(a, _consts[100]))
	if aM != 38 {
		goto B
	}
	aq = 0
	az = *(*float64)(unsafe.Add(a, _consts[101]))
	if base.I32_trunc_sat_f64_u(az) == aq {
		v = 1
		goto c
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aN = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	Fn10015(m, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
o:
	O = int32(aP)
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = b + 48
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if R == 0 {
		goto k
	}
	if Q == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at == Q {
		goto C
	}
	u = 0
D:
	if u != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+60))
		av = *(*int32)(unsafe.Add(a, uint32(b)+56))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
		w = u
		o = av
		e = aw
		p = au
		x = P
		goto l
	}
	Fn66(m, t, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	u = R
	goto D
}
func Fn10094(m *base.Module) {
	a := m.M
	var a3, b, X, A, B, a4, c, a5, Y, a6, o, p, q, h, C, Z int32
	var a7, D, aa, ab, E, r, a8, F, s, ac, a9, G, ad, ae, H, t int32
	var ba, I, u, J, af, ag, K, ah, ai, aj, bb, bc, bd, L, d, ak int32
	var N, al, am, v, an, O, P, Q, e, ao, ap, aq, ar, as, at, be int32
	var bf, au, av, aw, bg, ax, ay, az, bh, bi, aA, bj, l, aB, aC, bk int32
	var aD, n, R, aE, S, T, U, aF, aG, aH, aI, aJ, bl, w, bm, bn int32
	var aK, aL, aM, i, aN, aO, aP, aQ, aR, bo, x, bp, bq, aS, aT, aU int32
	var j, br, bs, bt, bu, aV, aW, aX, aY, bv, y, aZ int32
	var bw, f, bx, by, g, bz, bA, bB, bC, k, bD, bE, bF, bG int64
	var z, a0, bH, V, a1, W, a2 float64
	_, _, _ = a8, ba, br
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, _consts[102]))
	if X < 1 {
		goto n
	}
	A = X
	B = 0
o:
	a4 = *(*int32)(unsafe.Add(a, _consts[103]))
	c = *(*int32)(unsafe.Add(a, uint32(a4+B<<2)))
	if c < 1 {
		y = A
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[96]))
	Y = int32(uint32(c) >> 5)
	bw = *(*int64)(unsafe.Add(a, uint32(a5+Y&67108608+Y&224)))
	if int64(uint64(bw)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		y = A
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	o = a6 + c
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C != 0 {
		goto p
	}
	Z = 0
	F = Z
	s = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = F
	if h != 0 {
		goto q
	}
	ac = 0
	I = ac
	u = ac
h:
	*(*int32)(unsafe.Add(a, uint32(b+104))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(J) < uint32(af) {
		goto r
	}
	ag = af
s:
	K = 0
	ah = *(*int32)(unsafe.Add(a, _consts[104]))
	ai = base.B2i32(p != K) & base.B2i32(q != K) & base.B2i32(ah == K)
	if ai != 1 {
		L = ah
		goto t
	}
	aj = q << 2
	if aj == 0 {
		goto u
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bc+p, bb, aj)
u:
	bd = *(*int32)(unsafe.Add(a, _consts[104]))
	L = bd
t:
	if h != 0 {
		goto v
	}
	d = J
w:
	ak = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if L == ak {
		v = ak
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(N+c)+20))
	if uint32(al) < uint32(d) {
		goto y
	}
	am = d
z:
	v = am
x:
	if uint32(d) <= uint32(v) {
		aD = L
		n = N
		goto A
	}
	an = v << 3
	O = s + an
	P = v
	Q = u + an
	e = N
B:
	ao = e + O
	f = *(*int64)(unsafe.Add(a, uint32(ao)))
	if f == -1 {
		l = e
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
i:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	aq = b + 40
	z = *(*float64)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar != 4 {
		a0 = z
		goto D
	}
	if base.F64_lt(z, float64(2.251799813685248e+15)) != 0 {
		goto j
	}
	a0 = base.F64_add(z, float64(-2.251799813685248e+15))
D:
	as = 1
	at = base.I32_trunc_sat_f64_s(a0)
	if at < as {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(at) < uint32(be) {
		au = as
		goto E
	}
j:
	bf = Fn10066(m, z, ar)
	a = m.M
	au = bf
E:
	if au == 0 {
		goto F
	}
	if ai == 0 {
		l = e
		goto c
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto k
	}
	if q == 0 {
		goto k
	}
	av = base.I32_trunc_sat_f64_u(bH)
	aw = (int32(uint32(av)>>3) ^ int32(uint32(av)>>19)) * 2146121005
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = int32(uint32(aw)>>15) ^ aw
G:
	ay = ax & (q + -1)
	az = bg + p + ay<<2
	bh = *(*int32)(unsafe.Add(a, uint32(az)))
	if bh != 0 {
		ax = ay + 1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = P + 1
k:
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	l = bi
c:
	aB = 8
	aC = P + 1
	if d != aC {
		O = O + aB
		P = aC
		Q = Q + aB
		e = l
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, _consts[104]))
	aD = bk
	n = l
A:
	if aD == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+c)+20))
	if uint32(d) <= uint32(R) {
		goto d
	}
	aE = R << 3
	S = n + (s + aE)
	T = R
	U = n + (u + aE)
H:
	g = *(*int64)(unsafe.Add(a, uint32(S)))
	if g == -1 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
l:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	aG = b + 24
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(aI) < 3 {
		i = aH
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(aG)))
	if aI != 4 {
		a1 = V
		goto J
	}
	if base.F64_lt(V, float64(2.251799813685248e+15)) != 0 {
		i = aH
		goto a
	}
	a1 = base.F64_add(V, float64(-2.251799813685248e+15))
J:
	aJ = 0
	bl = *(*int32)(unsafe.Add(a, _consts[95]))
	w = base.I32_trunc_sat_f64_s(a1)
	if uint32(w) < uint32(bl) {
		i = aJ
		goto a
	}
	if w < 1 {
		i = aJ
		goto a
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[96]))
	aK = int32(uint32(w) >> 5)
	aL = bn + aK&67108608 + aK&224
	bB = *(*int64)(unsafe.Add(a, uint32(aL)))
	aM = int32(uint32(w) >> 4)
	if int64(uint64(bB)>>(uint(base.I64_extend_i32_u(aM))%64))&1 == 0 {
		i = bm
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	i = base.I32_wrap_i64(int64(uint64(bC)>>(uint(base.I64_extend_i32_u(aM&63))%64))) & 1
a:
	if i != 0 {
		goto K
	}
	if h == 0 {
		goto e
	}
	k = *(*int64)(unsafe.Add(a, uint32(U)))
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
m:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	aO = b + 8
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(aQ) < 3 {
		j = aP
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(aO)))
	if aQ != 4 {
		a2 = W
		goto M
	}
	if base.F64_lt(W, float64(2.251799813685248e+15)) != 0 {
		j = aP
		goto b
	}
	a2 = base.F64_add(W, float64(-2.251799813685248e+15))
M:
	aR = 0
	bo = *(*int32)(unsafe.Add(a, _consts[95]))
	x = base.I32_trunc_sat_f64_s(a2)
	if uint32(x) < uint32(bo) {
		j = aR
		goto b
	}
	if x < 1 {
		j = aR
		goto b
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[96]))
	aS = int32(uint32(x) >> 5)
	aT = bq + aS&67108608 + aS&224
	bF = *(*int64)(unsafe.Add(a, uint32(aT)))
	aU = int32(uint32(x) >> 4)
	if int64(uint64(bF)>>(uint(base.I64_extend_i32_u(aU))%64))&1 == 0 {
		j = bp
		goto b
	}
	bG = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	j = base.I32_wrap_i64(int64(uint64(bG)>>(uint(base.I64_extend_i32_u(aU&63))%64))) & 1
b:
	if j == 0 {
		goto e
	}
K:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[97]))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(c)>>9)))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = T
	aY = bu
N:
	*(*int32)(unsafe.Add(a, uint32(aY+c)+20)) = aX
	bv = *(*int32)(unsafe.Add(a, _consts[102]))
	y = bv
f:
	aZ = B + 1
	if aZ < y {
		A = y
		B = aZ
		goto o
	}
n:
	m.G0 = b + 112
	return
p:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	D = a7 + C
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(aa) < uint32(ab) {
		goto O
	}
	E = ab
P:
	r = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if r == C+16 {
		F = E
		s = r
		goto g
	}
	a8 = Fn10061(m, r)
	a = m.M
	F = E
	s = r
	goto g
O:
	E = aa
	goto P
q:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = a9 + h
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(ad) < uint32(ae) {
		goto Q
	}
	H = ae
R:
	t = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if t == h+16 {
		I = H
		u = t
		goto h
	}
	ba = Fn10061(m, t)
	a = m.M
	I = H
	u = t
	goto h
Q:
	H = ad
	goto R
r:
	ag = J
	goto s
v:
	d = ag
	goto w
y:
	am = al
	goto z
C:
	if f&4398046511104 != 0 {
		ap = b + 88
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
F:
	*(*int64)(unsafe.Add(a, uint32(ao))) = -1
	if h == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(e+Q))) = -2251799813685248
S:
	aA = e + c
	bj = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bj + 1
	l = e
	goto c
d:
	aX = d
	aY = n
	goto N
e:
	aV = 8
	aW = T + 1
	if d != aW {
		S = S + aV
		T = aW
		U = U + aV
		goto H
	}
	goto d
I:
	if g&4398046511104 != 0 {
		aF = b + 72
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
L:
	if k&4398046511104 != 0 {
		aN = b + 56
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
}
