package p30

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p29"
	"math"
	"unsafe"
)

func Fn34(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn390(m, b+320)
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
	Fn1867(m, b+272, b+160, 69584, 1072200)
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
	Fn1867(m, b+272, b+144, 69584, 1072272)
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
	Fn529(m, b+272, b+128, 69584, b+112, 1072344, 1)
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
	Fn529(m, b+192, b+96, 69600, b+80, 1072416, 1)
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
	Fn1867(m, b+192, b+64, 68192, 1072488)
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
	n = 4679424730791411712
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn529(m, b+192, b+48, 68192, b+32, 1072560, 1)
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
	Fn529(m, b+192, b+16, 68240, b, 1072632, 1)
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
	Fn1758(m, 42, 67216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 67216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1758(m, 42, 67216)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 67216)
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
func Fn48(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn390(m, b+400)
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
	H = 4680980539744714752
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
	Fn471(m, b+304, b+64, b+48, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn1756(m, b)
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680978340721459200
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
	G = 4680571521419182080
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
	E = 4680570421907554304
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
	C = 4680569322395926528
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
	A = 4680979440233086976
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
	y = 4680978340721459200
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680979440233086976
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680569322395926528
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680570421907554304
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680571521419182080
	goto a
}
func Fn52(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, j, Z, aa, ab, c, k, ac, ad, ae, d, l int32
	var af, ag, ah, e, ai, aj, v, ak, al, am, w, x, y, n, f, an int32
	var ao, ap, g, h, z, aq, ar, as int32
	var i, at, au, A, av, aw, o, p, ax, ay, az, q, aA, aB, B, aC int64
	var aD, r, aE, aF, C, D, aG, aH, aI, aJ, E, aK, aL, aM, aN, aO int64
	var F, G, aP, aQ, aR, aS, H int64
	var I, J, K, L, s, N, O, P, Q, t, R, S, T, U, u, aT float64
	V = m.G0
	b = V - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+352)) < 131073 {
		goto h
	}
	Fn390(m, b+352)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	Fn1867(m, b+336, b+208, 84056, 1188912)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(A+-1) {
		goto k
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+336))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto c
	}
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2400
	return
a:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	if 1 < uint64(p+-1) {
		goto l
	}
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto i
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(B+-1) {
		goto m
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+320))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto j
	}
	goto b
k:
	if A == 0 {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	j = b + 192
	o = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if o != 1 {
		goto n
	}
	K = *(*float64)(unsafe.Add(a, uint32(j)))
	L = float64(0)
	c = base.F64_gt(K, L) | base.F64_lt(K, L)
e:
	if c != 0 {
		goto b
	}
	goto c
n:
	s = *(*float64)(unsafe.Add(a, uint32(j)))
	if o&-129 == 67 {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[0]))
		ab = *(*int32)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(s))))
		c = base.B2i32(ab != Z)
		goto e
	}
	if o == 4 {
		c = base.F64_ne(s, float64(0))
		goto e
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto e
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	goto d
l:
	if p == 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	k = b + 176
	q = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if q != 1 {
		goto o
	}
	P = *(*float64)(unsafe.Add(a, uint32(k)))
	Q = float64(0)
	d = base.F64_gt(P, Q) | base.F64_lt(P, Q)
f:
	if d == 0 {
		goto d
	}
	goto i
o:
	t = *(*float64)(unsafe.Add(a, uint32(k)))
	if q&-129 == 67 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[0]))
		ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(t))))
		d = base.B2i32(ae != ac)
		goto f
	}
	if q == 4 {
		d = base.F64_ne(t, float64(0))
		goto f
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto f
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 72 {
		goto p
	}
	aj = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(aT))+12))
	if ak == aj {
		goto q
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn1867(m, b+304, b+80, 68168, 1188984)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	D = 4681347226872578048
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	Fn1159(m, b+272, b+64, b+48, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
m:
	if B == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	l = b + 160
	r = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if r != 1 {
		goto r
	}
	T = *(*float64)(unsafe.Add(a, uint32(l)))
	U = float64(0)
	e = base.F64_gt(T, U) | base.F64_lt(T, U)
g:
	if e == 0 {
		goto b
	}
	goto j
r:
	u = *(*float64)(unsafe.Add(a, uint32(l)))
	if r&-129 == 67 {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[0]))
		ah = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(u))))
		e = base.B2i32(ah != af)
		goto g
	}
	if r == 4 {
		e = base.F64_ne(u, float64(0))
		goto g
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto g
p:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	Fn1867(m, b+288, b+144, 68168, 1281432)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = 4681347226872578048
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn1159(m, b+272, b+128, b+112, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
q:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	x = 72
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	n = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(an) <= uint32(f) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = f + y
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(f)>>4)))) = uint8(x)
	g = f
t:
	h = v + g
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -536561674258488
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + z
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(g)
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn804(m, b+272, b+z, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	ap = Fn1760(m, y, x)
	a = m.M
	g = ap
	goto t
}
func Fn116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, b, ah, ai, l, h, aj, ak, c, C, q, al, am, an, D, E int32
	var F, G, r, ao, s, t, ap, aq, ar, as, at, au, j, i, av, aw int32
	var d, H, u, ax, ay, az, I, J, K, L, v, aA, w, x, aB, aC int32
	var k, y, N, n, o, aD, p, z, aE, O, P, Q, aF, R, aG, aH int32
	var aI, aJ, aK int32
	var S, A, aL, aM, T, f, U, V, aN, aO, aP, aQ, aR, W, aS, aT int64
	var X, g, Y, Z, aU, aV, aW, aX, aY, aa, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, B, a8, ab, ac, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, ad, e, ae, af, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv float64
	ag = m.G0
	b = ag - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+448)) < 131073 {
		goto g
	}
	Fn390(m, b+448)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l = base.I32_wrap_i64(A)
	if l != 33 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	h = b + 400
	aj = 0
	ak = m.G0
	c = ak - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(b+256)))
	q = C + base.I32_trunc_sat_f64_u(bn)
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if al == aj {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if am != 0 {
		goto n
	}
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
b:
	V = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN
	D = base.I32_wrap_i64(V)
	if D == 33 {
		goto o
	}
	if D != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
h:
	m.G0 = c + 48
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	E = b + 240
	F = 7664
	G = 6
	W = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if W&-129 == 67 {
		goto q
	}
	j = 0
c:
	if j != 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	i = b + 384
	av = 0
	aw = m.G0
	d = aw - 48
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*float64)(unsafe.Add(a, uint32(b+224)))
	u = H + base.I32_trunc_sat_f64_u(bq)
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax == av {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ay != 0 {
		goto s
	}
r:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = X
e:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU
	I = base.I32_wrap_i64(Z)
	if I == 33 {
		goto t
	}
	if I != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
i:
	m.G0 = d + 48
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	J = b + 208
	K = 7648
	L = 8
	aa = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if aa&-129 == 67 {
		goto v
	}
	k = 0
f:
	y = base.B2i32(k == 0)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(y)
	if A == 0 {
		goto d
	}
	if y == 0 {
		goto d
	}
	if A != 7 {
		goto j
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bt) != 0 {
		goto j
	}
d:
	N = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto x
	}
	o = N
y:
	if o == 0 {
		p = N
		goto z
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(n+o)+6)))
	p = aD
z:
	if p == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+p<<2&28)+uint32(_consts[7])))
	if int32(uint32(z)>>16) != p {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n+o)+12))
	O = n + aE
	P = z & 65535
	Q = P << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	B = a4
	R = O + Q + z&65528 + 8
A:
	bv = *(*float64)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn1867(m, b+416, b+96, 67128, 1063632)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = 4679362608384442368
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1697(m, b+288, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto B
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
C:
	m.G0 = b + 2496
	return
a:
	return
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	ae = 4679363707896070144
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn471(m, b+368, b+192, b+176, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn1756(m, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(l&-5) < 3 {
		goto D
	}
	if l&-129 != 67 {
		goto d
	}
D:
	y = base.B2i32(l != 6)
	goto w
n:
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(C+an)))
	if f == 0 {
		U = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn1739(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto h
o:
	aO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bo = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bo))
	goto h
q:
	bp = *(*float64)(unsafe.Add(a, uint32(E)))
	r = base.I32_trunc_sat_f64_u(bp)
	if F == r {
		j = 1
		goto c
	}
	ao = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + r
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap != G {
		goto E
	}
	if W == 195 {
		goto F
	}
	aq = Fn1848(m, F, r, G)
	a = m.M
	j = aq
	goto c
E:
	j = ao
	goto c
F:
	ar = *(*int32)(unsafe.Add(a, uint32(t+4)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(t+6)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	j = base.B2i32(ar == as) & base.B2i32(at == au)
	goto c
s:
	az = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(H+az)))
	if g == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn1739(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto i
t:
	aV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aW
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	br = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(br))
	goto i
v:
	bs = *(*float64)(unsafe.Add(a, uint32(J)))
	v = base.I32_trunc_sat_f64_u(bs)
	if K == v {
		k = 1
		goto f
	}
	aA = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + v
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB != L {
		goto G
	}
	if aa == 195 {
		goto H
	}
	aC = Fn1848(m, K, v, L)
	a = m.M
	k = aC
	goto f
G:
	k = aA
	goto f
H:
	aZ = *(*int64)(unsafe.Add(a, uint32(x+4)))
	a0 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	a1 = *(*int64)(unsafe.Add(a, uint32(x+4)))
	a2 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	k = base.B2i32(aZ == a0) & base.B2i32(a1 == a2)
	goto f
x:
	o = base.I32_trunc_sat_f64_u(bu)
	goto y
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	Fn525(m, b+288, b+112, 67280, 1063560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	B = a7
	R = b + 288
	goto A
B:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto C
}
func Fn118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn390(m, b+320)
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
	Fn1867(m, b+272, b+160, 69584, 1071696)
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
	Fn1867(m, b+272, b+144, 69584, 1071768)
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
	Fn529(m, b+272, b+128, 69584, b+112, 1071840, 1)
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
	Fn529(m, b+192, b+96, 69600, b+80, 1071912, 1)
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
	Fn1867(m, b+192, b+64, 68192, 1071984)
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
	n = 4679423631279783936
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn529(m, b+192, b+48, 68192, b+32, 1072056, 1)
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
	Fn529(m, b+192, b+16, 4392, b, 1072128, 1)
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
	Fn1758(m, 42, 67216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 67216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1758(m, 42, 67216)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 67216)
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
func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn390(m, b+256)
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[3]))))
	f = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	if uint32(L) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = e + i
	N = *(*int32)(unsafe.Add(a, _consts[6]))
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
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	if n == T {
		goto d
	}
	if uint32(c) < uint32(n) {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	o = int32(uint32(c) >> 5)
	p = U + o&134217472 + o&224
	ak = *(*int64)(unsafe.Add(a, uint32(p)))
	al = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ak&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(al^-1) == 0 {
		goto d
	}
i:
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(c)>>9)))) = uint8(W)
d:
	am = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn1867(m, b+240, b+144, 93784, 1239528)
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
	P = Fn1760(m, i, 37)
	a = m.M
	c = P
	goto h
f:
	Fn1758(m, 42, 68032)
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
	Fn1867(m, b+176, b+96, 83856, 1239600)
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
	Fn1867(m, b+176, b+80, 83880, 1239672)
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
	Fn529(m, b+208, b+64, 68192, b+48, 1239744, 1)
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
	Fn1867(m, b+176, b+32, 83824, 1239816)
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
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	s = Fn1738(m, ae, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + ag
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 281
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
	Fn1183(m, b+176, b+16, b)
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
	Y = Fn1850(m, b+128, b+112)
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
	Fn1758(m, 42, 67216)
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
func Fn172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, r, s, t, u, l, g, P, Q, R, f, h, v int32
	var S, w, T, n, x, y, U, V, z, A, W, B, X, Y, Z, C int32
	var i, aa, ab, ac, o, p, q int32
	var j, ad, ae, D, E, F, G, H, k, I, e, J, af, ag, K, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var d, aI, aJ, c, aK, aL float64
	L = m.G0
	b = L - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+336)) < 131073 {
		goto d
	}
	Fn390(m, b+336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	l = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(P) <= uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = g + u
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(t)
	f = g
l:
	h = r + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	v = b + 224
	d = *(*float64)(unsafe.Add(a, uint32(v)))
	D = *(*int64)(unsafe.Add(a, uint32(v)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto n
	}
	G = F
o:
	k = G
e:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	z = V + f
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	if k == 0 {
		goto p
	}
	I = k
q:
	*(*int64)(unsafe.Add(a, uint32(z+U)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	A = r + l1
	Fn892(m, b+320, b+208, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = *(*int32)(unsafe.Add(a, uint32(b)+328))
	c = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = c
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = K
	if ag != K {
		goto r
	}
	if base.F64_lt(c, aI) != 0 {
		goto f
	}
s:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto t
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	o = b + 128
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	aL = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0) != 0 {
		q = o
		goto u
	}
g:
	q = b + 112
u:
	aE = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
v:
	m.G0 = b + 2400
	return
a:
	return
k:
	R = Fn1760(m, u, t)
	a = m.M
	f = R
	goto l
b:
	k = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
m:
	if base.F64_ge(d, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
x:
	k = base.I64_extend_i32_u(y) | -2212217395085312
	goto e
n:
	G = 9221120237041090560
	goto o
h:
	S = 0
	w = Fn1738(m, S, 4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	n = w + T
	H = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(H) < 4294967296 {
		goto y
	}
	x = 2
z:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	y = w
	goto x
y:
	x = 1
	goto z
p:
	I = -2243003720663040
	goto q
f:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	al = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1568)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	aK = *(*float64)(unsafe.Add(a, uint32(A)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aK
	if B == 72 {
		goto A
	}
	if B != 0 {
		goto B
	}
	Fn1758(m, 42, 67216)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	X = Fn1862(m, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto s
	}
	goto f
B:
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn794(m, b+2384, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto c
A:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	i = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(i) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto j
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn1834(m, base.I32_trunc_sat_f64_u(aJ), i, b+48)
	a = m.M
	c = base.F64_add(c, float64(1))
	goto c
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto D
	}
	C = 0
E:
	i = C
	goto C
D:
	C = -1
	goto E
j:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn794(m, b+2384, b+96, b+80, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto c
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto v
}
func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn390(m, b+272)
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
	Fn1867(m, b+2320, b+176, 94048, 1160256)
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
	Fn1867(m, b+240, b+128, 67896, 1160328)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	H = u + l1
	B = *(*float64)(unsafe.Add(a, uint32(H)+1752))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1760)))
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
		Fn1739(m, c+32, e)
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
	Fn732(m, c+32, c)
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
	as = Fn1848(m, F, r, G)
	a = m.M
	h = as
	goto d
q:
	h = aq
	goto d
r:
	at = *(*int32)(unsafe.Add(a, uint32(t+4)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	av = *(*int32)(unsafe.Add(a, uint32(t+6)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	h = base.B2i32(at == au) & base.B2i32(av == aw)
	goto d
s:
	Fn1758(m, 42, 67216)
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
	Fn1867(m, b+2320, b+80, 94112, 1160400)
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
	Fn1867(m, b+2320, b+64, 68104, 1160472)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	J = b + 224
	aB = 2
	K = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[3]))))
	v = K * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(aC) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = l + L
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Q = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	if Q != 0 {
		goto x
	}
	aJ = 0
	aK = m.G0
	d = aK - 32
	m.G0 = d
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[18])))
	w = Fn1828(m, i, i)
	a = m.M
	R = i << 3
	if R == aJ {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+aM, x+94168, R)
y:
	if i < 1 {
		goto z
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 94168
	z = aN
	A = aO
A:
	aa = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if aa&-8796093022208 != -1618481116086272 {
		S = A
		goto B
	}
	aP = Fn1837(m, base.I32_wrap_i64(aa))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aP)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	bg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn1834(m, w, z, d)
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
	Fn721(m, b+2320, b+48, 1057368, b+32)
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
	Fn529(m, b+2320, b+16, 94112, b, 1160544, 1)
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
	ay = Fn1850(m, b+112, b+96)
	a = m.M
	if ay == 0 {
		goto b
	}
	goto e
t:
	aF = Fn1760(m, L, 7)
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
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn390(m, b+416)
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
	Fn1867(m, b+320, b+304, 93984, 1159680)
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
	Fn1867(m, b+400, b+288, 93984, 1159752)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	Fn1867(m, b+384, b+272, 94056, 1159824)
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
	Fn1867(m, b+352, b+256, 93984, 1159896)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	Fn1867(m, b+336, b+240, 94056, 1159968)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn200(m, b+400, l1, b+224, b+208, b+192, b+176, b+160)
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
	Fn1758(m, 42, 67216)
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
	Fn529(m, b+320, b+144, 94048, b+128, 1160040, 1)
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
	Fn529(m, b+368, b+112, 94136, b+96, 1160112, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn1867(m, b+352, b+80, 94112, 1160184)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn192(m, b+320, l1, b+64)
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
	Fn201(m, b+320, l1, b+48, b+32)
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
	Fn529(m, b+336, b+16, 94112, b, 1232040, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn390(m, a+608)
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
	Fn1867(m, a+592, a+400, 93984, 1232256)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	Fn1867(m, a+576, a+384, 94048, 1232328)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = y
	Fn1867(m, a+560, a+368, 94136, 1232400)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	Fn1867(m, a+544, a+352, 83856, 1232472)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = C
	Fn1867(m, a+528, a+336, 96704, 1232544)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
	Fn1867(m, a+512, a+320, 97304, 1232616)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = G
	Fn1867(m, a+496, a+304, 94096, 1232688)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = I
	Fn1867(m, a+480, a+288, 94072, 1232760)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = K
	Fn1867(m, a+464, a+272, 67256, 1232832)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = N
	Fn1867(m, a+448, a+256, 92968, 1232904)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	Fn1867(m, a+432, a+240, 83040, 1232976)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = R
	Fn1867(m, a+416, a+224, 94112, 1233048)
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
	Fn317(m, l0, l1, a+208, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2656
		return
	}
a:
	return
}
func Fn205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, ar, C, D, h, E, as, F, G, H int32
	var n, at, o, p, au, av, aw, ax, ay, az, f, q, aA, aB, aC, i int32
	var r, aD, aE, aF, I, J, s, j, aG, aH, aI, aJ, k, aK, aL, l int32
	var K, L, N, O, c, aM, aN, P, aO, aP, d, aQ, g, t, Q, u int32
	var aR, aS, aT, v, w, x, aU, aV, R, S, aW int32
	var T, aX, aY, aZ, a0, a1, a2, U, a3, a4, a5, V, a6, a7, a8, a9 int64
	var W, y, ba, bb, bc, z, bd, be, X, Y, bf, bg, bh, bi, Z, aa int64
	var bj, ab, bk, bl, bm int64
	var e, ac, A, ad, ae, af, bn, ag, ah, ai, aj, ak, B, bo, bp, bq float64
	al = m.G0
	b = al - 2288
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+208)) < 131073 {
		goto e
	}
	Fn390(m, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	Fn1867(m, b+192, b+160, 94864, 1199064)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	Fn184(m, l2, b+144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	Fn1867(m, b+2272, b+128, 94648, 1199136)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	if U == 1 {
		C = b + 192
		goto g
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn489(m, b+2272, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = b + 2272
g:
	e = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
i:
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if V == 7 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4607182418800017408
k:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	Fn1867(m, b+176, b+96, 95504, 1199208)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	F = b + 80
	G = 95456
	H = 4
	W = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if W&-129 == 67 {
		goto l
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2
	if f != 0 {
		goto m
	}
	ag = float64(1)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ag
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	ba = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	if 1 < uint64(y+-1) {
		goto p
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+192))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto c
	}
	r = h | 80
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn1867(m, b+2272, b+48, 85144, 1199280)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn1867(m, b+2272, b+32, 94840, 1199352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+176))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aF = 4
	I = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	s = I * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(aG) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = j + J
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = 7
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(j)>>4)))) = uint8(aI)
	k = j
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aL + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	K = k + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto s
	}
	N = L
t:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = O + base.I32_trunc_sat_f64_u(bq)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bo
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bp
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_s(r)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ae
	aN = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aN)
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	if P != 0 {
		goto u
	}
	aO = 0
	aP = m.G0
	d = aP - 32
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[21])))
	t = Fn1828(m, g, g)
	a = m.M
	Q = g << 3
	if Q == aO {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, uint32(u+t)+4))
	base.MemoryCopy(m, u+aR, u+94904, Q)
v:
	if g < 1 {
		goto w
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	v = 94904
	w = aS
	x = aT
x:
	Z = *(*int64)(unsafe.Add(a, uint32(x+v)))
	if Z&-8796093022208 != -1618481116086272 {
		R = x
		goto y
	}
	aU = Fn1837(m, base.I32_wrap_i64(Z))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aU)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aa
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bj
	Fn1834(m, t, w, d)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aV
y:
	S = w + 1
	if g != S {
		v = v + 8
		w = S
		x = R
		goto x
	}
w:
	m.G0 = d + 32
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(t)
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn721(m, b+2256, b+16, 1058232, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
z:
	m.G0 = b + 2288
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		D = 0
		goto A
	}
	ac = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ac)), e)
	if base.F64_lt(A, float64(0)) != 0 {
		goto B
	}
	ad = A
C:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
A:
	h = D
	goto i
B:
	ad = base.F64_add(A, ac)
	goto C
j:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2
	E = base.I32_trunc_sat_f64_u(ae)
	if E != 0 {
		goto D
	}
	af = float64(0)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = af
	if E == 0 {
		goto o
	}
	goto k
D:
	af = float64(1)
	goto E
l:
	bn = *(*float64)(unsafe.Add(a, uint32(F)))
	n = base.I32_trunc_sat_f64_u(bn)
	if G == n {
		f = 1
		goto b
	}
	at = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + n
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if au != H {
		goto F
	}
	if W == 195 {
		goto G
	}
	av = Fn1848(m, G, n, H)
	a = m.M
	f = av
	goto b
F:
	f = at
	goto b
G:
	aw = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	ay = *(*int32)(unsafe.Add(a, uint32(p+4)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	f = base.B2i32(aw == ax) & base.B2i32(ay == az)
	goto b
m:
	ag = float64(0)
	goto n
c:
	r = h | 16
	goto f
p:
	if y == 0 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	q = b + 64
	z = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if z != 1 {
		goto H
	}
	aj = *(*float64)(unsafe.Add(a, uint32(q)))
	ak = float64(0)
	i = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
d:
	if i == 0 {
		goto c
	}
	r = h | 80
	goto f
H:
	B = *(*float64)(unsafe.Add(a, uint32(q)))
	if z&-129 == 67 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[0]))
		aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(B))))
		i = base.B2i32(aC != aA)
		goto d
	}
	if z == 4 {
		i = base.F64_ne(B, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(B) != 0)
	goto d
q:
	aJ = Fn1760(m, J, 7)
	a = m.M
	k = aJ
	goto r
s:
	N = K
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(P)
	goto z
}
func Fn207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn390(m, b+512)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	e = q + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1312)))
	aI = *(*float64)(unsafe.Add(a, uint32(e)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	Fn1867(m, b+448, b+256, 92968, 1150104)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	Fn206(m, b+496, l1, b+240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1504)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	O = *(*float64)(unsafe.Add(a, uint32(e)+1496))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	if A != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto h
	}
g:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1520)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+1512))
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
	*(*uint8)(unsafe.Add(a, uint32(e)+1520)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(e)+1512)) = Q
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn161(m, b+464, b+208, b+192, P)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	o = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(aa) <= uint32(h) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = h + t
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn214(m, b+480, b+128, b+112, b+96, b+80)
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
	Fn471(m, b+336, b+64, b+48, b+32, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	Fn1756(m, b)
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
	Fn477(m, b+272, b+224)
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
	ac = Fn1760(m, t, r)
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
	v = Fn1738(m, ad, 4)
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
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn390(m, b+384)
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
	aq = *(*float64)(unsafe.Add(a, uint32(i)+104))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(i)+112)))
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
	Fn795(m, l0, b+96, b+80)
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
	Fn740(m, b+336, b+64, b+48)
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
	Fn551(m, b+352, b+32, b+16)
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
	Fn1867(m, b+336, b+224, 42576, 1256232)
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
	Fn795(m, b+320, b+208, b+192)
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
	Fn740(m, b+304, b+176, b+160)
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
	Fn1159(m, b+352, b+144, b+128, b+112)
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680359865430835200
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
func Fn232(m *base.Module, l0 int32, l1 int32) {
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
	Fn390(m, b+400)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1200)))
	X = base.I64_extend_i32_u(D)
	Y = X & 255
	s = *(*float64)(unsafe.Add(a, uint32(C)+1192))
	if X&127 != 67 {
		goto g
	}
	e = base.I32_trunc_sat_f64_u(s)
	aq = *(*int32)(unsafe.Add(a, _consts[26]))
	if aq != e {
		goto h
	}
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = ar
h:
	as = *(*int32)(unsafe.Add(a, _consts[28]))
	if as != e {
		goto i
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = at
i:
	au = *(*int32)(unsafe.Add(a, _consts[30]))
	if au != e {
		goto j
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = av
j:
	aw = *(*int32)(unsafe.Add(a, _consts[32]))
	if aw != e {
		goto k
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ax
k:
	ay = *(*int32)(unsafe.Add(a, _consts[34]))
	if ay != e {
		goto l
	}
	az = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = az
l:
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	if aA != e {
		goto m
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = aB
m:
	aC = *(*int32)(unsafe.Add(a, _consts[38]))
	if aC != e {
		goto n
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = aD
n:
	aE = *(*int32)(unsafe.Add(a, _consts[40]))
	if aE != e {
		goto o
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = aF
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
	aG = Fn1862(m, b+208, b+192)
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	t = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(aI) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = l + G
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn214(m, b+384, b+128, b+112, b+96, b+80)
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
	Fn471(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	Fn1756(m, b)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[3]))))
	v = N * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(aT) <= uint32(o) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = o + O
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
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
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	if S != 0 {
		goto C
	}
	a2 = 0
	a3 = m.G0
	f = a3 - 32
	m.G0 = f
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[25])))
	w = Fn1828(m, j, j)
	a = m.M
	T = j << 3
	if T == a2 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+a5, x+92832, T)
D:
	if j < 1 {
		goto E
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 92832
	z = a6
	A = a7
F:
	ak = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ak&-8796093022208 != -1618481116086272 {
		U = A
		goto G
	}
	a8 = Fn1837(m, base.I32_wrap_i64(ak))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(a8)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = al
	bk = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = bk
	Fn1834(m, w, z, f)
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
	Fn721(m, b+2464, b+176, 1056648, b+160)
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
	aK = Fn1760(m, G, E)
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
	I = Fn1738(m, aL, 4)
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
	aW = Fn1760(m, O, 7)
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
func Fn292(m *base.Module, l0 int32, l1 int32) {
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
	Fn390(m, b+352)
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
	x = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[3]))))
	n = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(ah) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = h + y
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[3]))))
	o = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(ap) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = i + D
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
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
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4679407138605367296
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679406588849553408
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
	g = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[43])))
	q = Fn1828(m, g, g)
	a = m.M
	I = g << 3
	if I == ax {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+aA, r+68008, I)
m:
	if g < 1 {
		goto n
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 68008
	t = aB
	u = aC
o:
	S = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if S&-8796093022208 != -1618481116086272 {
		J = u
		goto p
	}
	aD = Fn1837(m, base.I32_wrap_i64(S))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aD)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn1834(m, q, t, d)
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
	Fn721(m, b+240, b+160, 1052688, b+144)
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
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	if N == aG {
		goto b
	}
	if uint32(c) < uint32(N) {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, _consts[14]))
	O = int32(uint32(c) >> 5)
	P = aH + O&134217472 + O&224
	aW = *(*int64)(unsafe.Add(a, uint32(P)))
	aX = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aX^-1) == 0 {
		goto b
	}
r:
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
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
	W = 4679380200570486784
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	X = 4679414835186761728
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn831(m, b+320, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = Fn1738(m, aL, 6)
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
	Fn1171(m, b+288, b+96, b+80, b+64)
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
	Fn795(m, b+272, b+48, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = 4679410986896064512
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn740(m, l0, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
f:
	ak = Fn1760(m, y, 37)
	a = m.M
	c = ak
	goto g
h:
	as = Fn1760(m, D, 7)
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
	Fn1758(m, 42, 68032)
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
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn390(m, b+128)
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
	av = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[3]))))
	X = av * 12
	j = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if uint32(b0) <= uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = j + aw
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[3]))))
	Y = aB * 12
	n = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	if uint32(b7) <= uint32(n) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = n + aC
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[3]))))
	Z = aH * 12
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(ce) <= uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = q + aI
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[3]))))
	aa = aN * 12
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if uint32(cl) <= uint32(t) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = t + aO
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[3]))))
	ab = aT * 12
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if uint32(cs) <= uint32(w) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = w + aU
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[3]))))
	ac = aZ * 12
	z = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if uint32(cz) <= uint32(z) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = z + a0
	cA = *(*int32)(unsafe.Add(a, _consts[6]))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	if a6 != 0 {
		goto E
	}
	cG = 0
	cH = m.G0
	e = cH - 32
	m.G0 = e
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
	ad = Fn1828(m, g, g)
	a = m.M
	a7 = g << 3
	if a7 == cG {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(ae+ad)+4))
	base.MemoryCopy(m, ae+cJ, ae+93408, a7)
F:
	if g < 1 {
		goto G
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	af = 93408
	ag = cK
	ah = cL
H:
	bN = *(*int64)(unsafe.Add(a, uint32(ah+af)))
	if bN&-8796093022208 != -1618481116086272 {
		a8 = ah
		goto I
	}
	cM = Fn1837(m, base.I32_wrap_i64(bN))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(cM)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bO
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dQ
	Fn1834(m, ad, ag, e)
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
	Fn721(m, b+96, b+48, 1057152, b+32)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
J:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ba = b + 96
	cP = 2
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[3]))))
	ai = bb * 12
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	if uint32(cQ) <= uint32(D) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4]))) = D + bc
	cR = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[3]))))
	aj = bh * 12
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4])))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	if uint32(cX) <= uint32(G) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4]))) = G + bi
	cY = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[3]))))
	ak = bn * 12
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if uint32(c4) <= uint32(J) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4]))) = J + bo
	c5 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[3]))))
	al = bt * 12
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5])))
	if uint32(db) <= uint32(N) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4]))) = N + bu
	dc = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[3]))))
	am = bz * 12
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4])))
	di = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	if uint32(di) <= uint32(Q) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4]))) = Q + bA
	dj = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[3]))))
	an = bE * 12
	T = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	dp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	if uint32(dp) <= uint32(T) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4]))) = T + bF
	dq = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	if bJ != 0 {
		goto ai
	}
	dz = 0
	dA = m.G0
	f = dA - 32
	m.G0 = f
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[47])))
	ao = Fn1828(m, h, h)
	a = m.M
	bK = h << 3
	if bK == dz {
		goto aj
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+dC, ap+93544, bK)
aj:
	if h < 1 {
		goto ak
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = 93544
	ar = dD
	as = dE
al:
	bQ = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if bQ&-8796093022208 != -1618481116086272 {
		bL = as
		goto am
	}
	dF = Fn1837(m, base.I32_wrap_i64(bQ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(dF)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bR
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bR
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = d0
	Fn1834(m, ao, ar, f)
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
	Fn721(m, b+96, b+16, 1057224, b)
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
	b3 = Fn1760(m, aw, 7)
	a = m.M
	k = b3
	goto d
e:
	az = ax
	goto f
g:
	ca = Fn1760(m, aC, 7)
	a = m.M
	o = ca
	goto h
i:
	aF = aD
	goto j
k:
	ch = Fn1760(m, aI, 7)
	a = m.M
	r = ch
	goto l
m:
	aL = aJ
	goto n
o:
	co = Fn1760(m, aO, 7)
	a = m.M
	u = co
	goto p
q:
	aR = aP
	goto r
s:
	cv = Fn1760(m, aU, 7)
	a = m.M
	x = cv
	goto t
u:
	aX = aV
	goto v
w:
	cC = Fn1760(m, a0, 7)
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
	cT = Fn1760(m, bc, 7)
	a = m.M
	E = cT
	goto L
M:
	bf = bd
	goto N
O:
	c0 = Fn1760(m, bi, 7)
	a = m.M
	H = c0
	goto P
Q:
	bl = bj
	goto R
S:
	c7 = Fn1760(m, bo, 7)
	a = m.M
	K = c7
	goto T
U:
	br = bp
	goto V
W:
	de = Fn1760(m, bu, 7)
	a = m.M
	O = de
	goto X
Y:
	bx = bv
	goto Z
aa:
	dl = Fn1760(m, bA, 7)
	a = m.M
	R = dl
	goto ab
ac:
	bD = bB
	goto ad
ae:
	ds = Fn1760(m, bF, 7)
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
func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn390(m, b+192)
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
		K = Fn1850(m, b+144, b+128)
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
	Fn489(m, b+160, b+112)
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
	Fn489(m, b+160, b+96)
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
	O = Fn1850(m, b+80, b+64)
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
		Q = Fn1850(m, b+48, b+32)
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
func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, c, L, h, N, O, P, f, Q, R, i, S int32
	var T, U, g, V, W, o, X, p, Y, Z, aa, ab, ac int32
	var d, q, ad, r, ae, af, j, s, ag, t, ah, ai, aj, u, ak, al int64
	var k, am, an, v, e, ao, ap, aq, ar, as, at, au, w, x, av, aw int64
	var ax, ay, y int64
	var az, z, A, B, C, l, aA, aB, D, E, F, G, n, aC, aD, aE float64
	var aF float64
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+416)) < 131073 {
		goto e
	}
	Fn390(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	c = K + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn1867(m, b+384, b+208, 93744, 1247088)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(r+-1) {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+384))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	aF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aF
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn347(m, b+256, aa, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
k:
	m.G0 = b + 2464
	return
a:
	return
f:
	aA = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aA
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn1867(m, b+352, b+176, 97304, 1247160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn1184(m, b+320, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+320))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
	goto b
i:
	if r == 0 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	h = b + 192
	j = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if j != 1 {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(h)))
	C = float64(0)
	f = base.F64_gt(B, C) | base.F64_lt(B, C)
c:
	if f == 0 {
		goto g
	}
	goto f
m:
	l = *(*float64)(unsafe.Add(a, uint32(h)))
	if j&-129 == 67 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[0]))
		P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(l))))
		f = base.B2i32(P != N)
		goto c
	}
	if j == 4 {
		f = base.F64_ne(l, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) != 0)
	goto c
h:
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aC
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aD
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	o = Fn1738(m, V, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + X
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 282
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(o)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	Fn27(m, b+256, b+112, Y, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	if u == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	i = b + 128
	k = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if k != 1 {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(i)))
	G = float64(0)
	g = base.F64_gt(F, G) | base.F64_lt(F, G)
d:
	if g == 0 {
		goto b
	}
	goto h
n:
	n = *(*float64)(unsafe.Add(a, uint32(i)))
	if k&-129 == 67 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[0]))
		U = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(n))))
		g = base.B2i32(U != S)
		goto d
	}
	if k == 4 {
		g = base.F64_ne(n, float64(0))
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(n) != 0)
	goto d
j:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto k
}
func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, c, L, h, N, O, P, f, Q, R, i, S int32
	var T, U, g, V, W, o, X, p, Y, Z, aa, ab, ac int32
	var d, q, ad, r, ae, af, j, s, ag, t, ah, ai, aj, u, ak, al int64
	var k, am, an, v, e, ao, ap, aq, ar, as, at, au, w, x, av, aw int64
	var ax, ay, y int64
	var az, z, A, B, C, l, aA, aB, D, E, F, G, n, aC, aD, aE float64
	var aF float64
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+416)) < 131073 {
		goto e
	}
	Fn390(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	c = K + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn1867(m, b+384, b+208, 93744, 1219584)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(r+-1) {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+384))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	aF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aF
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn347(m, b+256, aa, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
k:
	m.G0 = b + 2464
	return
a:
	return
f:
	aA = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aA
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn1867(m, b+352, b+176, 97304, 1219656)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn1184(m, b+320, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+320))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
	goto b
i:
	if r == 0 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	h = b + 192
	j = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if j != 1 {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(h)))
	C = float64(0)
	f = base.F64_gt(B, C) | base.F64_lt(B, C)
c:
	if f == 0 {
		goto g
	}
	goto f
m:
	l = *(*float64)(unsafe.Add(a, uint32(h)))
	if j&-129 == 67 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[0]))
		P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(l))))
		f = base.B2i32(P != N)
		goto c
	}
	if j == 4 {
		f = base.F64_ne(l, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) != 0)
	goto c
h:
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aC
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aD
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	o = Fn1738(m, V, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + X
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 282
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(o)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	Fn27(m, b+256, b+112, Y, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	if u == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	i = b + 128
	k = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if k != 1 {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(i)))
	G = float64(0)
	g = base.F64_gt(F, G) | base.F64_lt(F, G)
d:
	if g == 0 {
		goto b
	}
	goto h
n:
	n = *(*float64)(unsafe.Add(a, uint32(i)))
	if k&-129 == 67 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[0]))
		U = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(n))))
		g = base.B2i32(U != S)
		goto d
	}
	if k == 4 {
		g = base.F64_ne(n, float64(0))
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(n) != 0)
	goto d
j:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto k
}
func Fn358(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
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
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn390(m, b+560)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[3]))))
	o = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(V) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = h + v
	W = *(*int32)(unsafe.Add(a, _consts[6]))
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
	at = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	ab = 8
	au = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = au
	av = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	Fn789(m, b+512, b+288, b+272)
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
	C = 63936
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
	Fn1166(m, b+480, b+224, b+208, b+192, b+176)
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
	Fn1159(m, b+384, b+160, b+144, b+128)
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
	Fn611(m, b+448, b+112, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn1034(m, b+464, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = 0
	ap = *(*int32)(unsafe.Add(a, _consts[55]))
	F = Fn1738(m, E, 6)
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
	Fn611(m, b+304, b+16, b)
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
	Y = Fn1760(m, v, 72)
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
		Fn1739(m, c+32, d)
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
	Fn732(m, c+32, c)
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
	ak = Fn1848(m, C, q, D)
	a = m.M
	g = ak
	goto c
q:
	g = ai
	goto c
r:
	aI = *(*int64)(unsafe.Add(a, uint32(s+4)))
	aJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	aK = *(*int64)(unsafe.Add(a, uint32(s+4)))
	aL = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	g = base.B2i32(aI == aJ) & base.B2i32(aK == aL)
	goto c
o:
	O = float64(1)
	goto p
}
func Fn421(m *base.Module, l0 int32, l1 int32) {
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
	Fn390(m, b+336)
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[3]))))
	l = y * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(ag) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = i + z
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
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
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if D == an {
		goto h
	}
	if uint32(d) < uint32(D) {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	E = int32(uint32(d) >> 5)
	F = ao + E&134217472 + E&224
	aM = *(*int64)(unsafe.Add(a, uint32(F)))
	aN = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aN^-1) == 0 {
		goto h
	}
m:
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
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
	J = 63936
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
	aj = Fn1760(m, z, 37)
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
		Fn1739(m, c+32, f)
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
	Fn732(m, c+32, c)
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
	ay = Fn1848(m, J, p, K)
	a = m.M
	h = ay
	goto d
y:
	h = aw
	goto d
z:
	aV = *(*int64)(unsafe.Add(a, uint32(r+4)))
	aW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	aX = *(*int64)(unsafe.Add(a, uint32(r+4)))
	aY = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	h = base.B2i32(aV == aW) & base.B2i32(aX == aY)
	goto d
s:
	V = float64(0)
	goto t
w:
	W = float64(1)
	goto x
j:
	Fn1758(m, 42, 64336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aZ = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	Fn1163(m, b+256, b+192, b+176)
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
	a5 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	Fn1157(m, b+304, b+144, b+128)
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
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	L = Fn1738(m, aF, 6)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + aH
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 39
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	a9 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn1164(m, b+240, b+112, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	be = *(*int64)(unsafe.Add(a, _consts[58]))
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
	bf = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	Fn1157(m, b+288, b+64, b+48)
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
	Fn1164(m, b+240, b+32, b+16, b)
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
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn390(m, b+256)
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
	Fn390(m, b+2320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	ac = *(*int32)(unsafe.Add(a, _consts[61]))
	e = base.I32_trunc_sat_f64_u(a1)
	if uint32(ac) <= uint32(e) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	k = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(al) <= uint32(g) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = g + x
	am = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn1758(m, 42, 63776)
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
	aL = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn794(m, b+2320, b+160, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 4678106416349708288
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
	aR = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn833(m, l0, b+112, b+96, b+80, b+64)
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
	Fn390(m, b+2320)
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
	Fn1883(m, e)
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
	aA = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(aA+e<<3))) = o
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(aB+e))) = uint8(aw)
	aV = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn1164(m, b+2320, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
i:
	s = 0
	ai = *(*int32)(unsafe.Add(a, _consts[55]))
	t = Fn1738(m, s, 6)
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
	ao = Fn1760(m, x, 7)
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
	C = Fn1738(m, ax, 4)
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
func Fn439(m *base.Module, l0 int32, l1 int32) {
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
	Fn1159(m, b+192, b+40, b+24, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = ac + -1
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
	Fn390(m, b+256)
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
	am = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn1867(m, b+240, b+136, 64696, 1051528)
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
	ao = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn1867(m, b+224, b+120, 64712, 1051600)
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
	x = *(*int32)(unsafe.Add(a, _consts[66]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = y
	U = *(*int32)(unsafe.Add(a, _consts[69]))
	if x < U {
		C = y
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = o
	V = 0
	z = *(*int32)(unsafe.Add(a, _consts[66]))
	p = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	A = c
n:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[70]))
	B = Fn386(m, X, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = B
	if B != 0 {
		goto r
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = ae + -1
	av = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	af = 8
	aw = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	ax = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn1867(m, b+176, b+104, 64712, 1051672)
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
	Fn1159(m, b+160, b+88, b+72, b+56)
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
	Fn22(m, r, H)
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
func Fn446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, I, b, n, f, o, J, K, g, p, q, r, L, N, s, h int32
	var i, c, t, O, P, u, Q, v, R, w, x, d, y, S, T, U int32
	var V, z, W, X, Y, Z, A, B, j, C, D, aa, k, ab, ac, ad int32
	var E, e, ae, af, ag, ah, F, G, ai, aj, ak, al, am, H int64
	_, _, _, _ = N, O, U, W
	l = 0
	I = m.G0
	b = I - 2192
	m.G0 = b
	n = -1
	f = l
	o = l
f:
	if n == 1 {
		d = f
		y = o
		goto b
	}
	if 33030144 <= uint32(b+128) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+128)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = f
	Fn390(m, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[66]))
	q = p + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	L = *(*int32)(unsafe.Add(a, _consts[69]))
	if p < L {
		v = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = r
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	if s <= h {
		t = h
		goto g
	}
	i = h
h:
	if i != 0 {
		goto i
	}
	c = 8
j:
	if c < s {
		i = c
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	t = c
g:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[70]))
	u = Fn386(m, P, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = u
	if u != 0 {
		goto k
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad != 2 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
o:
	m.G0 = b + 2192
	return
a:
	Z = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if y != 0 {
		goto r
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = d
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1170(m, b+88, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 2
	T = *(*int32)(unsafe.Add(a, _consts[66]))
	z = T
s:
	W = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = d
	*(*int32)(unsafe.Add(a, _consts[66])) = z + -1
	X = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if X != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn1756(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
d:
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	w = R + v*164 + -164
	x = b + 52
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	d = r
	y = 0
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, _consts[66]))
	v = Q
	goto d
i:
	c = i << 1
	goto j
t:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[66]))
	F = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	z = V
	goto s
p:
	A = int32(ak)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 52
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if D == 0 {
		goto e
	}
	if C == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == C {
		goto u
	}
	k = 0
v:
	if k != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+2188))
		n = k
		f = ab
		o = B
		goto f
	}
	Fn22(m, j, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = D
	goto v
n:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto o
}
func Fn455(m *base.Module, l0 int32) int32 {
	a := m.M
	var a9, D, ba, U, V, W, bb, q, b, E, i, r, k, j, bc, bd int32
	var be, X, l, bf, bg, F, Y, Z, bh, G, aa, ab, ac, s, bi, t int32
	var bj, bk, ad, bl, ae, f, H, bm, af, ag, ah, ai, aj, ak, bn, bo int32
	var al, bp, am, bq, I, g, br, n, J, bs, o, an, ao, K, bt, ap int32
	var aq, ar, L, as, h, bu, u, at, au, bv, av, aw, ax, bw, ay, az int32
	var v, N, aA, aB, aC, bx, aD, O, aE, aF, aG, aH, by, P, bz, aI int32
	var bA, Q, bB, aJ, bC, aK, aL, aM, aN, aO, bD, bE, aP, bF, p, aQ int32
	var aR, bG, aS, bH, aT, bI, bJ, bK, aU, bL, aV, aW, bM, c, aX, bN int32
	var aY, bO, bP, bQ, R, w, x, y, z, S, aZ, a0, a1 int32
	var bR, A, bS, a2, e, T, bT, bU, bV, bW, bX, a3, a4, bY, d, bZ int64
	var b0, b1, a5 int64
	var a6, B, a7, C, a8, b2, b3 float64
	_, _, _, _, _, _ = ba, bc, br, bG, bL, bO
	a9 = m.G0
	D = a9 - 80
	m.G0 = D
	ba = 4
	U = *(*int32)(unsafe.Add(a, _consts[76]))
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1 <= U+V {
		goto m
	}
	a0 = D
	a1 = 0
n:
	m.G0 = a0 + 80
	return a1
m:
	W = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	q = l0
	b = D
	E = U
	i = V
	r = W
	k = bb
	j = W
o:
	bc = base.B2i32(i <= j)
	if i <= j {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, _consts[78]))
	X = bd + j<<2
q:
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, _consts[79]))
	if l == bf {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, _consts[80]))
	if l == bg {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	if i <= j {
		ae = l
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(k+l)))
	Y = b + 44
	if F != 0 {
		goto s
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	ad = Z
t:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bl == 0 {
		aY = r
		goto u
	}
	ae = ad
r:
	f = r
	H = 0
v:
	e = *(*int64)(unsafe.Add(a, uint32(k+ae+H<<3)))
	if e == -1 {
		c = f
		goto a
	}
	if uint64(e) < 18444492273895866368 {
		goto w
	}
	if e&4398046511104 != 0 {
		goto x
	}
	T = int64(uint64(e)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	a6 = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = a6
	bT = int64(*(*int32)(unsafe.Add(a, _consts[81])))
	if T != bT {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = a6
f:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	ah = b + 24
	B = *(*float64)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ai != 4 {
		a7 = B
		goto y
	}
	if base.F64_lt(B, float64(2.251799813685248e+15)) != 0 {
		goto g
	}
	a7 = base.F64_add(B, float64(-2.251799813685248e+15))
y:
	aj = 1
	ak = base.I32_trunc_sat_f64_s(a7)
	if ak < aj {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(ak) < uint32(bn) {
		al = aj
		goto z
	}
g:
	bo = Fn1796(m, B, ai)
	a = m.M
	al = bo
z:
	if al != 0 {
		c = f
		goto a
	}
	bp = 0
	am = *(*int32)(unsafe.Add(a, _consts[82]))
	if am == bp {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, _consts[83]))
	v = am
	N = bq
h:
	aA = N + -1
	aB = aA & base.I32_wrap_i64(int64(uint64(e*-7046029254386353131)>>40))
	aC = *(*int32)(unsafe.Add(a, uint32(v+aB<<2)))
	if aC == 0 {
		c = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[62]))
	aD = aB
	O = aC
B:
	aE = O << 3
	bY = *(*int64)(unsafe.Add(a, uint32(bx+aE)))
	if bY == e {
		goto C
	}
	aF = (aD + 1) & aA
	aG = *(*int32)(unsafe.Add(a, uint32(v+aF<<2)))
	if aG != 0 {
		aD = aF
		O = aG
		goto B
	}
	c = f
a:
	aX = H + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aX) < uint32(bN) {
		f = c
		H = aX
		goto v
	}
	aY = c
u:
	bO = 4
	bP = *(*int32)(unsafe.Add(a, _consts[76]))
	bQ = *(*int32)(unsafe.Add(a, _consts[77]))
	R = q
	w = b
	x = bP
	y = bQ
	z = aY
	S = k
e:
	aZ = j + 1
	if aZ < x+y {
		q = R
		b = w
		E = x
		i = y
		r = z
		k = S
		j = aZ
		goto o
	}
	a0 = w
	a1 = z
	goto n
p:
	be = *(*int32)(unsafe.Add(a, _consts[84]))
	X = be + (j-i)<<2
	goto q
s:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bh + F
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(aa) < uint32(ab) {
		goto D
	}
	ac = ab
E:
	s = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if s == F+16 {
		goto b
	}
	if s < 1 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[14]))
	t = bi + int32(uint32(s)>>5)&67108832
	bR = *(*int64)(unsafe.Add(a, uint32(t)))
	A = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(s)>>4))) % 64)
	if bR&A == 0 {
		goto b
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[85]))
	if bk == bj {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bS&A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
F:
	a2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if a2&A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a2 | A
b:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ac
	ad = s
	goto t
D:
	ac = aa
	goto E
x:
	af = b + 48
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bV = int64(*(*int32)(unsafe.Add(a, _consts[81])))
	if bU != bV {
		c = f
		goto a
	}
	ag = b + 64
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	bm = *(*int32)(unsafe.Add(a, _consts[81]))
	if bm != 1 {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	goto f
A:
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	g = 64
G:
	if uint32(g) < uint32(I<<1) {
		g = g << 1
		goto G
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = g
	a3 = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(a3)>>32)) != 0 {
		goto H
	}
	n = base.I32_wrap_i64(a3)
	J = Fn384(m, n+16, 4)
	a = m.M
	if J != 0 {
		goto I
	}
H:
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = 48
	h = bs
d:
	*(*int32)(unsafe.Add(a, _consts[82])) = h
	if uint32(I) < 2 {
		v = h
		N = g
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, _consts[62]))
	u = 1
J:
	a4 = *(*int64)(unsafe.Add(a, uint32(bu+u<<3)))
	if a4 == 0 {
		goto K
	}
	at = (g + 16777215) & base.I32_wrap_i64(int64(uint64(a4*-7046029254386353131)>>40))
	au = h + at<<2
	bv = *(*int32)(unsafe.Add(a, uint32(au)))
	if bv == 0 {
		ay = au
		goto L
	}
	av = at
M:
	aw = (av + 1) & (g + -1)
	ax = h + aw<<2
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bw != 0 {
		av = aw
		goto M
	}
	ay = ax
L:
	*(*int32)(unsafe.Add(a, uint32(ay))) = u
K:
	az = u + 1
	if az != I {
		u = az
		goto J
	}
	v = h
	N = g
	goto h
I:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(n)<<5 | 4
	o = J + 16
	if n == 0 {
		h = o
		goto d
	}
	an = n & 7
	if an == 0 {
		ar = o
		goto N
	}
	ao = an
	K = o
O:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bt)
	ap = K + 1
	aq = ao + -1
	if aq != 0 {
		ao = aq
		K = ap
		goto O
	}
	ar = ap
N:
	if uint32(n) < 8 {
		h = o
		goto d
	}
	L = ar
P:
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	as = L + 8
	if as != o+n {
		L = as
		goto P
	}
	h = o
	goto d
C:
	aH = q + O
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if by != 0 {
		c = f
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(P)
	bz = 0
	aI = *(*int32)(unsafe.Add(a, _consts[88]))
	if aI == bz {
		c = P
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(l) < uint32(bA) {
		c = P
		goto a
	}
	Q = 1
	bB = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(l)>>4)<<(uint(Q)%32)))))
	*(*int32)(unsafe.Add(a, _consts[89])) = aJ
	if aJ == bB {
		c = Q
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[62]))
	d = *(*int64)(unsafe.Add(a, uint32(bC+aE)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
i:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	aL = b + 8
	C = *(*float64)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM != 4 {
		a8 = C
		goto R
	}
	if base.F64_lt(C, float64(2.251799813685248e+15)) != 0 {
		goto j
	}
	a8 = base.F64_add(C, float64(-2.251799813685248e+15))
R:
	aN = 1
	aO = base.I32_trunc_sat_f64_s(a8)
	if aO < aN {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(aO) < uint32(bD) {
		aP = aN
		goto S
	}
j:
	bE = Fn1796(m, C, aM)
	a = m.M
	aP = bE
S:
	if aP != 0 {
		goto c
	}
	bF = m.G0
	p = bF - 16
	m.G0 = p
	if uint64(d) < 18444492273895866368 {
		goto k
	}
	if d&4398046511104 == 0 {
		goto T
	}
	Fn1739(m, p, d)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a5 = b1
U:
	aQ = base.I32_wrap_i64(a5)
	if uint32(aQ) < 3 {
		goto k
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(p)))
	Fn1770(m, b2, aQ)
	a = m.M
k:
	m.G0 = p + 16
c:
	aR = *(*int32)(unsafe.Add(a, _consts[90]))
	if aR < 1 {
		goto V
	}
	bG = 0
	aS = aR + -1
	*(*int32)(unsafe.Add(a, _consts[90])) = aS
	bH = *(*int32)(unsafe.Add(a, _consts[91]))
	aT = bH + aS<<3
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Fn1772(m, bI, bJ)
	a = m.M
	goto c
Q:
	if d&4398046511104 != 0 {
		aK = b + 64
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto i
T:
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	a5 = int64(uint64(d)>>43) & 255
	goto U
l:
	c = Q
	goto a
V:
	bK = 0
	aU = *(*int32)(unsafe.Add(a, _consts[92]))
	if aU == bK {
		goto l
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = aU + -1
	aV = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = (aV + 1) & 15
	aW = aV << 4
	b3 = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[95])))
	Fn1773(m, b3, bM)
	a = m.M
	goto c
	goto l
}
func Fn457(m *base.Module) {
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
	aR = *(*int32)(unsafe.Add(a, _consts[61]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[62]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(Y) < uint32(aT) {
		Z = X
		goto n
	}
c:
	aU = Fn1796(m, E, W)
	a = m.M
	Z = aU
n:
	if Z != 0 {
		goto o
	}
	aa = 0
	aV = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(aV+d<<3))) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(aW+d))) = uint8(aa)
	aX = *(*int32)(unsafe.Add(a, _consts[96]))
	ab = aX + d<<2
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aY == aa {
		goto p
	}
	aZ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[97]))
	if ac == aZ {
		goto q
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[98]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[97]))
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
	a4 = Fn386(m, l, ag<<2)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[61]))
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
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	if A == a6 {
		O = z
		goto d
	}
	ak = A & 3
	a7 = 0
	al = *(*int32)(unsafe.Add(a, _consts[99]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[100]))
	if a9 == a8 {
		goto x
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[101]))
	au = (O - bb) << 1
	av = 512
	if uint32(av) < uint32(au) {
		goto y
	}
	aw = av
z:
	*(*int32)(unsafe.Add(a, _consts[102])) = aw
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = bc
x:
	if J == 0 {
		goto A
	}
	aL = 3
	*(*int64)(unsafe.Add(a, _consts[103])) = aL
	*(*int64)(unsafe.Add(a, _consts[104])) = aL
	*(*float64)(unsafe.Add(a, _consts[105])) = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(y)
	m.Host.Op(m, int32(12), int32(2))
	a = m.M
A:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[107]))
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
	bf = *(*int32)(unsafe.Add(a, _consts[108]))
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
	bg = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(aA) < uint32(bg) {
		aB = az
		goto E
	}
h:
	bh = Fn1796(m, F, ay)
	a = m.M
	aB = bh
E:
	if aB != 0 {
		S = h
		j = n
		o = i
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(bi+B))) = 0
	if i != h {
		aD = h
		R = n
		goto F
	}
	aC = h<<1 + 64
	bj = Fn386(m, n, aC<<2)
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
	bk = *(*int32)(unsafe.Add(a, _consts[107]))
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
	*(*int64)(unsafe.Add(a, _consts[103])) = aM
	*(*int64)(unsafe.Add(a, _consts[104])) = aM
	*(*float64)(unsafe.Add(a, _consts[105])) = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(j)
	m.Host.Op(m, int32(17), int32(2))
	a = m.M
	p = j
e:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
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
	bm = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))+-4))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[110]))) = C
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
	bn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aJ)&65535)%64))<<(uint(aI)%32)+-4))) = bn
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[111]))) = C
	goto i
}
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	F = 40
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[3]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 40
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn616(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn797(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn807(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn646(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 40
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1760(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn694(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1738(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 57232 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn807(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn816(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[0]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	F = 45
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[3]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 45
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn616(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn797(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn807(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn646(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 45
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1760(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn694(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1738(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 57296 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn807(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn816(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[0]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	F = 43
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[3]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 43
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn616(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn797(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn807(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn646(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 43
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1760(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn694(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1738(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 57304 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn807(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn816(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[0]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	F = 44
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[3]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 44
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn616(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn797(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn807(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn646(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 44
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1760(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn694(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1738(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 57344 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn807(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn816(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[0]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	F = 47
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[3]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 47
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn616(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn797(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn807(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn646(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 47
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1760(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn694(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1738(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 57360 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn807(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn816(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[0]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn799(m, b+128, b+80)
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
	Fn714(m, b+96, e)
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
	C = Fn1863(m, b+48, b+32)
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
	Fn1758(m, 42, 41360)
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
	Fn797(m, b+144, b+64)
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
	Fn799(m, b+128, b+16)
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
	Fn714(m, b+144, n)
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
	Fn797(m, b+144, b)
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
func Fn514(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn795(m, b+224, b+208, b+192)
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
	Fn795(m, b+224, b+176, b+160)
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
	J = Fn1861(m, b+16, b)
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
	P = Fn1861(m, b+112, b+96)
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
	Q = Fn1861(m, b+80, b+64)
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
	q = Fn1863(m, b+48, b+32)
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
	Fn477(m, b+240, b+144)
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
	Fn477(m, b+240, b+128)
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
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1758(m, 42, 38424)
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
	aj = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = aj + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = ah + -1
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
	Fn795(m, b+256, b+72, b+56)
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
	Fn511(m, l0, b+24, b+8)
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
	Fn795(m, b+208, b+152, b+136)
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
	Fn811(m, l0, b+104, b+88)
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
	Fn694(m, b+192, b+120)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	w = v + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = w
	U = *(*int32)(unsafe.Add(a, _consts[69]))
	if v < U {
		A = w
		goto i
	}
	V = 0
	x = *(*int32)(unsafe.Add(a, _consts[66]))
	i = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	y = c
t:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[70]))
	z = Fn386(m, X, y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = z
	if z != 0 {
		goto x
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn694(m, b+176, b+40)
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
	Fn22(m, k, G)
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
func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn538(m, b+64, b+48)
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
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	if bH != 0 {
		goto C
	}
	Fn1762(m)
	a = m.M
	goto l
i:
	return
y:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	Fn477(m, b+64, b+32)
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
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[113]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[3]))))
	Q = ax * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(bR) <= uint32(x) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = x + ay
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = 195
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(x)>>4)))) = uint8(bT)
	q = x
	goto g
aa:
	q = aw
	goto g
ab:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bO
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	cr = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cr) >> 20)
	bP = *(*int32)(unsafe.Add(a, _consts[116]))
	bQ = Fn1732(m, bP, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = i + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = w + av
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(w)>>4)))) = uint8(au)
	aw = w
	goto t
C:
	bI = 0
	cn = *(*int64)(unsafe.Add(a, _consts[117]))
	co = *(*int64)(unsafe.Add(a, _consts[118]))
	bc = cn + co
	ah = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cp = *(*int64)(unsafe.Add(a, _consts[120]))
	if cp < 51 {
		aj = ah
		goto ad
	}
	cq = *(*int64)(unsafe.Add(a, _consts[121]))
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
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, bc)
	a = m.M
ao:
	if uint32(o) < 8193 {
		goto ap
	}
	bJ = Fn1782(m, o, au)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[113]))))
	bK = Fn1780(m, O)
	a = m.M
	if bK == 0 {
		goto ab
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[3]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	bL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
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
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	if bV != 0 {
		goto aq
	}
	Fn1762(m)
	a = m.M
	goto u
ar:
	q = aB
	goto g
as:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	cw = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cw) >> 20)
	b3 = *(*int32)(unsafe.Add(a, _consts[116]))
	b4 = Fn1732(m, b3, 33561946, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = j + 32
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = y + aA
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(y)>>4)))) = uint8(az)
	aB = y
	goto v
aq:
	bW = 0
	cs = *(*int64)(unsafe.Add(a, _consts[117]))
	ct = *(*int64)(unsafe.Add(a, _consts[118]))
	bl = cs + ct
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cu = *(*int64)(unsafe.Add(a, _consts[120]))
	if cu < 51 {
		am = ak
		goto au
	}
	cv = *(*int64)(unsafe.Add(a, _consts[121]))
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
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, bl)
	a = m.M
aF:
	if uint32(p) < 8193 {
		goto aG
	}
	bX = Fn1782(m, p, az)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[113]))))
	bY = Fn1780(m, R)
	a = m.M
	if bY == 0 {
		goto as
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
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
	b7 = Fn1747(m, J)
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
	b8 = Fn1747(m, e)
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
	cb = Fn1747(m, L)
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
	cc = Fn1747(m, f)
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
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	if bC != 0 {
		goto B
	}
	Fn1762(m)
	a = m.M
	goto j
y:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn694(m, b+64, b+48)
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[113]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[3]))))
	Q = au * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(bM) <= uint32(x) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = x + av
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = 195
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(x)>>4)))) = uint8(bO)
	r = x
	goto e
L:
	r = at
	goto e
M:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	cp = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cp) >> 20)
	bK = *(*int32)(unsafe.Add(a, _consts[116]))
	bL = Fn1732(m, bK, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = w + as
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(w)>>4)))) = uint8(ar)
	at = w
	goto n
B:
	bD = 0
	cl = *(*int64)(unsafe.Add(a, _consts[117]))
	cm = *(*int64)(unsafe.Add(a, _consts[118]))
	bb = cl + cm
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cn = *(*int64)(unsafe.Add(a, _consts[120]))
	if cn < 51 {
		ak = ai
		goto O
	}
	co = *(*int64)(unsafe.Add(a, _consts[121]))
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
	bg = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, bb)
	a = m.M
Z:
	if uint32(p) < 8193 {
		goto aa
	}
	bE = Fn1782(m, p, ar)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[113]))))
	bF = Fn1780(m, O)
	a = m.M
	if bF == 0 {
		goto M
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[3]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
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
	bQ = *(*int32)(unsafe.Add(a, _consts[12]))
	if bQ != 0 {
		goto ab
	}
	Fn1762(m)
	a = m.M
	goto o
ac:
	r = ay
	goto e
ad:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bX
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cu = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cu) >> 20)
	bY = *(*int32)(unsafe.Add(a, _consts[116]))
	bZ = Fn1732(m, bY, 33561946, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = j + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = y + ax
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(y)>>4)))) = uint8(aw)
	ay = y
	goto p
ab:
	bR = 0
	cq = *(*int64)(unsafe.Add(a, _consts[117]))
	cr = *(*int64)(unsafe.Add(a, _consts[118]))
	bk = cq + cr
	al = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cs = *(*int64)(unsafe.Add(a, _consts[120]))
	if cs < 51 {
		an = al
		goto af
	}
	ct = *(*int64)(unsafe.Add(a, _consts[121]))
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
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, bk)
	a = m.M
aq:
	if uint32(q) < 8193 {
		goto ar
	}
	bS = Fn1782(m, q, aw)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[113]))))
	bT = Fn1780(m, R)
	a = m.M
	if bT == 0 {
		goto ad
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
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
	Fn477(m, b+64, b+32)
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
	b4 = Fn1747(m, K)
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
	b5 = Fn1747(m, e)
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
	b8 = Fn1747(m, N)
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
	b9 = Fn1747(m, f)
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
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	if bk != 0 {
		goto y
	}
	Fn1762(m)
	a = m.M
	goto g
s:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	Fn694(m, b+48, b+32)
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
	Fn477(m, b+48, b+16)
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[113]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[3]))))
	J = ak * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	if uint32(bu) <= uint32(t) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4]))) = t + al
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(t)>>4)))) = uint8(bw)
	n = t
	goto e
U:
	n = aj
	goto e
V:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	b3 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(b3) >> 20)
	bs = *(*int32)(unsafe.Add(a, _consts[116]))
	bt = Fn1732(m, bs, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = s + ai
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(s)>>4)))) = uint8(ah)
	aj = s
	goto n
y:
	bl = 0
	bZ = *(*int64)(unsafe.Add(a, _consts[117]))
	b0 = *(*int64)(unsafe.Add(a, _consts[118]))
	aQ = bZ + b0
	W = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	b1 = *(*int64)(unsafe.Add(a, _consts[120]))
	if b1 < 51 {
		Y = W
		goto X
	}
	b2 = *(*int64)(unsafe.Add(a, _consts[121]))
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
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, aQ)
	a = m.M
ai:
	if uint32(k) < 8193 {
		goto aj
	}
	bm = Fn1782(m, k, ah)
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[113]))))
	bn = Fn1780(m, H)
	a = m.M
	if bn == 0 {
		goto V
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	I = H * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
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
	by = *(*int32)(unsafe.Add(a, _consts[12]))
	if by != 0 {
		goto ak
	}
	Fn1762(m)
	a = m.M
	goto o
al:
	n = ao
	goto e
am:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bF
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	b8 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(b8) >> 20)
	bG = *(*int32)(unsafe.Add(a, _consts[116]))
	bH = Fn1732(m, bG, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4]))) = u + an
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(u)>>4)))) = uint8(am)
	ao = u
	goto p
ak:
	bz = 0
	b4 = *(*int64)(unsafe.Add(a, _consts[117]))
	b5 = *(*int64)(unsafe.Add(a, _consts[118]))
	aZ = b4 + b5
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	b6 = *(*int64)(unsafe.Add(a, _consts[120]))
	if b6 < 51 {
		ab = Z
		goto ao
	}
	b7 = *(*int64)(unsafe.Add(a, _consts[121]))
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
	a4 = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, aZ)
	a = m.M
az:
	if uint32(l) < 8193 {
		goto aA
	}
	bA = Fn1782(m, l, am)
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[113]))))
	bB = Fn1780(m, K)
	a = m.M
	if bB == 0 {
		goto am
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[3]))))
	L = K * 12
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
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
	bK = Fn1747(m, F)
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
	bL = Fn1747(m, c)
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
func Fn654(m *base.Module) int32 {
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
	g = *(*int32)(unsafe.Add(b, _consts[122]))
	if g != 0 {
		o = g
		goto b
	}
	L = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[123])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	N = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	if uint32(N) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4]))) = d + j
	O = *(*int32)(unsafe.Add(b, _consts[6]))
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
	*(*int32)(unsafe.Add(b, _consts[122])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(c)
	p = 4675884303349972992
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = p
	q = 4678167989000863744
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
	Fn646(m, a+432, a+272, a+256, a+240, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 4675364234350034944
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = v
	w = 4678169088512491520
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
	Fn646(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = z
	A = 4678170188024119296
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
	Fn646(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = D
	E = 4678171287535747072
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
	Fn646(m, a+432, a+128, a+112, a+96, 10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ai
	aj = *(*int64)(unsafe.Add(b, _consts[124]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aj
	ak = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ak
	Fn646(m, a+432, a+80, a+64, a+48, 2)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4625196817309499392
	V = *(*int32)(unsafe.Add(b, _consts[126]))
	if V != 0 {
		goto g
	}
	W = Fn653(m)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = I
	J = 4678097620256686080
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
	Fn646(m, a+432, a+32, a+16, a, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, _consts[122]))
	o = Z
b:
	m.G0 = a + 496
	return o
c:
	P = Fn1760(m, j, i)
	b = m.M
	c = P
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn656(m *base.Module) int32 {
	b := m.M
	var I, a, i, J, j, k, l, g, d, K, L, N, c, h, n, o int32
	var p, O, P, Q, R, S, T, U, q int32
	var r, s, t, V, W, X, u, e, v, Y, Z, aa, ab, w, x, y int64
	var f, z, ac, ad, A, B, C, D, ae, af, E, F, G, H, ag, ah int64
	_ = O
	I = m.G0
	a = I - 464
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, _consts[127]))
	if i != 0 {
		q = i
		goto b
	}
	J = *(*int32)(unsafe.Add(b, _consts[0]))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
	k = 7
	l = int32(*(*uint16)(unsafe.Add(b, uint32(j<<1)+uint32(_consts[3]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	if uint32(K) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))) = d + l
	L = *(*int32)(unsafe.Add(b, _consts[6]))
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
	*(*int32)(unsafe.Add(b, _consts[127])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	r = 4678184481675280384
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = t
	V = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = V
	W = *(*int64)(unsafe.Add(b, _consts[128]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	X = *(*int64)(unsafe.Add(b, _consts[129]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = r
	Fn646(m, a+416, a+256, a+240, a+224, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 4678185581186908160
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = u
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	v = 4678186680698535936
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
	aa = *(*int64)(unsafe.Add(b, _consts[130]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[131]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ab
	Fn649(m, a+416, a+208, a+192, a+176, a+160, 3)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = x
	y = 4678187780210163712
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = y
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	z = 4678188879721791488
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
	Fn649(m, a+416, a+144, a+128, a+112, a+96, 3)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = 4676172375396450304
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = B
	C = 4678191078745047040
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
	Fn646(m, a+416, a+80, a+64, a+48, 10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = 4676165778326683648
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = F
	G = 4678189979233419264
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
	Fn646(m, a+416, a+32, a+16, a, 10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, _consts[127]))
	q = U
b:
	m.G0 = a + 464
	return q
c:
	N = Fn1760(m, l, k)
	b = m.M
	c = N
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn676(m *base.Module) int32 {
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
	h = *(*int32)(unsafe.Add(b, _consts[132]))
	if h != 0 {
		p = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[3]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[4])))
	L = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5])))
	if uint32(L) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[4]))) = d + k
	N = *(*int32)(unsafe.Add(b, _consts[6]))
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
	*(*int32)(unsafe.Add(b, _consts[132])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(c)
	q = 4676258137303416832
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	r = 4678877174000779264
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
	Fn649(m, a+432, a+288, a+272, a+256, a+240, 3)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = w
	x = 4678878273512407040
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
	Fn646(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = A
	B = 4678879373024034816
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
	Fn646(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = 4678876074489151488
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	ae = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = af
	ag = *(*int64)(unsafe.Add(b, _consts[124]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ah
	Fn646(m, a+432, a+128, a+112, a+96, 2)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4625196817309499392
	T = *(*int32)(unsafe.Add(b, _consts[134]))
	if T != 0 {
		goto g
	}
	U = Fn675(m)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	G = 4678113013419474944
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
	Fn646(m, a+432, a+80, a+64, a+48, 10)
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
	ao = *(*int64)(unsafe.Add(b, _consts[130]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	ap = *(*int64)(unsafe.Add(b, _consts[131]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ap
	Fn646(m, a+432, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[132]))
	p = Y
b:
	m.G0 = a + 512
	return p
c:
	O = Fn1760(m, k, j)
	b = m.M
	c = O
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, u, v, X, Y, w, x, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, f, y, z, g, A, B, C, D, e int64
	var E, F, G, H, ap, aq, I, J, ar, as, K, at, au int64
	var av, b, aw, ax, ay, az, aA, aB, L, N, O, P, p, l, aC, aD int32
	var aE, q, h, Q, aF, aG, n, i, aH, r, R, S, s, T, j, aI int32
	var c, aJ, o, aK, U, V, t, aL, aM, aN, W, aO, aP, aQ, k int32
	var aR, aS, aT float64
	d = 0
	av = m.G0
	b = av - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != 32 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 6 {
		goto j
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 6 {
		goto k
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
k:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn531(m, b+272, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aA != 6 {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(aR) != 57280 {
		goto d
	}
	aB = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	O = 32
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[3]))))
	p = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(aC) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = l + P
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l)>>4)))) = uint8(O)
	q = l
m:
	h = L + q
	w = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = w
	x = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = w
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+34)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 32
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(q)
	n = aB
	i = L
n:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	aH = 0
	r = Fn727(m, b+128, b+112, aH)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	R = 96
	S = 1
	s = Fn727(m, b+R, b+80, S)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(i+r)+33)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(i+s)+33)) = uint8(n)
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	T = b + 208
	j = b + 64
	aI = m.G0
	c = aI - R
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(j)))
	o = aJ + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(o)+34)) = uint8(S)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	switch aK {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	g = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
e:
	A = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	Fn944(m, c+64, s, c)
	a = m.M
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(T))) = C
	m.G0 = c + 96
	if n == 0 {
		k = b + 256
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch V + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto r
	case 5:
		goto s
	default:
	}
	if V == 195 {
		goto g
	}
r:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn789(m, b+240, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = b + 240
c:
	at = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 288
	return
g:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn584(m, b+240, b+48, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	k = b + 240
	goto c
i:
	Fn1758(m, 42, 31576)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn641(m, b+256, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 1
	i = aG
	goto n
l:
	aE = Fn1760(m, P, O)
	a = m.M
	q = aE
	goto m
p:
	f = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
h:
	y = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	Fn944(m, c+64, r, c+48)
	a = m.M
	goto f
o:
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = am
	U = c + 80
	Fn943(m, U, c+32, r)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	Fn1052(m, U, c+16, s)
	a = m.M
	goto f
t:
	if f&4398046511104 != 0 {
		Fn1739(m, c+64, f)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
q:
	if g&4398046511104 != 0 {
		Fn1739(m, c+64, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
s:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+256))
	t = i + base.I32_trunc_sat_f64_u(aT)
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aM != 0 {
		goto v
	}
u:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
b:
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	k = b + 240
	goto c
v:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aN)))
	if e == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		W = b + 208
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
}
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bP = *(*int32)(unsafe.Add(a, _consts[12]))
	if bP != 0 {
		goto o
	}
	Fn1762(m)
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
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	if ce != 0 {
		goto q
	}
	Fn1762(m)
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+11)>>3))+uint32(_consts[113]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[3]))))
	Q = aB * 12
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(bZ) <= uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = v + aC
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	b1 = 195
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(v)>>4)))) = uint8(b1)
	x = v
	goto c
u:
	x = aA
	goto c
v:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bW
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	cQ = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(cQ) >> 20)
	bX = *(*int32)(unsafe.Add(a, _consts[116]))
	bY = Fn1732(m, bX, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = u + az
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(u)>>4)))) = uint8(ay)
	aA = u
	goto h
o:
	bQ = 0
	cM = *(*int64)(unsafe.Add(a, _consts[117]))
	cN = *(*int64)(unsafe.Add(a, _consts[118]))
	bd = cM + cN
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cO = *(*int64)(unsafe.Add(a, _consts[120]))
	if cO < 51 {
		am = ak
		goto x
	}
	cP = *(*int64)(unsafe.Add(a, _consts[121]))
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
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, bd)
	a = m.M
I:
	if uint32(k) < 8193 {
		goto J
	}
	bR = Fn1782(m, k, ay)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[113]))))
	bS = Fn1780(m, O)
	a = m.M
	if bS == 0 {
		goto v
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[3]))))
	P = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	bT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[12]))
	if b3 != 0 {
		goto K
	}
	Fn1762(m)
	a = m.M
	goto i
L:
	x = aF
	goto c
M:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	cV = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cV) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[116]))
	cc = Fn1732(m, cb, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = w + aE
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(w)>>4)))) = uint8(aD)
	aF = w
	goto j
K:
	b4 = 0
	cR = *(*int64)(unsafe.Add(a, _consts[117]))
	cS = *(*int64)(unsafe.Add(a, _consts[118]))
	bm = cR + cS
	an = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cT = *(*int64)(unsafe.Add(a, _consts[120]))
	if cT < 51 {
		ap = an
		goto O
	}
	cU = *(*int64)(unsafe.Add(a, _consts[121]))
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
	br = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, bm)
	a = m.M
Z:
	if uint32(l) < 8193 {
		goto aa
	}
	b5 = Fn1782(m, l, aD)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[113]))))
	b6 = Fn1780(m, R)
	a = m.M
	if b6 == 0 {
		goto M
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	S = R * 12
	w = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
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
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI+11)>>3))+uint32(_consts[113]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[3]))))
	V = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	co = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(co) <= uint32(z) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = z + aO
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	cq = 67
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(cq)
	d = z
	goto d
ak:
	d = aM
	goto d
al:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cl
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	c0 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(c0) >> 20)
	cm = *(*int32)(unsafe.Add(a, _consts[116]))
	cn = Fn1732(m, cm, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4]))) = y + aL
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(y)>>4)))) = uint8(aK)
	aM = y
	goto k
q:
	cf = 0
	cW = *(*int64)(unsafe.Add(a, _consts[117]))
	cX = *(*int64)(unsafe.Add(a, _consts[118]))
	bv = cW + cX
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cY = *(*int64)(unsafe.Add(a, _consts[120]))
	if cY < 51 {
		as = aq
		goto an
	}
	cZ = *(*int64)(unsafe.Add(a, _consts[121]))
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
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, bv)
	a = m.M
ay:
	if uint32(n) < 8193 {
		goto az
	}
	cg = Fn1782(m, n, aK)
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[113]))))
	ch = Fn1780(m, T)
	a = m.M
	if ch == 0 {
		goto al
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[3]))))
	U = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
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
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	if cs != 0 {
		goto aA
	}
	Fn1762(m)
	a = m.M
	goto l
aB:
	d = aR
	goto d
aC:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cz
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c5 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c5) >> 20)
	cA = *(*int32)(unsafe.Add(a, _consts[116]))
	cB = Fn1732(m, cA, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = i + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = A + aQ
	cx = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(A)>>4)))) = uint8(aP)
	aR = A
	goto m
aA:
	ct = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[117]))
	c2 = *(*int64)(unsafe.Add(a, _consts[118]))
	bE = c1 + c2
	at = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	c3 = *(*int64)(unsafe.Add(a, _consts[120]))
	if c3 < 51 {
		av = at
		goto aE
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[121]))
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
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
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
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, bE)
	a = m.M
aP:
	if uint32(o) < 8193 {
		goto aQ
	}
	cu = Fn1782(m, o, aP)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[113]))))
	cv = Fn1780(m, W)
	a = m.M
	if cv == 0 {
		goto aC
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[3]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	cw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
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
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn896(m, b+240, b+192, b+176, b+160)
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
	Fn795(m, b+320, b+144, b+128)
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
	Fn809(m, b+272, b+96, b+80)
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
	Fn807(m, b+256, b+32, b+16, 1512546099)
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
	Fn1758(m, 42, 5200)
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
	Fn694(m, b+320, b+112)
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
	Fn741(m, b+336, b)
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
	Fn807(m, b+256, b+64, b+48, -1892672149)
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
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn789(m, b+304, b+192, b+176)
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
	Fn794(m, b+320, b+64, b+48, b+32)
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
	Fn477(m, b+320, b+160)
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
	Fn855(m, b+240, b+16, b, l3, 0)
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
	Fn855(m, b+240, b+144, b+128, l3, j)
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
	Fn794(m, b+240, b+112, b+96, b+80)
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
func Fn776(m *base.Module) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[135]))
	g = *(*int32)(unsafe.Add(a, _consts[136]))
	if g <= c {
		d = -1
		goto c
	}
	x = *(*float64)(unsafe.Add(a, _consts[139]))
	if base.F64_eq(x, float64(0)) != 0 {
		goto e
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, _consts[140]))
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
	as = *(*float64)(unsafe.Add(a, _consts[139]))
	if base.F64_eq(as, float64(0)) != 0 {
		goto j
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, _consts[140]))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(at)+c<<1)+4)))
	d = ac
c:
	k = 1
	*(*int32)(unsafe.Add(a, _consts[137])) = k
	if d&-1024 != 55296 {
		e = d
		f = k
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[138]))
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
	av = *(*float64)(unsafe.Add(a, _consts[139]))
	if base.F64_eq(av, float64(0)) != 0 {
		goto k
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, _consts[140]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(aw)+n<<1)+4)))
	o = ak
l:
	if o&64512 != 56320 {
		e = d
		f = l
		goto a
	}
	v = 2
	*(*int32)(unsafe.Add(a, _consts[137])) = v
	e = d<<10 + o + -56613888
	f = v
a:
	*(*int32)(unsafe.Add(a, _consts[135])) = f + c
	w = e
m:
	m.G0 = b + 96
	return w
n:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = 4677948086675308544
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn749(m, c, b+32)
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
	z = *(*float64)(unsafe.Add(a, _consts[140]))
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
	ap = *(*float64)(unsafe.Add(a, _consts[139]))
	if base.F64_eq(ap, float64(0)) != 0 {
		goto o
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, _consts[140]))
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
	E = 4677942589117169664
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn749(m, c, b+16)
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
	*(*int32)(unsafe.Add(a, _consts[135])) = h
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
	*(*int32)(unsafe.Add(a, _consts[135])) = c
	R = Fn775(m)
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
	C = 4677935992047403008
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn749(m, c, b)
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
	ar = *(*float64)(unsafe.Add(a, _consts[140]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(ar)+j)+4)))
	u = Z
	goto p
j:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, _consts[140]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(au)+c)+4)))
	d = af
	goto c
k:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, _consts[140]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(ax)+n)+4)))
	o = an
	goto l
}
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn795(m, b+112, b+64, b+48)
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
	Fn616(m, l0, b+16, b)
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
	Fn802(m, b+128, b+80)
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
	Fn694(m, b+112, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn849(m, b+256, b+144)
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
	B = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(am) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = i + C
	an = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn1842(m, b+256, e, b)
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
	ap = Fn1760(m, C, 72)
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
	Fn789(m, b+208, b+128, b+112)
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
	Fn533(m, b+192, b+96, b+80)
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
	Fn807(m, b+256, b+64, b+48, -2091850227)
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
	Fn1842(m, b+256, e, b+16)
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
func Fn870(m *base.Module, l0 int32) int32 {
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
	aD = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	ae = 8
	aE = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	aL = *(*float64)(unsafe.Add(a, _consts[141]))
	W = int64(*(*uint32)(unsafe.Add(a, _consts[142])))
	A = Fn1863(m, b+80, b+64)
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
	*(*int64)(unsafe.Add(a, _consts[142])) = 1
	ai = 0
	aM = *(*float64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, _consts[141])) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	D = base.I32_trunc_sat_f64_u(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	E = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[3]))))
	s = E * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(aj) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = j + F
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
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
	l = Fn859(m, 8, 0)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c+d)))
	if av != 0 {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, _consts[143]))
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
	x = Fn859(m, S, S)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, _consts[143]))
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
	am = Fn1760(m, F, 72)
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
	Fn789(m, b+160, b+48, b+32)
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
	Fn1842(m, b+160, d, b+16)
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
	u = Fn866(m, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	P = l * 24
	aP = *(*float64)(unsafe.Add(a, _consts[143]))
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
func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1867(m, l0, b+32, base.I32_trunc_sat_f64_u(aZ), l4)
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
	as = Fn1850(m, b+64, b+48)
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
	aE = Fn1850(m, b+96, b+80)
	a = m.M
	if aE != 0 {
		e = B
		goto b
	}
E:
	ac = j + 1
	goto B
f:
	av = Fn1747(m, n)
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
	Fn807(m, l0, b+16, b, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto c
	}
n:
	return
}
func Fn1102(m *base.Module, l0 int32, l1 int32) {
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
func Fn1104(m *base.Module, l0 int32, l1 int32) {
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
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, q, X, Y, r, s, t, n, g, Z, aa, ab, f int32
	var h, u, ac, v, ad, o, w, x, ae, af, y, z, ag, A, ah, p int32
	var B, C, ai, D, aj, ak, al, am, an, E, F, ao, ap, aq, i, ar int32
	var as, at int32
	var j, au, av, aw, ax, ay, az, aA, aB, G, H, I, J, K, k, L int64
	var aC, aD, N, O, P, Q, R, l, S, T, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var c, d, a9 float64
	_ = as
	U = m.G0
	b = U - 2480
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+400)) < 131073 {
		goto e
	}
	Fn390(m, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch q + -67 {
	case 0:
		goto k
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	default:
	}
	if q == 195 {
		goto n
	}
l:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	Fn1867(m, b+384, b+144, 103880, 1288704)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if al == 6 {
		goto o
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn1165(m, b+352, b+128, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
b:
	m.G0 = b + 2480
	return
a:
	return
n:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	Fn598(m, l0, b+336, b+320, b+304)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	s = 72
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	n = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(Z) <= uint32(g) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = g + t
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(g)>>4)))) = uint8(s)
	f = g
q:
	h = Y + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	u = b + 288
	c = *(*float64)(unsafe.Add(a, uint32(u)))
	G = *(*int64)(unsafe.Add(a, uint32(u)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	k = J
g:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	y = af + f
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	if k == 0 {
		goto u
	}
	L = k
v:
	*(*int64)(unsafe.Add(a, uint32(y+ae)+16)) = L
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	z = b + 272
	d = *(*float64)(unsafe.Add(a, uint32(z)))
	N = *(*int64)(unsafe.Add(a, uint32(z)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	P = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(P) {
		goto x
	}
	Q = P
y:
	l = Q
h:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ai + f
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	if l == 0 {
		goto z
	}
	S = l
A:
	*(*int64)(unsafe.Add(a, uint32(D+8)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(f)
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn588(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn629(m, l0, b+192, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
p:
	ab = Fn1760(m, t, s)
	a = m.M
	f = ab
	goto q
c:
	k = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
r:
	if base.F64_ge(c, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
C:
	k = base.I64_extend_i32_u(x) | -2212217395085312
	goto g
s:
	J = 9221120237041090560
	goto t
i:
	ac = 0
	v = Fn1738(m, ac, 4)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	o = v + ad
	K = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(c, float64(0))
	if uint64(K) < 4294967296 {
		goto D
	}
	w = 2
E:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	x = v
	goto C
D:
	w = 1
	goto E
u:
	L = -2243003720663040
	goto v
d:
	l = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
w:
	if base.F64_ge(d, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
F:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
G:
	l = base.I64_extend_i32_u(C) | -2212217395085312
	goto h
x:
	Q = 9221120237041090560
	goto y
j:
	ag = 0
	A = Fn1738(m, ag, 4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	p = A + ah
	R = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(R) < 4294967296 {
		goto H
	}
	B = 2
I:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	C = A
	goto G
H:
	B = 1
	goto I
z:
	S = -2243003720663040
	goto A
J:
	aq = m.G0
	i = aq - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561770
	ar = *(*int32)(unsafe.Add(a, _consts[116]))
	as = Fn1732(m, ar, 33561788, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = base.I32_trunc_sat_f64_u(a9)
	F = *(*int32)(unsafe.Add(a, uint32(an+E)))
	if 1274 <= uint32(F) {
		goto J
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	ao = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[144])))
	m.T0[ao].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+352, base.I64_extend_i32_u(E)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, q, L, N, r, s, t, o, f, O, P, Q, e int32
	var g, u, R, v, S, p, w, x, T, U, y, V, W, X, Y, Z int32
	var z, A, aa, ab, ac, h, ad, ae, af int32
	var i, j, ag, ah, ai, aj, ak, al, B, C, D, E, F, k, G, H int64
	var l, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, c, az int64
	var aA, aB, aC, aD, aE, n, aF, aG, aH, aI int64
	var d, aJ float64
	_ = ae
	I = m.G0
	b = I - 2512
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+416)) < 131073 {
		goto d
	}
	Fn390(m, b+416)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch q + -67 {
	case 0:
		goto h
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto j
	default:
	}
	if q == 195 {
		goto k
	}
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn1867(m, b+400, b+128, 103880, 1288776)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if X == 6 {
		goto l
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn1158(m, b+320, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
b:
	m.G0 = b + 2512
	return
a:
	return
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	Fn598(m, l0, b+304, b+288, b+272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
j:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	s = 72
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	o = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	O = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(O) <= uint32(f) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = f + t
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(f)>>4)))) = uint8(s)
	e = f
n:
	g = N + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	u = b + 256
	d = *(*float64)(unsafe.Add(a, uint32(u)))
	B = *(*int64)(unsafe.Add(a, uint32(u)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto c
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto p
	}
	E = D
q:
	k = E
f:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	y = U + e
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	if k == 0 {
		goto r
	}
	G = k
s:
	*(*int64)(unsafe.Add(a, uint32(y+T)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(e)
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	Fn588(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	Fn629(m, l0, b+176, b+160, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
m:
	Q = Fn1760(m, t, s)
	a = m.M
	e = Q
	goto n
c:
	k = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
o:
	if base.F64_ge(d, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
t:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
u:
	k = base.I64_extend_i32_u(x) | -2212217395085312
	goto f
p:
	E = 9221120237041090560
	goto q
g:
	R = 0
	v = Fn1738(m, R, 4)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	p = v + S
	F = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(F) < 4294967296 {
		goto v
	}
	w = 2
w:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	x = v
	goto u
v:
	w = 1
	goto w
r:
	G = -2243003720663040
	goto s
x:
	ac = m.G0
	h = ac - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561770
	ad = *(*int32)(unsafe.Add(a, _consts[116]))
	ae = Fn1732(m, ad, 33561788, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	z = base.I32_trunc_sat_f64_u(aJ)
	A = *(*int32)(unsafe.Add(a, uint32(Z+z)))
	if 1274 <= uint32(A) {
		goto x
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	aa = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[144])))
	m.T0[aa].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+320, base.I64_extend_i32_u(z)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1758(m, 42, 0)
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
	Fn1761(m, 33561643)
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
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	if B == ag {
		goto e
	}
	if uint32(h) < uint32(B) {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
	C = int32(uint32(h) >> 5)
	D = ah + C&134217472 + C&224
	aV = *(*int64)(unsafe.Add(a, uint32(D)))
	aW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aW^-1) == 0 {
		goto e
	}
u:
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn1758(m, 42, 0)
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
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	if F == al {
		goto f
	}
	if uint32(i) < uint32(F) {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	G = int32(uint32(i) >> 5)
	H = am + G&134217472 + G&224
	aZ = *(*int64)(unsafe.Add(a, uint32(H)))
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(a0^-1) == 0 {
		goto f
	}
y:
	an = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn1756(m, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto c
j:
	aq = 0
	j = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = j + 1
	ar = *(*int32)(unsafe.Add(a, _consts[69]))
	if j < ar {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	as = 0
	J = *(*int32)(unsafe.Add(a, _consts[66]))
	t = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = k
	K = k
z:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[70]))
	L = Fn386(m, au, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = L
	if L != 0 {
		goto l
	}
	Fn983(m)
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
	av = *(*int32)(unsafe.Add(a, _consts[70]))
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
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[145])) = aD
	a9 = *(*int64)(unsafe.Add(a, _consts[146]))
	ba = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[146])) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a9
	bb = *(*int64)(unsafe.Add(a, _consts[147]))
	bc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[147])) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bb
	aE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[148])) = aE
	o = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if o == aC {
		goto g
	}
	aF = 0
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	if T == aF {
		goto g
	}
	if uint32(o) < uint32(T) {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[14]))
	U = int32(uint32(o) >> 5)
	V = aG + U&134217472 + U&224
	bd = *(*int64)(unsafe.Add(a, uint32(V)))
	be = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(be^-1) == 0 {
		goto g
	}
E:
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(o)>>9)))) = uint8(aI)
g:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	bf = *(*int64)(unsafe.Add(a, _consts[75]))
	if bf != 38 {
		goto F
	}
	aJ = 0
	aS = *(*float64)(unsafe.Add(a, _consts[74]))
	if base.I32_trunc_sat_f64_u(aS) == aJ {
		x = 1
		goto d
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bg = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	Fn1756(m, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto c
G:
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	x = aB
	goto d
a:
	aB = Fn1877(m, c)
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
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	if Q == ax {
		goto a
	}
	if uint32(n) < uint32(Q) {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	R = int32(uint32(n) >> 5)
	S = ay + R&134217472 + R&224
	a7 = *(*int64)(unsafe.Add(a, uint32(S)))
	a8 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(a8^-1) == 0 {
		goto a
	}
H:
	az = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn22(m, v, X)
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
func Fn1757(m *base.Module) {
	a := m.M
	var p, ab, b, B, C, D, E, F, ac, ad, G, f, s, H, q, h int32
	var ae, af, r, t, ag, ah, ai, I, e, aj, u, ak, al, am, J, an int32
	var K, ao, ap, v, k, aq, ar, l, L, N, O, P, as, Q, R, w int32
	var S, T, at, x, au, av, aw, ax, ay, az, aA, aB int32
	var U, V, W, d, i, aC, aD, g, X, aE, aF, aG, aH, aI, aJ, aK int64
	var n, y int64
	var Y, Z, aa, c, z, aL, aM, j, aN, aO, aP, o, A float64
	_, _, _, _, _ = ae, aj, an, ay, aB
	p = 0
	ab = m.G0
	b = ab - 128
	m.G0 = b
	B = -1
	U = 0
	Y = float64(0)
	C = p
	D = p
	E = p
	F = p
i:
	if B == 1 {
		goto j
	}
	ac = 0
	V = *(*int64)(unsafe.Add(a, _consts[75]))
	Z = *(*float64)(unsafe.Add(a, _consts[74]))
	ad = *(*int32)(unsafe.Add(a, _consts[147]))
	if ad == ac {
		y = V
		A = Z
		goto b
	}
	G = 0
	W = V
	aa = Z
	f = b + 56
k:
	s = G
	d = W
	c = aa
	H = D
	q = E
	h = F
e:
	switch s {
	case 0:
		goto l
	default:
	}
	if H != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	aG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn839(m, b+32, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto n
	}
	n = d
	o = c
c:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = q
	aA = *(*int32)(unsafe.Add(a, _consts[147]))
	if aA == az {
		y = n
		A = o
		goto b
	}
	s = 0
	d = n
	c = o
	goto e
b:
	aB = 0
	*(*int64)(unsafe.Add(a, _consts[75])) = y
	*(*float64)(unsafe.Add(a, _consts[74])) = A
	m.G0 = b + 128
	return
j:
	G = 1
	W = U
	aa = Y
	f = C
	goto k
m:
	if d != 38 {
		n = d
		o = c
		goto c
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		n = 38
		o = c
		goto c
	}
	ay = 0
	aK = *(*int64)(unsafe.Add(a, _consts[75]))
	aP = *(*float64)(unsafe.Add(a, _consts[74]))
	n = aK
	o = aP
	goto c
n:
	as = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if as == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = L + e*164
	P = b + 28
	if P == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	s = 1
	H = 0
	q = e
	h = N
	goto e
s:
	v = K
t:
	if v != 0 {
		goto u
	}
	k = 8
v:
	if k <= e {
		v = k
		goto t
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	l = Fn386(m, ar, k*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = l
	if l == aq {
		goto q
	}
	L = l
	N = l
	goto f
l:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[148]))
	z = float64(0)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, _consts[146]))
	t = r + base.I32_trunc_sat_f64_u(aL)
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ag) < 6 {
		j = z
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ah) < 6 {
		j = z
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(r+ai)+40))
	if i == 0 {
		j = z
		goto a
	}
	if 18444492273895866367 < uint64(i) {
		goto w
	}
	j = base.F64_reinterpret_i64(i)
a:
	e = *(*int32)(unsafe.Add(a, _consts[66]))
	if af+base.I32_trunc_sat_f64_s(j) < e {
		y = d
		A = c
		goto b
	}
	aj = 0
	aC = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aN = *(*float64)(unsafe.Add(a, uint32(b)+64))
	u = r + base.I32_trunc_sat_f64_u(aN)
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ak) < 5 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(al) <= 4 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(r+am)+32))
	if g != 0 {
		goto x
	}
g:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
d:
	an = 0
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[147])) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[146])) = aF
	*(*int32)(unsafe.Add(a, _consts[66])) = e + 1
	K = *(*int32)(unsafe.Add(a, _consts[69]))
	if K <= e {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, _consts[70]))
	L = ao
	N = h
	goto f
w:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
		I = b + 80
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		aM = *(*float64)(unsafe.Add(a, uint32(b)+80))
		j = aM
		goto a
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a
x:
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
		J = b + 48
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
u:
	k = v << 1
	goto v
r:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Q = int32(aI)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 28
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if T == 0 {
		goto h
	}
	if S == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == S {
		goto y
	}
	x = 0
z:
	if x != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+124))
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
		aO = *(*float64)(unsafe.Add(a, uint32(b)+104))
		av = *(*int32)(unsafe.Add(a, uint32(b)+100))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
		B = x
		U = aJ
		Y = aO
		C = au
		D = R
		E = av
		F = aw
		goto i
	}
	Fn22(m, w, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	x = T
	goto z
}
func Fn1773(m *base.Module, l0 float64, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(bd) <= uint32(b) {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[14]))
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
	S = *(*int32)(unsafe.Add(a, _consts[85]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[89]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(b) < uint32(bi) {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, _consts[88]))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+int32(uint32(b)>>3)&536870910))))
	Fn451(m, bk)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = bt + q
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bu != c&255 {
		goto y
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[86]))
	bx = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[86])) = bw | bx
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
	bI = Fn1789(m, b)
	a = m.M
	if bI == 0 {
		goto a
	}
C:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0 | e
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = bK | S
	af = *(*int32)(unsafe.Add(a, _consts[89]))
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
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(b) < uint32(bL) {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*uint16)(unsafe.Add(a, uint32(bM+int32(uint32(b)>>3)&536870910))) = uint16(af)
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = 3
	ai = bP + o<<(uint(ah)%32) + p<<(uint(ah)%32)
	cD = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cD | e
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[91]))
	h = *(*int32)(unsafe.Add(a, _consts[90]))
	bS = *(*int32)(unsafe.Add(a, _consts[149]))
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
	y = Fn386(m, aj, x<<3)
	a = m.M
	if y == 0 {
		goto I
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = x
	*(*int32)(unsafe.Add(a, _consts[91])) = y
	bU = *(*int32)(unsafe.Add(a, _consts[90]))
	ak = y
	z = bU
F:
	*(*int32)(unsafe.Add(a, _consts[90])) = z + 1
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
	T = *(*int32)(unsafe.Add(a, _consts[150]))
	if T == bl {
		goto b
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn451(m, bp)
	a = m.M
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[150]))
	bs = *(*int32)(unsafe.Add(a, _consts[151]))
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
	by = Fn1789(m, b)
	a = m.M
	if by == 0 {
		goto a
	}
L:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[86]))
	bB = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[86])) = bA | bB
	bC = Fn1803(m, b, c)
	a = m.M
	if bC == bz {
		goto a
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = 3
	ab = bE + o<<(uint(aa)%32) + p<<(uint(aa)%32)
	cC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cC | e
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(c)
	ac = *(*int32)(unsafe.Add(a, _consts[91]))
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	bF = *(*int32)(unsafe.Add(a, _consts[149]))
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
	v = Fn386(m, ac, u<<3)
	a = m.M
	if v == 0 {
		goto P
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = u
	*(*int32)(unsafe.Add(a, _consts[91])) = v
	bH = *(*int32)(unsafe.Add(a, _consts[90]))
	ad = v
	w = bH
M:
	*(*int32)(unsafe.Add(a, _consts[90])) = w + 1
	ae = ad + w<<3
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ae))) = b
	return
P:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	u = g << 1
	goto O
Q:
	ag = 33729912
	Fn452(m, ag, b)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn452(m, ag, bN)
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
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	x = h << 1
	goto H
f:
	cd = 0
	j = *(*int32)(unsafe.Add(a, _consts[152]))
	if j == cd {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, _consts[153]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[89]))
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
	cj = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(b) < uint32(cj) {
		goto U
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[88]))
	aO = cl + int32(uint32(b)>>3)&536870910
	if aM == ck {
		goto V
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	Fn451(m, cm)
	a = m.M
h:
	if D == 0 {
		goto a
	}
	cw = 0
	aW = *(*int32)(unsafe.Add(a, _consts[91]))
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	cx = *(*int32)(unsafe.Add(a, _consts[149]))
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
	I = Fn386(m, aW, H<<3)
	a = m.M
	if I == 0 {
		goto z
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = H
	*(*int32)(unsafe.Add(a, _consts[91])) = I
	cz = *(*int32)(unsafe.Add(a, _consts[90]))
	J = cz
	aX = I
W:
	*(*int32)(unsafe.Add(a, _consts[90])) = J + 1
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
	bV = Fn1789(m, b)
	a = m.M
	if bV != 0 {
		goto f
	}
	goto a
Z:
	bW = 0
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	an = int32(uint32(b) >> 5)
	cE = *(*int64)(unsafe.Add(a, uint32(am+an&67108608+an&224)))
	if int64(uint64(cE)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, _consts[154]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(ap) <= uint32(b) {
		aw = b3
		goto l
	}
	l = base.I64_extend_i32_u(ap) - base.I64_extend_i32_u(b)
	goto k
ac:
	b1 = *(*int32)(unsafe.Add(a, _consts[155]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+A*12)+8))
	ao = b2 << 13
	goto ad
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[155]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[154]))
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
	av = *(*int32)(unsafe.Add(a, _consts[12]))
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
	cb = *(*int32)(unsafe.Add(a, _consts[155]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+C*12)+8))
	au = cc << 13
	goto ak
ai:
	b9 = *(*int32)(unsafe.Add(a, _consts[155]))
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
	ce = *(*int32)(unsafe.Add(a, _consts[156]))
	if ce<<1 < j {
		aC = j
		goto ap
	}
	Fn1794(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, _consts[152]))
	aC = cf
ap:
	aD = *(*int32)(unsafe.Add(a, _consts[153]))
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
	ch = *(*int32)(unsafe.Add(a, _consts[156]))
	aL = 1
	*(*int32)(unsafe.Add(a, _consts[156])) = ch + aL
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
	aV = 33729912
	Fn452(m, aV, b)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn452(m, aV, cv)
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
	aP = *(*int32)(unsafe.Add(a, _consts[150]))
	if aP == cn {
		goto c
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn451(m, cr)
	a = m.M
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[150]))
	cu = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn1780(m *base.Module, l0 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if al == 0 {
		goto f
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[155]))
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
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if uint32(z) <= uint32(y) {
		j = y
		f = z
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[3]))))
	br = *(*int32)(unsafe.Add(a, _consts[14]))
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
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157]))) = f
	by = 0
	co = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, _consts[118])) = co + base.I64_extend_i32_u(f-j)
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = 0
	az = 1
	D = x << 13
	bz = *(*int32)(unsafe.Add(a, _consts[155]))
	k = bz + x*12
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	aA = b << (uint(az) % 32)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[158]))))
	P = Fn1778(m, D, b, bA, E, ay)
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
	aK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159])))
	if aK == 0 {
		goto l
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[154]))
	bJ = *(*int32)(unsafe.Add(a, _consts[155]))
	aL = aK
	l = bI
	n = bJ
m:
	o = aL + -1
	p = n + o*12
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159]))) = bK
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
	bP = *(*int32)(unsafe.Add(a, _consts[155]))
	q = bP + o*12
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	aO = b << (uint(aN) % 32)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[158]))))
	W = Fn1778(m, G, b, bQ, H, bO)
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
	bY = *(*int32)(unsafe.Add(a, _consts[154]))
	bZ = *(*int32)(unsafe.Add(a, _consts[155]))
	J = bY
	K = bZ
b:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159])))
	if aY != 0 {
		aL = aY
		l = J
		n = K
		goto m
	}
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))))
	c = Fn1767(m, ac)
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
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	if uint32(h) <= uint32(e) {
		j = e
		f = h
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[155]))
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
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[161]))))
	bx = *(*int32)(unsafe.Add(a, _consts[14]))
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
	cm = *(*int64)(unsafe.Add(a, uint32(bw<<3+33716352+int32(uint32(i-ar<<9&268434944)>>3)&536870904)))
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
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[3]))))
	Q = 4
	aB = 1
	aC = Fn1778(m, D, b, P+int32(uint32(bB)>>(uint(Q)%32)), E, aB)
	a = m.M
	R = b * 12
	aD = P<<(uint(Q)%32) + D
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[157]))) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = aD
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5]))) = aC<<(uint(Q)%32) + D
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if aE&aB != 0 {
		aI = az
		goto v
	}
	aF = 1
	bC = aE | aF
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bC)
	bD = 0
	aG = *(*int32)(unsafe.Add(a, _consts[162]))
	F = *(*int32)(unsafe.Add(a, _consts[163]))
	bE = *(*int32)(unsafe.Add(a, _consts[164]))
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
	*(*int32)(unsafe.Add(a, _consts[164])) = S
	bF = 0
	T = Fn386(m, aG, S<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[162])) = T
	if T == bF {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, _consts[163]))
	U = bG
	aH = T
w:
	*(*int32)(unsafe.Add(a, _consts[163])) = U + 1
	*(*int32)(unsafe.Add(a, uint32(aH+U<<2))) = x
	aI = aF
v:
	aJ = aI
	goto k
z:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = F << 1
	goto y
n:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[3]))))
	X = 4
	aP = 1
	aQ = Fn1778(m, G, b, W+int32(uint32(bR)>>(uint(X)%32)), H, aP)
	a = m.M
	Y = b * 12
	aR = W<<(uint(X)%32) + G
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[157]))) = aR
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = aR
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))) = aQ<<(uint(X)%32) + G
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if aS&aP != 0 {
		aW = aN
		goto A
	}
	aT = 1
	bS = aS | aT
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bS)
	bT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[162]))
	I = *(*int32)(unsafe.Add(a, _consts[163]))
	bU = *(*int32)(unsafe.Add(a, _consts[164]))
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
	*(*int32)(unsafe.Add(a, _consts[164])) = Z
	bV = 0
	aa = Fn386(m, aU, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[162])) = aa
	if aa == bV {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, _consts[163]))
	ab = bW
	aV = aa
B:
	*(*int32)(unsafe.Add(a, _consts[163])) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(aV+ab<<2))) = o
	aW = aT
A:
	aX = aW
	goto o
E:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Z = I << 1
	goto D
p:
	aZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[155]))
	a0 = c * 12
	r = b0 + a0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aZ)
	ad = 1
	a1 = b << (uint(ad) % 32)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(b1)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(s)
	b2 = *(*int32)(unsafe.Add(a, _consts[154]))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[155]))
	u = b3 + L
	*(*int32)(unsafe.Add(a, uint32(u+20))) = c
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(u+15))) = uint8(b)
	a6 = 8
	*(*uint8)(unsafe.Add(a, uint32(u+14))) = uint8(a6)
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(s)
	b4 = *(*int32)(unsafe.Add(a, _consts[154]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+c+t+ae))) = uint8(ae)
	b5 = *(*int32)(unsafe.Add(a, _consts[155]))
	v = b5 + L
	*(*int32)(unsafe.Add(a, uint32(v+32))) = c
	*(*uint16)(unsafe.Add(a, uint32(v+28))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(v+27))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(v+26))) = uint8(a6)
	a7 = 24
	*(*uint16)(unsafe.Add(a, uint32(v+a7))) = uint16(s)
	b6 = *(*int32)(unsafe.Add(a, _consts[154]))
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
	b8 = *(*int32)(unsafe.Add(a, _consts[155]))
	bb = ba + c
	w = b8 + bb*12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(b7)
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(b)
	b9 = 8
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(b9)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(s)
	ca = *(*int32)(unsafe.Add(a, _consts[154]))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(ca+bb))) = uint8(cb)
e:
	af = c << 13
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = af
	ag = 1
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(ag)%32))+uint32(_consts[165]))))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = cc*s + af
	cd = *(*int32)(unsafe.Add(a, _consts[155]))
	bc = cd + a0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2)))
	if bd&ag != 0 {
		bh = ag
		goto d
	}
	ce = bd | 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+2)) = uint8(ce)
	cf = 0
	be = *(*int32)(unsafe.Add(a, _consts[162]))
	N = *(*int32)(unsafe.Add(a, _consts[163]))
	cg = *(*int32)(unsafe.Add(a, _consts[164]))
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
	*(*int32)(unsafe.Add(a, _consts[164])) = ah
	ch = 0
	ai = Fn386(m, be, ah<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[162])) = ai
	if ai == ch {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, _consts[163]))
	aj = ci
	bf = ai
J:
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[163])) = aj + bg
	*(*int32)(unsafe.Add(a, uint32(bf+aj<<2))) = c
	return bg
G:
	a3 = ac
	goto H
K:
	ah = N << 1
	goto L
}
func Fn1810(m *base.Module, l0 int32) int32 {
	a := m.M
	var bu, b, bv, ad, ae, af, u, bw, bx, ag, by, bz, D, bA, bB, bC int32
	var E, bD, bE, ah, bF, bG, bH, bI, bJ, ai, k, bK, bL, aj, l, F int32
	var bM, G, n, H, ak, v, w, al, bN, bO, I, am, o, x, J, bP int32
	var an, K, ao, p, y, ap, bQ, L, q, N, f, bR, aq, ar, as, at int32
	var au, av, aw, ax, bS, O, ay, bT, bU, c, P, Q, g, bV, az, aA int32
	var aB, aC, aD, aE, aF, aG, bW, R, aH, bX, bY, h, S, aI, aJ, bZ int32
	var T, b0, z, b1, aK, b2, b3, b4, A, b5, b6, b7, b8, b9, aL, aM int32
	var i, ca, aN, aO, aP, aQ, aR, aS, aT, aU, cb, U, aV, cc, cd, j int32
	var V, aW, r, B, aX, aY, ce, aZ, cf, a0, cg, ch, a1, ci, a2, a3 int32
	var cj, W int32
	var ck, s, cl, cm, a4, cn, d, co, a5, a6, X, a7, a8, a9, ba, bb int64
	var cp, bc, cq, cr, Y, bd, be, bf, bg, bh, cs, bi, ct, cu, bj, cv int64
	var cw, cx, Z, bk, bl, bm, bn, bo, cy, bp, cz, cA int64
	var bq, cB, br, e, C, aa, t, bs, ab, ac, bt, cC, cD float64
	_, _ = ce, ci
	bu = m.G0
	b = bu - 64
	m.G0 = b
	if l0 < 1 {
		goto i
	}
	bv = 0
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = int32(uint32(l0) >> 5)
	ck = *(*int64)(unsafe.Add(a, uint32(ad+ae&67108608+ae&224)))
	af = int32(uint32(l0) >> 4)
	s = int64(1) << (uint(base.I64_extend_i32_u(af)) % 64)
	if ck&s == 0 {
		W = bv
		goto e
	}
	u = ad + int32(uint32(l0)>>8)&8388604<<3
	cl = *(*int64)(unsafe.Add(a, uint32(u)))
	if cl&s == 0 {
		goto f
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[85]))
	if bx == bw {
		goto y
	}
	cm = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if cm&s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if a4&s != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a4 | s
f:
	ag = 0
	by = *(*int32)(unsafe.Add(a, _consts[12]))
	if by == ag {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, _consts[154]))
	D = int32(uint32(l0) >> 13)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+D))))
	switch bA + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
d:
	bJ = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	bK = *(*int32)(unsafe.Add(a, _consts[85]))
	if bK == bJ {
		w = ag
		goto B
	}
	bL = 0
	aj = *(*int32)(unsafe.Add(a, _consts[166]))
	if uint32(k) < uint32(aj) {
		goto C
	}
	l = aj
D:
	if uint32(k) < uint32(l) {
		goto E
	}
	F = k
F:
	bM = *(*int32)(unsafe.Add(a, _consts[14]))
	G = l0 + l<<4 + ai + 16
	n = l
G:
	if F != n {
		goto H
	}
	v = F
j:
	*(*int32)(unsafe.Add(a, _consts[166])) = v
	w = v
B:
	if uint32(k) <= uint32(w) {
		goto i
	}
	al = 0
I:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	I = l0 + w<<4 + 16
	am = k - w
	o = bN
	x = bO
J:
	J = x + I
	d = *(*int64)(unsafe.Add(a, uint32(J+-8)))
	if 18444492273895866367 < uint64(d) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	bq = base.F64_reinterpret_i64(d)
	p = bP
	y = 1
	C = bq
	aa = bq
k:
	ap = base.I32_trunc_sat_f64_s(aa)
	if ap < 1 {
		L = p
		q = y
		t = C
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(ap) < uint32(bQ) {
		Q = p
		goto L
	}
	L = p
	q = y
	t = C
l:
	N = 1
	if uint32(q) < 3 {
		c = N
		goto a
	}
	if q != 4 {
		bs = t
		goto M
	}
	if base.F64_lt(t, float64(2.251799813685248e+15)) != 0 {
		c = N
		goto a
	}
	bs = base.F64_add(t, float64(-2.251799813685248e+15))
M:
	f = base.I32_trunc_sat_f64_s(bs)
	if f == 0 {
		c = N
		goto a
	}
	if f < 1 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bR) <= uint32(f) {
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[152]))
	if ar == aq {
		c = aq
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[153]))
	au = ar + -1
	X = base.I64_extend_i32_u(f)<<8 | base.I64_extend_i32_u(q&255) | int64(-9223372036854775807-1)
	a7 = 33
	a8 = (int64(uint64(X)>>(uint(a7)%64)) ^ X) * -49064778989728563
	av = au & base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64))^a8)
	a9 = *(*int64)(unsafe.Add(a, uint32(at+av<<3)))
	if a9 == 0 {
		c = as
		goto a
	}
	aw = av
	ba = a9
N:
	if ba != X {
		goto O
	}
	P = 1
n:
	if P == 0 {
		r = o
		B = x
		goto g
	}
	Q = L
L:
	if Q == 0 {
		r = o
		B = x
		goto g
	}
	ab = base.F64_convert_i32_u(Q)
	g = base.I32_trunc_sat_f64_s(ab)
	if g == 0 {
		h = 1
		goto b
	}
	if g < 1 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bV) <= uint32(g) {
		goto o
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[152]))
	if aA == az {
		h = az
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[153]))
	aD = aA + -1
	Y = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bd = 33
	be = (int64(uint64(Y)>>(uint(bd)%64)) ^ Y) * -49064778989728563
	aE = aD & base.I32_wrap_i64(int64(uint64(be)>>(uint(bd)%64))^be)
	bf = *(*int64)(unsafe.Add(a, uint32(aC+aE<<3)))
	if bf == 0 {
		h = aB
		goto b
	}
	aF = aE
	bg = bf
P:
	if bg != Y {
		goto Q
	}
	S = 1
p:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = ab
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	cv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	aI = b + 16
	aJ = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[89]))
	T = *(*int32)(unsafe.Add(a, _consts[88]))
	if T == aJ {
		goto h
	}
	ac = *(*float64)(unsafe.Add(a, uint32(aI)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if b0 != 4 {
		bt = ac
		goto R
	}
	if base.F64_lt(ac, float64(2.251799813685248e+15)) != 0 {
		z = 0
		goto S
	}
	bt = base.F64_add(ac, float64(-2.251799813685248e+15))
R:
	z = base.I32_trunc_sat_f64_s(bt)
S:
	b1 = 0
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(z) < uint32(aK) {
		A = b1
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(b3) <= uint32(z) {
		A = b2
		goto q
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(T+int32(uint32(z)>>3)&536870910))))
	A = b4
q:
	*(*int32)(unsafe.Add(a, _consts[89])) = A
	if uint32(aJ) < uint32(aK) {
		goto h
	}
	if A != 0 {
		goto h
	}
	b5 = 0
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(T+b5))))
	*(*int32)(unsafe.Add(a, _consts[89])) = b6
h:
	cC = *(*float64)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1773(m, cC, b7)
	a = m.M
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[88]))
	if b9 == b8 {
		goto T
	}
	Fn1808(m)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, _consts[89])) = bZ
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if S != 0 {
		r = o
		B = aL
		goto g
	}
	aM = 1
	i = base.I32_trunc_sat_f64_s(ab)
	if i == 0 {
		j = aM
		goto c
	}
	if i < 1 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(ca) <= uint32(i) {
		goto r
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[152]))
	if aO == aN {
		j = aN
		goto c
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[153]))
	aR = aO + -1
	Z = base.I64_extend_i32_u(i)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bk = 33
	bl = (int64(uint64(Z)>>(uint(bk)%64)) ^ Z) * -49064778989728563
	aS = aR & base.I32_wrap_i64(int64(uint64(bl)>>(uint(bk)%64))^bl)
	bm = *(*int64)(unsafe.Add(a, uint32(aQ+aS<<3)))
	if bm == 0 {
		j = aP
		goto c
	}
	aT = aS
	bn = bm
U:
	if bn != Z {
		goto V
	}
	V = 1
s:
	if V != 0 {
		goto W
	}
	aW = o
X:
	r = aW
	B = aL
g:
	aX = am + -1
	if aX != 0 {
		I = I + 16
		am = aX
		o = r
		x = B
		goto J
	}
	if r == 0 {
		W = al
		goto e
	}
t:
	aY = *(*int32)(unsafe.Add(a, _consts[90]))
	if aY < 1 {
		goto Y
	}
	ce = 0
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, _consts[90])) = aZ
	cf = *(*int32)(unsafe.Add(a, _consts[91]))
	a0 = cf + aZ<<3
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Fn1772(m, cg, ch)
	a = m.M
	goto t
e:
	m.G0 = b + 64
	return W
i:
	W = 0
	goto e
u:
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	bI = 252
	*(*uint8)(unsafe.Add(a, uint32(bH+af))) = uint8(bI)
	goto d
A:
	if l0&8191 != 0 {
		goto d
	}
	goto u
z:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[155]))
	E = bC + D*12
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bD&8 == bB {
		ah = D
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ah = bE
Z:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bG = base.I32_rem_u_s(l0-ah<<13, bF)
	if bG == 0 {
		goto u
	}
	goto d
C:
	l = bL
	goto D
E:
	F = l
	goto F
aa:
	v = n
	goto j
H:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 1 {
		v = n
		goto j
	}
	ak = int32(uint32(H) >> 5)
	cn = *(*int64)(unsafe.Add(a, uint32(bM+ak&67108608+ak&224)+16))
	if int64(uint64(cn)>>(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&1 == 0 {
		G = G + 16
		n = n + 1
		goto G
	}
	goto aa
K:
	if d&4398046511104 == 0 {
		goto ab
	}
	an = b + 48
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+48))
	a6 = co
	e = cB
ac:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = base.I32_wrap_i64(a6)
	if ao == 4 {
		goto ad
	}
	p = K
	y = ao
	C = e
	aa = e
	goto k
ab:
	a5 = int64(uint64(d)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	br = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = br
	a6 = a5
	e = br
	goto ac
ad:
	if base.F64_lt(e, float64(2.251799813685248e+15)) != 0 {
		L = K
		q = 4
		t = e
		goto l
	}
	p = K
	y = 4
	C = e
	aa = base.F64_add(e, float64(-2.251799813685248e+15))
	goto k
a:
	P = c
	goto n
m:
	bS = *(*int32)(unsafe.Add(a, _consts[14]))
	O = bS + int32(uint32(f)>>5)&134217696
	cp = *(*int64)(unsafe.Add(a, uint32(O)))
	ay = int32(uint32(f) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(ay)) % 64)
	if cp&bc == 0 {
		c = 0
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[85]))
	if bU == bT {
		goto v
	}
	cq = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if base.B2i32(cq&bc == 0) == 0 {
		goto v
	}
	P = 1
	goto n
O:
	ax = (aw + 1) & au
	bb = *(*int64)(unsafe.Add(a, uint32(at+ax<<3)))
	if base.B2i32(bb == 0) == 0 {
		aw = ax
		ba = bb
		goto N
	}
	c = as
	goto a
v:
	cr = *(*int64)(unsafe.Add(a, uint32(O)+8))
	c = base.I32_wrap_i64(int64(uint64(cr)>>(uint(base.I64_extend_i32_u(ay&63))%64))) & 1
	goto a
b:
	S = h
	goto p
o:
	bW = *(*int32)(unsafe.Add(a, _consts[14]))
	R = bW + int32(uint32(g)>>5)&134217696
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	aH = int32(uint32(g) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aH)) % 64)
	if cs&bi == 0 {
		h = 0
		goto b
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[85]))
	if bY == bX {
		goto w
	}
	ct = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(ct&bi == 0) == 0 {
		goto w
	}
	S = 1
	goto p
Q:
	aG = (aF + 1) & aD
	bh = *(*int64)(unsafe.Add(a, uint32(aC+aG<<3)))
	if base.B2i32(bh == 0) == 0 {
		aF = aG
		bg = bh
		goto P
	}
	h = aB
	goto b
w:
	cu = *(*int64)(unsafe.Add(a, uint32(R)+8))
	h = base.I32_wrap_i64(int64(uint64(cu)>>(uint(base.I64_extend_i32_u(aH&63))%64))) & 1
	goto b
c:
	V = j
	goto s
r:
	cb = *(*int32)(unsafe.Add(a, _consts[14]))
	U = cb + int32(uint32(i)>>5)&134217696
	cy = *(*int64)(unsafe.Add(a, uint32(U)))
	aV = int32(uint32(i) >> 4)
	bp = int64(1) << (uint(base.I64_extend_i32_u(aV)) % 64)
	if cy&bp == 0 {
		j = 0
		goto c
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[85]))
	if cd == cc {
		goto x
	}
	cz = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(cz&bp == 0) == 0 {
		goto x
	}
	V = 1
	goto s
V:
	aU = (aT + 1) & aR
	bo = *(*int64)(unsafe.Add(a, uint32(aQ+aU<<3)))
	if base.B2i32(bo == 0) == 0 {
		aT = aU
		bn = bo
		goto U
	}
	j = aP
	goto c
x:
	cA = *(*int64)(unsafe.Add(a, uint32(U)+8))
	j = base.I32_wrap_i64(int64(uint64(cA)>>(uint(base.I64_extend_i32_u(aV&63))%64))) & 1
	goto c
W:
	aW = aM
	goto X
Y:
	a1 = *(*int32)(unsafe.Add(a, _consts[92]))
	if a1 == 0 {
		al = 1
		goto I
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = a1 + -1
	a2 = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = (a2 + 1) & 15
	a3 = a2 << 4
	cD = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[94])))
	cj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[95])))
	Fn1773(m, cD, cj)
	a = m.M
	goto t
}
func Fn1817(m *base.Module) int32 {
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
	ai = *(*int32)(unsafe.Add(a, _consts[77]))
	if ai < 1 {
		a2 = bo
		goto s
	}
	aj = 0
	u = aj
	B = ai
	P = aj
t:
	bq = *(*int32)(unsafe.Add(a, _consts[78]))
	q = *(*int32)(unsafe.Add(a, uint32(bq+P<<2)))
	if q < 1 {
		z = u
		A = B
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[85]))
	if bs == br {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bV&L == 0 {
		f = k
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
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
	bu = *(*int32)(unsafe.Add(a, _consts[85]))
	if bu == bt {
		goto z
	}
	bX = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if bX&N == 0 {
		g = n
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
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
	bv = *(*int32)(unsafe.Add(a, _consts[85]))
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
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(az) < uint32(bx) {
		aA = ay
		goto I
	}
i:
	by = Fn1796(m, O, ax)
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
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bz) <= uint32(s) {
		goto k
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[152]))
	if aD == aC {
		h = aC
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[153]))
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
	bE = *(*int32)(unsafe.Add(a, _consts[89]))
	ab = *(*int32)(unsafe.Add(a, _consts[88]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(H) < uint32(aN) {
		I = bG
		goto n
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(bI) <= uint32(H) {
		I = bH
		goto n
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>3)&536870910))))
	I = bJ
n:
	*(*int32)(unsafe.Add(a, _consts[89])) = I
	if uint32(q) < uint32(aN) {
		goto g
	}
	if I != 0 {
		goto g
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(q)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[89])) = bK
g:
	cc = *(*float64)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1773(m, cc, bL)
	a = m.M
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[88]))
	if bN == bM {
		goto Q
	}
	Fn1808(m)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, _consts[89])) = bE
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
	bO = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bO) <= uint32(t) {
		goto o
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[152]))
	if aQ == aP {
		i = aP
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[153]))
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
	bS = *(*int32)(unsafe.Add(a, _consts[77]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	Z = bA + int32(uint32(s)>>5)&134217696
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	aK = int32(uint32(s) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(aK)) % 64)
	if b1&bc == 0 {
		h = 0
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[85]))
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
	bP = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = bP + int32(uint32(t)>>5)&134217696
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)))
	aX = int32(uint32(t) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aX)) % 64)
	if b8&bi == 0 {
		i = 0
		goto b
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn1845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, d, ar, o, v, g, p, as, e, J, q, K, r, a9, ba, at int32
	var L, au, av, bb, h, s, bc, bd, be, N, bf, w, O, i, bg, bh int32
	var bi, bj, bk, P, bl, bm, bn, bo, aw, x, Q, j, bp, bq, br, bs int32
	var bt, bu, bv, k, t, bw, bx, by, R, bz, y, S, l, bA, bB, bC int32
	var bD, bE, T, bF, bG, bH, bI, f, b, z, A, ax, ay, bJ, az, U int32
	var aA, V, B, aB, C, bK, aC, bL, bM, bN, aD, W, X, aE, aF, Y int32
	var Z, aG, bO, aH, u, c, n, aa, D, bP, aI, bQ, aJ, ab, aK, ac int32
	var E, F, ad, bR, bS, bT, bU, ae, af, aL, ag, ah, aM, bV, aN, ai int32
	var bW, bX, aO, aP, G, bY, bZ, b0, aj, b1, b2, ak, b3 int32
	var b4, b5 float64
	var b6, b7, b8, b9, ca, aQ, al, cb, cc, aR, aS, am, aT, an, aU, aV int64
	var H, aW, aX, aY, cd, ce, cf, aZ, ao, cg, ch, a0, a1, ap, a2, aq int64
	var a3, a4, I, a5, a6, a7, ci int64
	_, _, _, _, _, _, _ = bd, bl, bo, bx, bF, bI, bX
	a8 = m.G0
	d = a8 - 16
	m.G0 = d
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = base.I32_trunc_sat_f64_u(b4)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = base.I32_trunc_sat_f64_u(b5)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(v+o)))
	if g != 0 {
		goto i
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
j:
	m.G0 = d + 16
	return
i:
	p = base.B2i32(b6 == 67)
	as = v + ar
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	J = g + e
	q = *(*int32)(unsafe.Add(a, uint32(as)+4))
	K = v + q
	r = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if e != a9 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(ba) < uint32(J) {
		goto b
	}
	if uint32(r) < uint32(p) {
		goto b
	}
	c = v
	n = q
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	aa = c + n
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bP != p {
		goto l
	}
	aI = g << (uint(p) % 32)
	if aI == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(aa+12)+int64(D<<(uint(p)%32))), c+o+4, aI)
m:
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bQ
f:
	*(*int32)(unsafe.Add(a, uint32(ai+n))) = D + g
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bW
	bX = 0
	aO = 58
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(bY) <= uint32(G) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = G + aP
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(G)>>4)))) = uint8(aO)
	aj = G
o:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = aj + b2
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 58
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aj)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b1
	goto j
b:
	at = J << 1
	L = r | p
	au = at << (uint(L) % 32)
	av = int32(int64(au) + int64(int32(12)))
	if uint32(av) < 8193 {
		goto p
	}
	bb = m.G0
	h = bb - 32
	m.G0 = h
	s = av
g:
	bc = *(*int32)(unsafe.Add(a, _consts[12]))
	if bc != 0 {
		goto q
	}
	Fn1762(m)
	a = m.M
	goto g
a:
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	z = b + f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = at
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if L != r {
		goto r
	}
	ax = e << (uint(r) % 32)
	if ax == 0 {
		goto s
	}
	ay = 12
	base.MemoryCopy(m, int32(int64(z+ay)+int64(A<<(uint(r)%32))), b+q+ay, ax)
s:
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bJ
c:
	*(*int32)(unsafe.Add(a, uint32(u+f))) = A + e
	c = u
	n = f
	goto k
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(au)+int64(int32(19))))>>3))+uint32(_consts[113]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	Q = aw * 12
	j = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(bp) <= uint32(j) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = j + x
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = 254
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(j)>>4)))) = uint8(bs)
	if x == bq {
		f = j
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bu+j, bt, x)
	f = j
	goto a
u:
	f = P
	goto a
v:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	cd = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cd) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[116]))
	bo = Fn1732(m, bn, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))) = i + w
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = -2
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(i)>>4)))) = uint8(bi)
	if w == 0 {
		P = i
		goto d
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bk+i, bj, w)
	P = i
	goto d
q:
	bd = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[117]))
	ca = *(*int64)(unsafe.Add(a, _consts[118]))
	aQ = b9 + ca
	al = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cb = *(*int64)(unsafe.Add(a, _consts[120]))
	if cb < 51 {
		an = al
		goto x
	}
	cc = *(*int64)(unsafe.Add(a, _consts[121]))
	aR = cc << 1
	aS = 134217728
	if aR < aS {
		goto y
	}
	am = aS
z:
	if al < am {
		goto A
	}
	aT = al
B:
	an = aT
x:
	aU = 134217728
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
	if uint64(aV) < uint64(aU) {
		goto C
	}
	H = 0
D:
	aW = 1048576
	if uint64(aW) < uint64(H) {
		goto E
	}
	aX = aW
F:
	if uint64(H) < uint64(an) {
		goto G
	}
	aY = an
H:
	if aQ < aY {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, aQ)
	a = m.M
I:
	if uint32(s) < 8193 {
		goto J
	}
	be = Fn1782(m, s, 0)
	a = m.M
	P = be
	goto d
y:
	am = aR
	goto z
A:
	aT = am
	goto B
C:
	H = int64(uint64(aU-aV) >> 2)
	goto D
E:
	aX = H
	goto F
G:
	aY = aX
	goto H
J:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[113]))))
	bf = Fn1780(m, N)
	a = m.M
	if bf == 0 {
		goto v
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[3]))))
	O = N * 12
	i = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if uint32(bg) <= uint32(i) {
		s = w
		goto g
	}
	goto w
t:
	bv = m.G0
	k = bv - 32
	m.G0 = k
	t = x
h:
	bw = *(*int32)(unsafe.Add(a, _consts[12]))
	if bw != 0 {
		goto K
	}
	Fn1762(m)
	a = m.M
	goto h
L:
	f = T
	goto a
M:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bG
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	ci = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(ci) >> 20)
	bH = *(*int32)(unsafe.Add(a, _consts[116]))
	bI = Fn1732(m, bH, 33561946, k)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = k + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = l + y
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	bC = -2
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(l)>>4)))) = uint8(bC)
	if y == 0 {
		T = l
		goto e
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bE+l, bD, y)
	T = l
	goto e
K:
	bx = 0
	ce = *(*int64)(unsafe.Add(a, _consts[117]))
	cf = *(*int64)(unsafe.Add(a, _consts[118]))
	aZ = ce + cf
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	cg = *(*int64)(unsafe.Add(a, _consts[120]))
	if cg < 51 {
		aq = ao
		goto O
	}
	ch = *(*int64)(unsafe.Add(a, _consts[121]))
	a0 = ch << 1
	a1 = 134217728
	if a0 < a1 {
		goto P
	}
	ap = a1
Q:
	if ao < ap {
		goto R
	}
	a2 = ao
S:
	aq = a2
O:
	a3 = 134217728
	a4 = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
	if uint64(a4) < uint64(a3) {
		goto T
	}
	I = 0
U:
	a5 = 1048576
	if uint64(a5) < uint64(I) {
		goto V
	}
	a6 = a5
W:
	if uint64(I) < uint64(aq) {
		goto X
	}
	a7 = aq
Y:
	if aZ < a7 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[117])) = 0
	Fn1781(m, aZ)
	a = m.M
Z:
	if uint32(t) < 8193 {
		goto aa
	}
	by = Fn1782(m, t, 0)
	a = m.M
	T = by
	goto e
P:
	ap = a0
	goto Q
R:
	a2 = ap
	goto S
T:
	I = int64(uint64(a3-a4) >> 2)
	goto U
V:
	a6 = I
	goto W
X:
	a7 = a6
	goto Y
aa:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[113]))))
	bz = Fn1780(m, R)
	a = m.M
	if bz == 0 {
		goto M
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	S = R * 12
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	bA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	if uint32(bA) <= uint32(l) {
		t = y
		goto h
	}
	goto N
r:
	if e == 0 {
		u = b
		goto c
	}
	az = e & 3
	if uint32(e) < 4 {
		X = 0
		goto ab
	}
	U = f + A<<1
	aA = 0
	V = q
ac:
	B = b + U
	aB = 12
	C = b + V
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(C+aB))))
	*(*uint16)(unsafe.Add(a, uint32(B+aB))) = uint16(bK)
	aC = 14
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C+13))))
	*(*uint16)(unsafe.Add(a, uint32(B+aC))) = uint16(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C+aC))))
	*(*uint16)(unsafe.Add(a, uint32(B+16))) = uint16(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(C+15))))
	*(*uint16)(unsafe.Add(a, uint32(B+18))) = uint16(bN)
	aD = 4
	W = aA + aD
	if e&-4 != W {
		U = U + 8
		aA = W
		V = V + aD
		goto ac
	}
	if az == 0 {
		u = b
		goto c
	}
	X = W
ab:
	aE = 1
	aF = 12
	Y = X + q + b + aF
	Z = f + X<<(uint(aE)%32) + A<<(uint(aE)%32) + b + aF
	aG = az
ad:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bO)
	aH = aG + -1
	if aH != 0 {
		Y = Y + 1
		Z = Z + 2
		aG = aH
		goto ad
	}
	u = b
	goto c
l:
	aJ = g & 3
	if uint32(g) < 4 {
		af = 0
		goto ae
	}
	ab = n + D<<1
	aK = 0
	ac = o
af:
	E = c + ab
	F = c + ac
	ad = 4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(F+ad))))
	*(*uint16)(unsafe.Add(a, uint32(E+12))) = uint16(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(E+14))) = uint16(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F+6))))
	*(*uint16)(unsafe.Add(a, uint32(E+16))) = uint16(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(E+18))) = uint16(bU)
	ae = aK + ad
	if g&-4 != ae {
		ab = ab + 8
		aK = ae
		ac = ac + ad
		goto af
	}
	if aJ == 0 {
		ai = c
		goto f
	}
	af = ae
ae:
	aL = 1
	ag = af + o + c + 4
	ah = n + af<<(uint(aL)%32) + D<<(uint(aL)%32) + c + 12
	aM = aJ
ag:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bV)
	aN = aM + -1
	if aN != 0 {
		ag = ag + 1
		ah = ah + 2
		aM = aN
		goto ag
	}
	ai = c
	goto f
n:
	b0 = Fn1760(m, aP, aO)
	a = m.M
	aj = b0
	goto o
}
