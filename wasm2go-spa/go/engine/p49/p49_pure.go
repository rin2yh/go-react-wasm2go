package p49

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p48"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, q, r, s, t, u, v, f, g, c, d, w, x, y, z, h int64
	var i, A, B, C, D, j, k, E, F, G, H, l, I, J, K, L int64
	var N, O, n int64
	var P, a, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, o, p float64
	e = 0
	P = m.G0
	a = P - 352
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = r
	Fn2612(m, a+336, a+240, 87784, 1179224)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if s != 1 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.F64_eq(aa, float64(13)) != 0 {
		goto e
	}
d:
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = u
	Fn2612(m, a+336, a+224, 87784, 1179296)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if v != 1 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.F64_ne(ab, float64(31)) != 0 {
		goto b
	}
e:
	f = 4724276009111650304
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	Fn367(m, a+304, l1, a+208, a+192, a+176, a+160)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	Fn681(m, a+272, l1, a+144)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(a)+280))
	if U != 7 {
		goto f
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto g
	}
f:
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	i = 4724276009111650304
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	A = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	Fn696(m, a+336, l1, a+128, a+112, a+96)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = j
	k = 4724276009111650304
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	Fn428(m, a+336, a+80, a+64)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	Fn2612(m, a+336, a+48, 87824, 1179656)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if 1 < uint64(l+-1) {
		goto h
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+336))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
b:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	m.G0 = a + 352
	return
a:
	return
c:
	K = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	Fn428(m, a+320, a+16, a)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	if l == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	Y = Fn2487(m, a+32)
	b = m.M
	if Y == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn43(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, l, n, o, p, q, r, s, t, f, g, d, e, u, v, w int64
	var x, y, z, A, B, C, D, E, F, G, H, I, J, h, K, L int64
	var N, O, P, Q, i int64
	var R, a, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, j, k float64
	c = 0
	R = m.G0
	a = R - 352
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	Fn2612(m, a+336, a+256, 87784, 1187216)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if o != 1 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.F64_eq(ad, float64(13)) != 0 {
		goto e
	}
d:
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = q
	Fn2612(m, a+336, a+240, 87784, 1187288)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if r != 1 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.F64_ne(ae, float64(31)) != 0 {
		goto b
	}
e:
	Fn693(m, a+288, l1)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = t
	Fn679(m, a+336, a+224)
	b = m.M
	f = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	Fn367(m, a+304, l1, a+208, a+192, a+176, a+160)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	Fn681(m, a+272, l1, a+144)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(a)+280))
	if X != 7 {
		goto f
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto g
	}
f:
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(b, uint32(l2)))
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	Fn696(m, a+336, l1, a+128, a+112, a+96)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	Fn428(m, a+336, a+80, a+64)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	Fn2612(m, a+336, a+48, 87824, 1179656)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if 1 < uint64(h+-1) {
		goto h
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+336))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 352
	return
a:
	return
c:
	N = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	Fn428(m, a+320, a+16, a)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	if h == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	ab = Fn2487(m, a+32)
	b = m.M
	if ab == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn58(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, t, u, v, c, g, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, h, i, N, O, P, Q, R, j, S, T int64
	var U, V, W, k, l, X, Y, Z, aa int64
	var ab, b, ac, n, ad, ae, af, ag, ah, ai, aj, o, p, q, ak, al int32
	var am, an, ao, ap int32
	var aq, d, r, e, s float64
	f = 0
	ab = m.G0
	b = ab - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ac + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	aq = *(*float64)(unsafe.Add(a, uint32(n)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aq
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	Fn2612(m, b+400, b+272, 87840, 1459448)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn2440(m, b+432, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn2612(m, b+416, b+160, 87904, 1459520)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn35(m, l2, l1, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	i = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Fn1139(m, b+384, b+112, b+96, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if P == 1 {
		o = b + 384
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn1001(m, b+304, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = b + 304
c:
	d = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(q | 2)
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	Fn1531(m, b+432, b+64, 32800, b+48, 1459592, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn55(m, b+304, l1, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am == 0 {
		goto f
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Fn1531(m, b+304, b+16, 87936, b, 1459664, 1)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
		m.G0 = b + 448
		return
	}
a:
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 67560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		p = 0
		goto g
	}
	r = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto h
	}
	s = e
i:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
g:
	q = p
	goto e
h:
	s = base.F64_add(e, r)
	goto i
}
func Fn76(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, w, O, k, x, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, b, aa, c, ab, y, l, ac, z, A, n, ad, ae, B, C, o int32
	var af, D, E, i, ag, j int32
	var ah, p, F, G, ai, d, H, q, I, r, aj, ak, e, J, s, K float64
	var t, al, f, L, u, N, v, h float64
	g = 0
	Z = m.G0
	b = Z - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aa + l1
	ah = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn2612(m, b+128, b+80, 69792, 1377080)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+128))
	y = base.I32_trunc_sat_f64_u(p)
	F = float64(1)
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	l = base.I32_wrap_i64(k)
	if l != 7 {
		goto e
	}
	if y == 0 {
		h = F
		goto b
	}
e:
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	G = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = G
	if x == 1 {
		d = G
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn1001(m, b+176, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = ai
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	r = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	if n != 1 {
		goto d
	}
	if base.F64_ne(r, base.F64_convert_i32_u(A&4194048)) != 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	if ad != 7 {
		goto i
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		h = F
		goto b
	}
i:
	h = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 192
	return
a:
	return
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		z = 0
		goto j
	}
	H = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), H)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto k
	}
	I = q
l:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
j:
	A = z
	goto h
k:
	I = base.F64_add(q, H)
	goto l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	if n == 1 {
		e = r
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn1001(m, b+176, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = ak
m:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
o:
	t = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	if o != 1 {
		goto p
	}
	if base.F64_eq(t, base.F64_convert_i32_u(C&62914560)) != 0 {
		goto q
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = t
	if o == 1 {
		f = t
		goto r
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn1001(m, b+176, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = al
r:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
t:
	if E&536870912 == 0 {
		h = float64(0)
		goto b
	}
q:
	v = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	if k != 1 {
		goto u
	}
	j = base.B2i32(i == 1) & base.F64_eq(p, v)
c:
	h = base.F64_convert_i32_s(j)
	goto b
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		B = 0
		goto v
	}
	J = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(s, float64(0)) != 0 {
		goto w
	}
	K = s
x:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
v:
	C = B
	goto o
w:
	K = base.F64_add(s, J)
	goto x
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		D = 0
		goto y
	}
	L = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), L)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto z
	}
	N = u
A:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
y:
	E = D
	goto t
z:
	N = base.F64_add(u, L)
	goto A
u:
	if l&-129 != 67 {
		goto B
	}
	if i&127 == 67 {
		V = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
		W = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
		X = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b))) = X
		Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
		ag = Fn2594(m, b+16, b)
		a = m.M
		j = ag
		goto c
	}
B:
	if l != i {
		j = 0
		goto c
	}
	j = base.B2i32(y == base.I32_trunc_sat_f64_u(v))
	goto c
}
func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, f, y, g, h, z, A, B, C, i, D, j, E, k, F, e int64
	var G, l, H, I, J, K, n, L, o, N, O, P, Q, R, p int64
	var S, b, T, c, U, q, r, V, W, X, Y, s, t, Z, aa, ab int32
	var ac int32
	var ad, u, v, ae, af, ag, w, x, ah, ai, aj float64
	d = 0
	S = m.G0
	b = S - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	c = T + l1
	ad = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	Fn2612(m, b+240, b+160, 69792, 1138616)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*float64)(unsafe.Add(a, uint32(b)+240))
	h = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if h != 1 {
		goto f
	}
	if g != 1 {
		goto b
	}
	if base.F64_eq(v, u) != 0 {
		goto e
	}
b:
	ag = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ag
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn2612(m, b+176, b+80, 69792, 1138688)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if e != 1 {
		goto g
	}
	if l != 1 {
		goto c
	}
	if base.F64_eq(x, w) != 0 {
		goto d
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 272
	return
a:
	return
e:
	ae = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ae
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn95(m, b+176, l1, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = af
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	Fn95(m, b+176, l1, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	q = base.I32_wrap_i64(g)
	r = base.I32_wrap_i64(h)
	if r&-129 != 67 {
		goto h
	}
	if q&-129 == 67 {
		goto i
	}
h:
	if r != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(u) {
		goto e
	}
	goto b
i:
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	V = Fn2594(m, b+144, b+128)
	a = m.M
	if V == 0 {
		goto b
	}
	goto e
j:
	Fn2501(m, 42, 67560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn95(m, b+176, l1, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	ai = *(*float64)(unsafe.Add(a, uint32(c)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ai
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aj
	if o == 0 {
		goto j
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn1531(m, b+176, b+16, 69528, b, 1138760, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
g:
	s = base.I32_wrap_i64(l)
	t = base.I32_wrap_i64(e)
	if t&-129 != 67 {
		goto k
	}
	if s&-129 == 67 {
		goto l
	}
k:
	if t != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(w) {
		goto d
	}
	goto c
l:
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Z = Fn2594(m, b+64, b+48)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn109(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, z, A, B, C, D, E, g, F, j, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, k, Y, Z, aa, ab int64
	var ac, ad, ae, l int64
	var af, b, ag, ah, n, o, ai, aj, ak, al, am, p, an, q, r, h int32
	var d, ao, ap, aq, ar, e, as, at, f, s, t, u, v, c, au, av int32
	var w, aw, ax, ay, az, aA int32
	var x, y, aB, aC, aD, aE, aF float64
	i = 0
	af = m.G0
	b = af - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn2612(m, b+240, b+176, 87960, 1435256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn2612(m, b+208, b+160, 87960, 1435328)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if g != 1 {
		goto d
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(y, x) != 0 {
		goto c
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 256
	return
a:
	return
e:
	Fn2501(m, 42, 67560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	Fn2612(m, b+208, b+112, 88784, 1435400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+208))
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn2612(m, b+208, b+96, 105784, 1435472)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+208))
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn2612(m, b+208, b+80, 105808, 1435544)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+208))
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn2612(m, b+208, b+64, 91576, 1435616)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+208))
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	p = b + 224
	an = 5
	q = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[2]))))
	h = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(ao) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = d + r
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>4)))) = uint8(aq)
	e = d
g:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(e)
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	f = at + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	s = e + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto h
	}
	u = t
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = v + base.I32_trunc_sat_f64_u(aF)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(U)
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aC
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aB
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aD
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	av = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(av)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	if w != 0 {
		goto j
	}
	aw = Fn2581(m, 110976)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aw)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn1456(m, b+208, b+48, 1073024, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	if K == 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1531(m, b+208, b+16, 87960, b, 1435688, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
d:
	n = base.I32_wrap_i64(j)
	o = base.I32_wrap_i64(g)
	if o&-129 != 67 {
		goto l
	}
	if n&-129 == 67 {
		goto m
	}
l:
	if o != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(x) {
		goto c
	}
	goto b
m:
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	ai = Fn2594(m, b+144, b+128)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto c
f:
	ar = Fn2503(m, r, 7)
	a = m.M
	e = ar
	goto g
h:
	u = s
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(w)
	goto k
}
func Fn111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, c, E, F, g, h, i, G, H, I, J, K, L int32
	var j, N, k, O, l, n, P, Q int32
	var R, S, o, e, T, U, V, W, p, X, Y, Z, q, aa, ab, ac int64
	var r, ad, s, ae, t, af, ag, u, ah, ai, v int64
	var w, x, d, y, f, z, aj, ak, al, am, an, ao, A, ap float64
	B = m.G0
	b = B - 240
	m.G0 = b
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn2612(m, b+224, b+128, 87824, 1407320)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+224))
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	c = D + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	x = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn2612(m, b+176, b+112, 69792, 1407392)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if U == 1 {
		g = b + 176
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn1001(m, b+144, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = b + 144
f:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(i & 1)
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	Fn96(m, b+144, l1, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aj
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn96(m, b+144, l1, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	if I != 7 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto b
	}
	if base.I32_wrap_i64(o) != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto c
	}
i:
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	al = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn2612(m, b+144, b+16, 69792, 1407464)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	if base.I32_wrap_i64(s) != 7 {
		goto c
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(am) == 0 {
		goto j
	}
c:
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2696)) = an
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(t)
	if 2 < uint32(base.I32_wrap_i64(t)) {
		goto d
	}
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 240
	return
a:
	return
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		h = 0
		goto k
	}
	y = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto l
	}
	z = f
m:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
k:
	i = h
	goto h
l:
	z = base.F64_add(f, y)
	goto m
d:
	N = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if k == N {
		goto e
	}
	if uint32(l1) < uint32(k) {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	l = int32(uint32(l1) >> 5)
	n = O + l&134217472 + l&224
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	ai = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ah&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ai^-1) == 0 {
		goto e
	}
n:
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l1)>>9)))) = uint8(Q)
e:
	goto b
j:
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn2612(m, b+192, b, 87936, 1407536)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if L == 7 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
p:
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2696)) = ap
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto b
	}
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	ao = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = base.I32_trunc_sat_f64_u(ao)
	if j != 0 {
		goto q
	}
	A = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = A
	if j == 0 {
		goto b
	}
	goto p
q:
	A = float64(1)
	goto r
}
func Fn154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, R, S, T, v, U, V, w, W, X, Y, Z, aa, x, ab int64
	var ac, ad, ae, y, q, z, af, ag, A, ah, ai, aj, ak, al, r, B int64
	var am, an, C, ao, ap, aq, ar, as, s, D, at, au, E, av, aw, ax int64
	var ay, az, aA, aB int64
	var aC, b, aD, l, aE, aF, aG, aH, aI, h, f, aJ, c, F, G, aK int32
	var n, i, H, g, aL, d, I, J, aM, o, j, aN, e, K, L, aO int32
	var p int32
	var aP, N, O, aQ, P, Q, k, aR, aS, aT, aU, aV, aW, aX, aY, aZ float64
	var a0, a1, a2 float64
	t = 0
	aC = m.G0
	b = aC - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aD + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	aP = *(*float64)(unsafe.Add(a, uint32(l)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aP
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn1683(m, b+304, b+192, b+176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(v+-1) {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto b
	}
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(x+-1) {
		goto k
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto i
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
l:
	m.G0 = b + 336
	return
a:
	return
b:
	aQ = *(*float64)(unsafe.Add(a, uint32(l)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aQ
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn1683(m, b+256, b+144, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	goto h
j:
	if v == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	aF = Fn2487(m, b+160)
	a = m.M
	if aF != 0 {
		goto h
	}
	goto b
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	Fn2612(m, b+256, b+96, 87784, 1161800)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	k = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	if y != 1 {
		goto m
	}
	if base.F64_ne(k, float64(5))&base.F64_ne(k, float64(6))&base.F64_ne(k, float64(13))&base.F64_ne(k, float64(31)) == 0 {
		goto d
	}
m:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	z = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	h = b + 80
	f = b + 64
	aJ = m.G0
	c = aJ - 32
	m.G0 = c
	A = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if A != q {
		goto n
	}
	ah = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aR = *(*float64)(unsafe.Add(a, uint32(h)))
	aS = *(*float64)(unsafe.Add(a, uint32(f)))
	n = base.B2i32(ah == 1) & base.F64_eq(aR, aS)
e:
	m.G0 = c + 32
	if n != 0 {
		goto d
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	B = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	i = b + 48
	H = 32
	g = b + H
	aL = m.G0
	d = aL - H
	m.G0 = d
	C = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if C != r {
		goto o
	}
	ao = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aV = *(*float64)(unsafe.Add(a, uint32(i)))
	aW = *(*float64)(unsafe.Add(a, uint32(g)))
	o = base.B2i32(ao == 1) & base.F64_eq(aV, aW)
f:
	m.G0 = d + 32
	if o != 0 {
		goto d
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	D = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	j = b + 16
	aN = m.G0
	e = aN - 32
	m.G0 = e
	E = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if E != s {
		goto p
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*float64)(unsafe.Add(a, uint32(j)))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)))
	p = base.B2i32(av == 1) & base.F64_eq(aZ, a0)
g:
	m.G0 = e + 32
	if p == 0 {
		goto c
	}
d:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto l
k:
	if x == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	aH = Fn2487(m, b+112)
	a = m.M
	if aH == 0 {
		goto c
	}
	goto i
n:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = base.I32_wrap_i64(A)
	if G&-129 != 67 {
		goto q
	}
	if F&-129 == 67 {
		ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(c))) = ak
		al = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
		aK = Fn2594(m, c+16, c)
		a = m.M
		n = aK
		goto e
	}
q:
	if G != F {
		n = 0
		goto e
	}
	aT = *(*float64)(unsafe.Add(a, uint32(h)))
	aU = *(*float64)(unsafe.Add(a, uint32(f)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(aT) == base.I32_trunc_sat_f64_u(aU))
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = base.I32_wrap_i64(C)
	if J&-129 != 67 {
		goto r
	}
	if I&-129 == 67 {
		ap = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(d))) = ar
		as = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
		aM = Fn2594(m, d+16, d)
		a = m.M
		o = aM
		goto f
	}
r:
	if J != I {
		o = 0
		goto f
	}
	aX = *(*float64)(unsafe.Add(a, uint32(i)))
	aY = *(*float64)(unsafe.Add(a, uint32(g)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(aX) == base.I32_trunc_sat_f64_u(aY))
	goto f
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = base.I32_wrap_i64(E)
	if L&-129 != 67 {
		goto s
	}
	if K&-129 == 67 {
		aw = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ay
		az = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = az
		aO = Fn2594(m, e+16, e)
		a = m.M
		p = aO
		goto g
	}
s:
	if L != K {
		p = 0
		goto g
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(j)))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)))
	p = base.B2i32(base.I32_trunc_sat_f64_u(a1) == base.I32_trunc_sat_f64_u(a2))
	goto g
}
func Fn155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, F, G, H, j, I, J, K, q, r, c, s, t, u, d int64
	var v, L, N, w, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, b, k, f, aa, ab, ac, ad, x, ae, y, z, l, g, af, ag int32
	var ah, ai, h, aj, ak, i, A, B, C, e, al, D, am, an, ao, ap int32
	var aq, n, E, ar, as, at, au float64
	o = 0
	Z = m.G0
	b = Z - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	aq = *(*float64)(unsafe.Add(a, uint32(f)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aq
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	Fn1683(m, l0, b+208, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = n
	if 1 < uint64(j+-1) {
		goto d
	}
	E = float64(0)
	if base.F64_gt(n, E)|base.F64_lt(n, E) != 1 {
		goto b
	}
c:
	m.G0 = b + 400
	return
a:
	return
b:
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	ar = *(*float64)(unsafe.Add(a, uint32(f)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ar
	q = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	Fn986(m, b+336, b+160, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	as = *(*float64)(unsafe.Add(a, uint32(b)+336))
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn986(m, b+336, b+112, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+336))
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	x = b + 352
	ae = 2
	y = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[2]))))
	l = y * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(af) <= uint32(g) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = g + z
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = 7
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(g)>>4)))) = uint8(ah)
	h = g
f:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(h)
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ak + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ae)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	A = h + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto g
	}
	C = B
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	au = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = k + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = at
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = as
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(al)
	D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if D != 0 {
		goto i
	}
	am = Fn2581(m, 104504)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(am)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn1456(m, b+336, b+64, 1067336, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn1685(m, b+336, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto c
d:
	if j == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	ab = Fn2487(m, b+176)
	a = m.M
	if ab != 0 {
		goto c
	}
	goto b
e:
	ai = Fn2503(m, z, 7)
	a = m.M
	h = ai
	goto f
g:
	C = A
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(D)
	goto j
}
func Fn198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, i, j, E, k, l, F, G, n, e, f, c, o, H, I int32
	var p, J, q, K, r, s, t, L, N, O, P, u, Q, R, S, T int32
	var U, V, W, X, v, w, g, x, y, Y, h, Z int32
	var d, aa, ab, ac, ad, ae, af, z, A, ag, ah, ai, aj, ak, al, B int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var C int64
	var aC float64
	_, _, _, _, _ = E, G, H, R, T
	D = m.G0
	b = D - 352
	m.G0 = b
	i = -1
	j = 0
f:
	if i == 1 {
		t = j
		goto b
	}
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	if k < F {
		q = l
		goto c
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	if n <= e {
		o = e
		goto g
	}
	f = e
h:
	if f != 0 {
		goto i
	}
	c = 8
j:
	if c < n {
		f = c
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	o = c
g:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	p = Fn906(m, I, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = p
	if p != 0 {
		goto k
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 352
	return
d:
	goto l
a:
	X = int32(m.ExcTag)
	aB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
b:
	if t != 0 {
		goto o
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn2612(m, b+320, b+136, 87856, 1214000)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn2612(m, b+272, b+120, 68448, 1214216)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn199(m, b+256, l1, b+104, b+88, b+72, b+56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	u = P + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(u)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	aC = *(*float64)(unsafe.Add(a, uint32(u)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aC
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn1685(m, b+240, b+40, b+24, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = S + -1
	goto d
c:
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	r = K + q*164 + -164
	s = b + 220
	if s == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
k:
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	q = J
	goto c
i:
	c = f << 1
	goto j
p:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = U + -1
	ar = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn2612(m, b+304, b+200, 4488, 1214288)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Fn711(m, b+224, l1, b+184, b+168, b+152)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
m:
	v = int32(aB)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 220
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto e
	}
	if x == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y == x {
		goto q
	}
	h = 0
r:
	if h != 0 {
		goto s
	}
	Fn20(m, g, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i = h
	j = w
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = y
	goto r
}
func Fn200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var p, d, q, r, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, s int64
	var af, b, t, u, ag, ah, ai, aj, ak, al, k, f, am, an, c, v int32
	var l, ao, ap, aq, w, ar, as, at, au, av int32
	var x, g, y, z, h, A, B, i, C, aw, ax, n, ay, j, D, az float64
	var o float64
	e = 0
	af = m.G0
	b = af - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	t = Fn2593(m, b+160, 93288, 8)
	a = m.M
	if t == 0 {
		goto f
	}
	g = base.F64_convert_i32_s(t)
c:
	y = float64(0)
	if base.F64_gt(g, y)|base.F64_lt(g, y) != 0 {
		h = g
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	Fn2612(m, b+192, b+112, 69488, 1374416)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ai == 1 {
		goto h
	}
	z = float64(0)
i:
	h = z
g:
	A = float64(0)
	if base.F64_gt(h, A)|base.F64_lt(h, A) != 0 {
		i = h
		goto j
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Fn2612(m, l0, b+96, 69488, 1374488)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak == 4 {
		goto k
	}
	B = float64(0)
l:
	i = B
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	C = float64(0)
	if base.F64_gt(i, C)|base.F64_lt(i, C) != 0 {
		goto m
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn2612(m, b+224, b+80, 92888, 1374560)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if k != 33 {
		goto n
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	f = b + 176
	am = 0
	an = m.G0
	c = an - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(b+64)))
	l = v + base.I32_trunc_sat_f64_u(aw)
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao == am {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ap != 0 {
		goto p
	}
o:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
b:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	U = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	w = base.I32_wrap_i64(r)
	if w == 33 {
		goto q
	}
	if w != 6 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
d:
	m.G0 = c + 48
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	ar = Fn2593(m, b+48, 7576, 6)
	a = m.M
	n = base.F64_convert_i32_s(ar)
s:
	if base.F64_eq(n, float64(0)) != 0 {
		j = n
		goto t
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn2612(m, b+192, b+32, 92888, 1374632)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = base.F64_convert_i32_u(base.B2i32(at != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ay) != 0))
t:
	D = float64(0)
	if base.F64_gt(j, D)|base.F64_lt(j, D) != 1 {
		o = j
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn2612(m, b+208, b+16, 92888, 1374704)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn2612(m, b+192, b, 96648, 1374776)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if base.B2i32(s == 0) == 0 {
		goto u
	}
	o = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
m:
	m.G0 = b + 240
	return
f:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	u = Fn2593(m, b+144, 109440, 8)
	a = m.M
	if u != 0 {
		g = base.F64_convert_i32_s(u)
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn2612(m, b+192, b+128, 69488, 1374344)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if K&4294967167 == 67 {
		goto v
	}
	x = float64(0)
w:
	g = x
	goto c
a:
	return
v:
	x = float64(1)
	goto w
h:
	z = float64(1)
	goto i
k:
	B = float64(1)
	goto l
n:
	n = base.F64_convert_i32_u(base.B2i32(2 < uint32(k&-5)) & base.B2i32(k&-129 != 67))
	goto s
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(v+aq)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto d
q:
	V = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	ax = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ax))
	goto d
u:
	az = *(*float64)(unsafe.Add(a, uint32(b)+192))
	o = base.F64_convert_i32_u(base.B2i32(s != 7) | base.B2i32(base.I32_trunc_sat_f64_u(az) != 0))
	goto e
}
func Fn224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, i, x, y, z, A, d, B, C, e, D, E, F int32
	var f, g, h int32
	var c, G, H, I, J, j, K, L, k, l, N, O, n, P, Q, o int64
	var p, R, S, q, T, U, r, V, W, s, X, Y, t, Z, aa, ab int64
	var ac, ad, ae, af, ag int64
	var ah, ai, aj, ak float64
	u = m.G0
	b = u - 416
	m.G0 = b
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v != 195 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = w + base.I32_trunc_sat_f64_u(ah)
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x < 1 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(y)
f:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	K = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	k = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	Fn1695(m, b+368, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if d < 6 {
		goto b
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ai) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	n = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn1127(m, b+352, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = 4681210337674919936
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn1168(m, b+336, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if e < 6 {
		goto c
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	r = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn1127(m, b+320, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	t = 4679929406628560896
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1168(m, b+304, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	ak = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0) != 0 {
		h = f
		goto j
	}
e:
	h = b
j:
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
k:
	m.G0 = b + 416
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	Fn1708(m, b+384, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto f
	}
a:
	return
b:
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	goto g
c:
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	goto h
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto k
}
func Fn307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, C, D, v, i, av, aw, ax, ay, c, az, j, E, F, aA int32
	var G, aB, H, I, aC, aD, e, J, K, w, k, aE, aF, aG, aH, g int32
	var aI, L, l, N, O, f, aJ, P, aK, Q, R, aL, aM, S, aN, aO int32
	var T, aP, U, V, x, n, aQ, aR, aS, aT, o, aU, aV, p, W, X int32
	var Y, h, aW, aX, Z, aY, aZ, a0, aa, d, a1, q, y, a2, ab, ac int32
	var ad, r, a3, ae, a4, af, ag, a5, a6, a7, a8, ah, a9, ai, aj, ba int32
	var bb, bc, bd, be, s, z, bf, ak, al, am, bg, bh, an, bi, ao, ap int32
	var bj, bk, bl, bm, bn int32
	var aq, bo, bp, t, ar, bq, br, bs, A, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, as int64
	var B, bJ, u, at float64
	au = m.G0
	b = au - 176
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[2]))))
	v = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(av) <= uint32(i) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = i + D
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = 37
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(i)>>4)))) = uint8(ax)
	c = i
k:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(az+c))) = 0
	j = c + 32
	E = 0
l:
	F = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aA + j
	*(*uint8)(unsafe.Add(a, uint32(G+-16))) = uint8(F)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(G+-24))) = aq
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aB + j
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(H+-8))) = aq
	I = E + 2
	if 2 != I {
		j = j + 32
		E = I
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aC+c)+4)) = 2
	aD = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[2]))))
	w = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(aE) <= uint32(k) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = k + K
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(k)>>4)))) = uint8(aG)
	g = k
n:
	aI = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	l = L + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	N = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	base.MemoryFill(m, L+N, int32(0), int32(32))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e+g))) = O
	f = e + c
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i32_u(g)
	aJ = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aJ)
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if P == O {
		goto c
	}
	if uint32(c) < uint32(P) {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = int32(uint32(c) >> 5)
	R = aK + Q&134217472 + Q&224
	bo = *(*int64)(unsafe.Add(a, uint32(R)))
	bp = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bp^-1) == 0 {
		goto c
	}
o:
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(c)>>9)))) = uint8(aM)
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	aN = Fn2579(m, S+318, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = b + 112
	aP = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[2]))))
	x = U * 12
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(aQ) <= uint32(n) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = n + V
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = 7
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(n)>>4)))) = uint8(aS)
	o = n
q:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(o)
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aV + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aP)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aU)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	W = o + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto r
	}
	Y = X
s:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Y
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+112))
	h = e + base.I32_trunc_sat_f64_u(bJ)
	aW = 1538
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aW)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aX)
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if Z != 0 {
		goto t
	}
	aY = Fn2581(m, 87568)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(aY)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	Fn1456(m, b+160, b+80, 1057976, b+64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
u:
	if base.I32_wrap_i64(t) == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	aa = 0
	if t == 7 {
		goto w
	}
	d = aa
x:
	if d == 0 {
		q = aa
		goto y
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	q = a1
y:
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	u = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+q<<2&28)+uint32(_consts[20])))
	if int32(uint32(y)>>16) != q {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	ab = e + a2
	ac = y & 65535
	ad = ac << 3
	*(*float64)(unsafe.Add(a, uint32(ab+ad+y&65528)+8)) = u
	r = base.I32_wrap_i64(A)
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))) = uint8(r)
	if 2 < uint32(r) {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = u
e:
	bc = Fn2579(m, S+319, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	at = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	if d != 0 {
		goto A
	}
	s = 0
B:
	if s == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[21])))
	if int32(uint32(z)>>16) != s {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	ak = e + bf
	al = z & 65535
	am = al << 3
	*(*float64)(unsafe.Add(a, uint32(ak+am+z&65528)+8)) = at
	bg = 6
	*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))) = uint8(bg)
	bh = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	if an == bh {
		goto b
	}
	if uint32(d) < uint32(an) {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = int32(uint32(d) >> 5)
	ap = bi + ao&134217472 + ao&224
	bB = *(*int64)(unsafe.Add(a, uint32(ap)))
	bC = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	if bB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bC^-1) == 0 {
		goto b
	}
C:
	bj = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(d)>>9)))) = uint8(bk)
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bm == 0 {
		goto D
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
E:
	m.G0 = b + 176
	return
j:
	ay = Fn2503(m, D, 37)
	a = m.M
	c = ay
	goto k
m:
	aH = Fn2503(m, K, 72)
	a = m.M
	g = aH
	goto n
a:
	return
p:
	aT = Fn2503(m, V, 7)
	a = m.M
	o = aT
	goto q
r:
	Y = W
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(Z)
	goto u
v:
	Fn2501(m, 42, 67560)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d = base.I32_trunc_sat_f64_u(B)
	goto x
g:
	a8 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if ah == a8 {
		goto h
	}
	if uint32(c) < uint32(ah) {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = int32(uint32(c) >> 5)
	aj = a9 + ai&134217472 + ai&224
	bz = *(*int64)(unsafe.Add(a, uint32(aj)))
	bA = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bA^-1) == 0 {
		goto h
	}
F:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
h:
	goto e
d:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	Fn1531(m, b+160, b+48, 87536, b+32, 1110680, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = u
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto e
	}
	goto g
z:
	a3 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	if ae == a3 {
		goto i
	}
	if uint32(d) < uint32(ae) {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	af = int32(uint32(d) >> 5)
	ag = a4 + af&134217472 + af&224
	bt = *(*int64)(unsafe.Add(a, uint32(ag)))
	bu = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	if bt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bu^-1) == 0 {
		goto i
	}
G:
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(d)>>9)))) = uint8(a6)
i:
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = u
	goto g
A:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	s = be
	goto B
f:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn1531(m, b+160, b+16, 87600, b, 1110824, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
D:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto E
}
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, G, H, I, J, q, K, L, N, O, r, s, d, t, u int64
	var v, P, c, Q, R, S, T, w int64
	var U, b, x, f, g, y, V, h, z, W, A, B, C, k, i, X int32
	var Y, Z, e, j, D, aa, ab, ac, ad int32
	var l, E, n, F float64
	o = 0
	U = m.G0
	b = U - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	f = x + l1
	l = *(*float64)(unsafe.Add(a, uint32(f)+2440))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = l
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto e
	}
	if g != 1 {
		goto a
	}
	if base.F64_ne(E, l) != 0 {
		goto a
	}
b:
	A = 72
	B = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[2]))))
	k = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(X) <= uint32(i) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = i + C
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(i)>>4)))) = uint8(A)
	e = i
g:
	j = x + e
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	r = 4647204642051063808
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	Fn2574(m, e, D, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	t = 4647204642051063808
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(e)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn776(m, b+368, b+128, b+112, b+96, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn984(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn2499(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 400
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	n = *(*float64)(unsafe.Add(a, uint32(f)+2456))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2464)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = n
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q != 1 {
		goto h
	}
	if h != 1 {
		goto c
	}
	if base.F64_ne(F, n) != 0 {
		goto c
	}
	goto b
e:
	y = base.I32_wrap_i64(p)
	if y&-129 != 67 {
		goto i
	}
	if g&127 == 67 {
		goto j
	}
i:
	if y != g {
		goto a
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(l) {
		goto a
	}
	goto b
j:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	V = Fn2594(m, b+208, b+192)
	a = m.M
	if V != 0 {
		goto b
	}
	goto a
h:
	z = base.I32_wrap_i64(q)
	if z&-129 != 67 {
		goto k
	}
	if h&127 == 67 {
		goto l
	}
k:
	if z != h {
		goto c
	}
	if base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(n) {
		goto b
	}
	goto c
l:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	W = Fn2594(m, b+176, b+160)
	a = m.M
	if W == 0 {
		goto c
	}
	goto b
f:
	Z = Fn2503(m, C, A)
	a = m.M
	e = Z
	goto g
d:
	return
}
func Fn342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, q, Q, R, S, r, T, U, k, V, f, s, t, u, W, X int64
	var Y, Z, aa, v, ab, ac, w, ad, ae, x, y, af, ag int64
	var ah, b, z, A, l, g, ai, aj, ak, al, c, am, B, an, C, ao int32
	var D, ap, E, F, n, h, aq, ar, as, at, i, au, av, j, G, H int32
	var I, o, e, aw, ax, J, ay, az, aA, K, aB, L, aC, N, O, aD int32
	var aE, aF, aG, aH, aI, aJ, p, aK, aL, aM int32
	var P, aN, aO float64
	d = 0
	ah = m.G0
	b = ah - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	z = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[2]))))
	l = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(ai) <= uint32(g) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = g + A
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = 37
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(g)>>4)))) = uint8(ak)
	c = g
f:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am+c))) = 0
	B = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	C = an + c + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(B)
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ao+c)+4)) = 1
	D = b + 336
	ap = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	n = E * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if uint32(aq) <= uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = h + F
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = 7
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(h)>>4)))) = uint8(as)
	i = h
h:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(i)
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	j = av + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ap)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	G = i + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto i
	}
	I = H
j:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(b)+336))
	e = o + base.I32_trunc_sat_f64_u(P)
	aw = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4679430778105364480
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4679430228349550592
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ax)
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	if J != 0 {
		goto k
	}
	ay = Fn2581(m, 68336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ay)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn1456(m, b+240, b+160, 1052864, b+144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	K = o + c
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(K)+8)) = P
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto b
	}
	aB = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if L == aB {
		goto b
	}
	if uint32(c) < uint32(L) {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	N = int32(uint32(c) >> 5)
	O = aC + N&134217472 + N&224
	T = *(*int64)(unsafe.Add(a, uint32(O)))
	U = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(U^-1) == 0 {
		goto b
	}
m:
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(c)>>9)))) = uint8(aE)
b:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto n
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto d
	}
n:
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	s = 4679403840070483968
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	t = 4679438474686758912
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	Fn1163(m, b+320, b+128, b+112)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	aH = Fn2579(m, aG+23, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(aH)
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn1694(m, b+288, b+96, b+80, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if p < 6 {
		goto c
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aO) == 0) != 0 {
		goto c
	}
	if p|128 == 195 {
		goto c
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	w = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn1127(m, b+272, b+48, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
o:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4679434626396061696
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1168(m, l0, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.G0 = b + 352
	return
e:
	al = Fn2503(m, A, 37)
	a = m.M
	c = al
	goto f
g:
	at = Fn2503(m, F, 7)
	a = m.M
	i = at
	goto h
i:
	I = G
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(J)
	goto l
a:
	return
d:
	Fn2501(m, 42, 68376)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	goto o
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, r, s, f, t, u, g, h, i, v, w, j, x, y, z int64
	var A, k, B, l, n, o, C, D, p, E, F, G, H, I, J, q int64
	var K, b, L, c, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj float64
	d = 0
	K = m.G0
	b = K - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	c = L + l1
	aa = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aa
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	Fn2612(m, b+272, b+160, 69928, 1083248)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if s != 1 {
		goto c
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(ab, float64(0)) != 0 {
		goto d
	}
c:
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn2612(m, b+272, b+144, 69928, 1083320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if u != 1 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(ad, float64(-1)) != 0 {
		goto b
	}
d:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	if g == 0 {
		goto e
	}
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	Fn1531(m, b+272, b+128, 69928, b+112, 1083392, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	if j == 0 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn1531(m, b+192, b+96, 69944, b+80, 1083464, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ag
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn2612(m, b+192, b+64, 68536, 1083536)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if S != 0 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto b
	}
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	if l == 0 {
		goto g
	}
	n = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1531(m, b+192, b+48, 68536, b+32, 1083608, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	aj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aj
	if p == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1531(m, b+192, b+16, 4392, b, 1083680, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
j:
	m.G0 = b + 320
	return
a:
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2501(m, 42, 67560)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto j
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, t, u, v, w, x, e, y, z, A, B, C, D, E, f int64
	var F, g, h, G, H, I, J, i, K, L, N, O, P, Q, R, S int64
	var j, T, k, U, V, W, X, l int64
	var Y, b, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, n, aj, ak, o int32
	var al, p, am, q, r, an, ao, ap, s, aq, ar int32
	var as, at, au, av, aw, ax float64
	c = 0
	Y = m.G0
	b = Y - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if t != d {
		goto h
	}
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(as, float64(0)) == 0 {
		goto d
	}
b:
	D = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2612(m, b+256, b+64, 68208, 1093472)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = au
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn2612(m, b+224, b+48, 68008, 1093544)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 4679647381896036352
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1682(m, b+256, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
j:
	m.G0 = b + 272
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if K != i {
		goto k
	}
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(av, float64(0)) != 0 {
		goto f
	}
l:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	s = ap + l1
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+224)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(s)+216)) = 4617315517961601024
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4638496509959077888
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if y != e {
		goto m
	}
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(at, float64(125)) != 0 {
		goto b
	}
	goto e
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	Z = Fn2606(m, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 1 {
		goto b
	}
	goto d
a:
	return
m:
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	ab = Fn2606(m, b+160, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto e
	}
	goto b
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Q == 1 {
		n = l4
		goto n
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn1001(m, b+256, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = b + 256
n:
	aw = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_div(float64(1000), aw)
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn1078(m, b+240, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+240))
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ak + l1
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(o)+224)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(o)+216)) = ax
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	al = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if p == al {
		goto g
	}
	if uint32(l1) < uint32(p) {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	q = int32(uint32(l1) >> 5)
	r = am + q&134217472 + q&224
	U = *(*int64)(unsafe.Add(a, uint32(r)))
	V = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if U&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(V^-1) == 0 {
		goto g
	}
o:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(l1)>>9)))) = uint8(ao)
g:
	goto c
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	ag = Fn2606(m, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto l
	}
	goto f
i:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto j
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, p, q, H, I, J, K, r, L, N, O, P, Q, s, R, S int64
	var T, U, t, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, b, u, v, ai, e, aj, ak, w, i, x, al, d, am, an, f int32
	var ao, j, k, l int32
	var y, z, A, n, g, ap, B, C, aq, D, c, E, F, G, h, ar float64
	_ = am
	o = 0
	ah = m.G0
	b = ah - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if q != 1 {
		goto h
	}
	e = base.B2i32(p == 1) & base.F64_eq(y, z)
e:
	if e != 0 {
		goto i
	}
	c = base.F64_convert_i32_u(e)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	E = float64(0)
	if base.F64_gt(c, E)|base.F64_lt(c, E) != 0 {
		goto j
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if s != 1 {
		goto k
	}
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(F, F) != 0 {
		goto b
	}
	h = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == 0 {
		goto l
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto f
	}
	if k&2147483519 == 67 {
		goto f
	}
	ar = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ar) != 0) != 0 {
		l = j
		goto m
	}
f:
	l = b
m:
	ad = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
n:
	m.G0 = b + 192
	return
h:
	u = base.I32_wrap_i64(p)
	v = base.I32_wrap_i64(q)
	if v&-129 != 67 {
		goto o
	}
	if u&-129 == 67 {
		H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
		I = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
		J = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
		K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
		ai = Fn2594(m, b+144, b+128)
		a = m.M
		e = ai
		goto e
	}
o:
	if v != u {
		c = float64(0)
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(z))
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = float64(0)
	g = base.F64_convert_i32_u(base.B2i32(r != 1) | base.F64_ne(A, n))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	if base.F64_gt(g, n)|base.F64_lt(g, n) != 0 {
		c = g
		goto a
	}
	if r == 1 {
		B = A
		goto p
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn1001(m, b+160, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+160))
	B = ap
p:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if O == 1 {
		w = l4
		goto q
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn1001(m, b+160, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto g
	}
	w = b + 160
q:
	C = float64(1)
	aq = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_eq(base.F64_div(float64(1), B), base.F64_div(C, aq)) != 0 {
		goto r
	}
	D = float64(0)
s:
	c = D
	goto a
g:
	return
r:
	D = C
	goto s
b:
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if t != 1 {
		goto t
	}
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = base.F64_ne(G, G)
d:
	h = base.F64_convert_i32_u(f)
	goto c
k:
	i = base.I32_wrap_i64(s)
	x = i & -129
	if x != 67 {
		goto u
	}
	if x == 67 {
		goto v
	}
u:
	if i != i {
		goto b
	}
	h = float64(0)
	goto c
v:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	al = Fn2594(m, b+80, b+64)
	a = m.M
	if al == 0 {
		goto b
	}
	h = float64(0)
	goto c
t:
	d = base.I32_wrap_i64(t)
	am = base.B2i32(d&-129 != 67)
	if d&-129 != 67 {
		goto w
	}
	if d&-129 == 67 {
		V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
		W = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
		X = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
		Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
		an = Fn2594(m, b+48, b+32)
		a = m.M
		f = base.B2i32(an == 0)
		goto d
	}
w:
	if d != d {
		f = 1
		goto d
	}
	f = 0
	goto d
l:
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto n
}
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, B, C, g, D, E, F, G, H, I, e, J, K, L, N, n int64
	var o, O, P, Q, R, S, T, U, V, W, X, Y, p int64
	var Z, b, aa, ab, ac, ad, ae, af, ag, ah, ai, q, aj, r, s, l int32
	var h, ak, al, am, an, i, ao, ap, j, t, u, v, w, c, aq, ar int32
	var as, x, at, au, av, aw, ax int32
	var f, y, k, z, A, ay float64
	d = 0
	Z = m.G0
	b = Z - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn2612(m, b+240, b+160, 105920, 1313792)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+240))
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	if 1 < uint64(g+-1) {
		goto f
	}
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) == 1 {
		goto d
	}
	k = f
	e = g
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	if 1 < uint64(e+-1) {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+224))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
i:
	m.G0 = b + 256
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2612(m, b+224, b+128, 105936, 1313864)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	ad = Fn2593(m, b+112, 105944, 16)
	a = m.M
	k = base.F64_convert_i32_s(ad)
	e = 2
	goto b
f:
	if g == 0 {
		k = f
		e = 0
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	ab = Fn2487(m, b+144)
	a = m.M
	if ab == 0 {
		k = f
		e = g
		goto b
	}
	goto d
e:
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn2612(m, b+208, b+80, 105968, 1313936)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	ah = Fn2579(m, ag+869, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = b + 192
	aj = 3
	r = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[2]))))
	l = r * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(ak) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = h + s
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = 7
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(h)>>4)))) = uint8(am)
	i = h
k:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(i)
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ap + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aj)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ao)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	t = i + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto l
	}
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = w + base.I32_trunc_sat_f64_u(ay)
	aq = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aq)
	ar = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(ah)
	n = 4682019578232963072
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	as = 3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(as)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	if x != 0 {
		goto n
	}
	at = Fn2581(m, 106032)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(at)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn1456(m, b+240, b+64, 1068848, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
o:
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn1682(m, b+240, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
g:
	if e == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	ae = Fn2487(m, b+96)
	a = m.M
	if ae == 0 {
		goto c
	}
	goto e
j:
	an = Fn2503(m, s, 7)
	a = m.M
	i = an
	goto k
l:
	v = t
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto o
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, r, s, f, t, u, g, h, i, v, w, j, x, y, z int64
	var A, k, B, l, n, o, C, D, p, E, F, G, H, I, J, q int64
	var K, b, L, c, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj float64
	d = 0
	K = m.G0
	b = K - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	c = L + l1
	aa = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aa
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	Fn2612(m, b+272, b+160, 69928, 1083752)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if s != 1 {
		goto c
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(ab, float64(0)) != 0 {
		goto d
	}
c:
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn2612(m, b+272, b+144, 69928, 1083824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if u != 1 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(ad, float64(-1)) != 0 {
		goto b
	}
d:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	if g == 0 {
		goto e
	}
	h = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	Fn1531(m, b+272, b+128, 69928, b+112, 1083896, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	if j == 0 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn1531(m, b+192, b+96, 69944, b+80, 1083968, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ag
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn2612(m, b+192, b+64, 68536, 1084040)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if S != 0 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto b
	}
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	if l == 0 {
		goto g
	}
	n = 4679448370291408896
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1531(m, b+192, b+48, 68536, b+32, 1084112, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	aj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aj
	if p == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1531(m, b+192, b+16, 68584, b, 1084184, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
j:
	m.G0 = b + 320
	return
a:
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2501(m, 42, 67560)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto j
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, t, u, v, w, e, f, x, y, z, A, B, C, g, h, i int64
	var j, k, D, E, F, G, H, I, J, K, L, N, O, P, c, Q int64
	var R, S, T, U, l, n, V, W, o int64
	var X, b, Y, Z, aa, ab, ac, ad, p, ae, af, ag, ah, q, ai, aj int32
	var ak, al, am int32
	var an, r, s float64
	d = 0
	X = m.G0
	b = X - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn2612(m, b+304, b+208, 68600, 1268576)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto d
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	Fn1531(m, b+272, b+192, 68600, b+176, 1268648, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	ab = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ab != 7 {
		goto e
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto c
	}
e:
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn2612(m, b+272, b+160, 4208, 1268720)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad == 0 {
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+320))
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	p = base.I32_wrap_i64(i)
g:
	j = 4679448370291408896
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	Fn1531(m, b+272, b+144, 68536, b+128, 1268792, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	Fn1531(m, b+272, b+112, 68584, b+96, 1268864, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn454(m, b+272, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn2612(m, b+288, b+64, 4208, 1268936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if c != 1 {
		goto h
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(s, r) != 0 {
		goto c
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj != 0 {
		goto g
	}
f:
	Fn2501(m, 42, 67560)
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
c:
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn1531(m, b+272, b+16, 73920, b, 1269008, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 336
	return
d:
	Fn2501(m, 42, 67560)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = base.I32_wrap_i64(c)
	if q&-129 != 67 {
		goto i
	}
	if p&-129 == 67 {
		goto j
	}
i:
	if q != p {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(r) {
		goto b
	}
	goto c
j:
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	ai = Fn2594(m, b+48, b+32)
	a = m.M
	if ai != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, k, l, u, v, w, x, y, z, A, B, d, C, D, E, F int64
	var G, n, H, I, J, K, L, N, o, O, p, P, Q, R, S, T int64
	var U, V, W, X, Y, Z, aa int64
	var ab, b, ac, ad, e, f, g, ae, af, ag, ah, ai, aj, ak, al, h int32
	var i, j int32
	var am, an, ao, q, r, ap, aq, ar, s, t, as float64
	c = 0
	ab = m.G0
	b = ab - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac != 7 {
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad == 0 {
		goto k
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	e = b + 144
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto e
	}
	if f&2147483519 == 67 {
		goto e
	}
	an = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(an) != 0) != 0 {
		g = e
		goto l
	}
e:
	g = b + 128
l:
	w = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
c:
	m.G0 = b + 224
	return
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae != 7 {
		goto f
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
m:
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l3))) = C
	if 1 < uint64(d+-1) {
		goto n
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+208))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto g
	}
a:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto o
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
p:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al == 0 {
		goto q
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto j
	}
	if i&2147483519 == 67 {
		goto j
	}
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != 0) != 0 {
		j = h
		goto r
	}
j:
	j = b
r:
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
f:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn2612(m, b+192, b+112, 4488, 1299032)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		A = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
		goto m
	}
d:
	return
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn2612(m, b+160, b+80, 87784, 1298816)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	if n != 1 {
		goto s
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_eq(ap, float64(5)) != 0 {
		goto a
	}
s:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn2612(m, b+208, b+64, 87784, 1298888)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if K != 1 {
		goto t
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_eq(aq, float64(27)) != 0 {
		goto a
	}
t:
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn2612(m, b+160, b+48, 87784, 1298960)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	if o != 1 {
		goto b
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ne(ar, float64(3)) != 0 {
		goto b
	}
	goto a
n:
	if d == 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	ag = Fn2487(m, b+96)
	a = m.M
	if ag == 0 {
		goto a
	}
	goto g
h:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	goto p
o:
	if p == 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	ak = Fn2487(m, b+32)
	a = m.M
	if ak == 0 {
		goto i
	}
	goto h
q:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto c
}
func Fn612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, w, x, y, z, A, h, B, C, D, E, i, F, G, H int64
	var I, J, K, L, N, O, j, k, P, Q, R, S, T, U, l, V int64
	var W, X, Y, Z, aa, ab int64
	var ac, b, ad, c, e, ae, n, af, o, p, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, q, as, r, s, at, au int32
	var g, t, u, v, av, aw, ax, ay float64
	d = 0
	ac = m.G0
	b = ac - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ad + l1
	g = *(*float64)(unsafe.Add(a, uint32(c)+2088))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2096)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(e)
	if e != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto c
	}
g:
	t = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	if f != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+2104)) = g
	if uint32(e) < 3 {
		goto a
	}
	ae = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	if n == ae {
		goto a
	}
	if uint32(l1) < uint32(n) {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	o = int32(uint32(l1) >> 5)
	p = af + o&134217472 + o&224
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	x = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if w&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(x^-1) == 0 {
		goto a
	}
h:
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(l1)>>9)))) = uint8(ah)
a:
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2096)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(c)+2088)) = 0
	ar = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	if q == ar {
		goto c
	}
	if uint32(l1) < uint32(q) {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	r = int32(uint32(l1) >> 5)
	s = as + r&134217472 + r&224
	aa = *(*int64)(unsafe.Add(a, uint32(s)))
	ab = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if aa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ab^-1) == 0 {
		goto c
	}
i:
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(l1)>>9)))) = uint8(au)
c:
	m.G0 = b + 368
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	Fn2612(m, b+336, b+240, 68512, 1376216)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if aj != 6 {
		goto j
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn1507(m, b+272, b+144)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(h+-1) {
		goto k
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+272))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto d
	}
f:
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	ay = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1565(m, b+288, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto a
	}
b:
	return
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	Fn2612(m, b+288, b+224, 7544, 1480544)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aw
	j = *(*int64)(unsafe.Add(a, uint32(b)+296))
	ax = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn1689(m, b+256, b+208, b+192, b+176, b+160)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	Fn2612(m, b+320, b+112, 7544, 1376288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = av
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn1689(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
k:
	if h == 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	ak = Fn2487(m, b+128)
	a = m.M
	if ak == 0 {
		goto f
	}
	goto d
	goto d
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, u, v, g, h, w, x, y, z, i, j, A, B, C, D, k int64
	var E, l, F, n, G, H, I, J, K, L, N, o int64
	var O, b, P, p, q, Q, R, S, T, d, e, U, V, W, X, Y int32
	var Z int32
	var r, s, f, t, aa, ab, ac float64
	c = 0
	O = m.G0
	b = O - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	Fn2612(m, b+288, b+176, 96392, 1185488)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	h = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if h != 1 {
		goto e
	}
	if g != 1 {
		goto a
	}
	if base.F64_eq(s, r) != 0 {
		goto d
	}
a:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 320
	return
b:
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Fn1531(m, b+304, b+128, 96392, b+112, 1185560, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	d = T + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	f = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto g
	}
	t = float64(0)
	if base.F64_gt(f, t)|base.F64_lt(f, t) != 1 {
		goto c
	}
	goto a
e:
	p = base.I32_wrap_i64(g)
	q = base.I32_wrap_i64(h)
	if q&-129 != 67 {
		goto h
	}
	if p&-129 == 67 {
		goto i
	}
h:
	if q != p {
		goto a
	}
	if base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(r) {
		goto d
	}
	goto a
i:
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Q = Fn2594(m, b+160, b+144)
	a = m.M
	if Q == 0 {
		goto a
	}
	goto d
c:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = 4607182418800017408
	aa = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn2612(m, b+256, b+80, 71712, 1185632)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ab
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn2612(m, b+224, b+64, 71304, 1185704)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ac
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn1689(m, b+304, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
g:
	if e&255 == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	U = Fn2487(m, b+96)
	a = m.M
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, p, q, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, b, am, r, s, an, ao, f, g, h, ap, aq, ar, as, at, au int32
	var av, aw, t, u, i, d, ax, ay, az, aA, c, v, aB, e, aC, aD int32
	var w, aE, j, k, l, aF int32
	var x, aG, aH float64
	n = 0
	al = m.G0
	b = al - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	Fn319(m, b+288, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	x = *(*float64)(unsafe.Add(a, uint32(s)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = x
	if o != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto f
	}
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn640(m, b+256, l1, b+208, b+192, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	f = b + 160
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	aG = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0) != 0 {
		h = f
		goto h
	}
c:
	h = b + 144
h:
	I = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
b:
	m.G0 = b + 304
	return
a:
	return
i:
	Fn2501(m, 42, 67560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn319(m, b+224, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn2612(m, b+256, b+128, 87936, 1280888)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	Fn319(m, b+272, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn2612(m, b+224, b+112, 88816, 1280960)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Fn2612(m, b+240, b+96, 89152, 1281032)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if au == 0 {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1531(m, b+224, b+80, 87936, b+64, 1281104, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	aw = 3
	t = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[2]))))
	i = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if uint32(ax) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = d + u
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = 72
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(d)>>4)))) = uint8(az)
	c = d
k:
	v = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	e = aB + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn2575(m, c, 0, b+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn2575(m, c, 1, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = r + c
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = -2234207627640832
	*(*int32)(unsafe.Add(a, uint32(w))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto d
	}
	if k&2147483519 == 67 {
		goto d
	}
	aH = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0) != 0 {
		l = j
		goto m
	}
d:
	l = b
m:
	ah = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto b
g:
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto b
j:
	aA = Fn2503(m, u, 72)
	a = m.M
	c = aA
	goto k
l:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto b
}
func Fn684(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, u, Y, v, e, w, x, y, z, Z, aa, ab, ac, ad, ae, af int64
	var ag, A, B, ah, ai, C, D, g, E, aj, ak, F, al, am, an int64
	var ao, b, p, G, h, q, ap, c, H, aq, I, r, ar, as, at, au int32
	var av, aw, ax, J, ay, K, L, s, i, az, aA, aB, aC, j, aD, aE int32
	var k, N, O, P, aF, aG, aH, aI, aJ, Q, R, t, l, aK, aL, aM int32
	var aN, n, aO, aP, o, S, T, U, d, aQ, aR, V, aS, aT, aU, aV int32
	var aW, aX, aY, W, X, aZ, a0, a1 float64
	f = 0
	ao = m.G0
	b = ao - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	G = p + l1
	aW = *(*float64)(unsafe.Add(a, uint32(G)+2168))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aW
	u = int64(*(*uint8)(unsafe.Add(a, uint32(G)+2176)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	h = b + 304
	q = b + 200
	ap = m.G0
	c = ap - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if H == 6 {
		goto f
	}
	if H != 33 {
		goto g
	}
	aq = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(q)))
	r = I + base.I32_trunc_sat_f64_u(aX)
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar == aq {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if as != 0 {
		goto i
	}
h:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
b:
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	Fn1221(m, h, c)
	a = m.M
c:
	m.G0 = c + 48
	z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(z+-1) {
		goto j
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+304))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto d
	}
e:
	Fn2501(m, 42, 68104)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(au+base.I32_trunc_sat_f64_u(aY))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[34]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aw)>>4) & 1)
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto c
i:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = *(*int64)(unsafe.Add(a, uint32(I+at)))
	if e == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
d:
	J = b + 336
	ay = 4
	K = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[2]))))
	s = K * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(az) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = i + L
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(i)>>4)))) = uint8(aB)
	j = i
l:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(j)
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aE + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	N = j + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto m
	}
	P = O
n:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn2612(m, b+320, b+168, 328, 1271528)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	Fn1148(m, b+288, b+152, b+136)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -2251799813685248
	A = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn1718(m, b+288, b+120, b+104, b+88, 0, b+280)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn986(m, b+288, b+72, b+56, b+40)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aJ = 3
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[2]))))
	t = Q * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(aK) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = l + R
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(l)>>4)))) = uint8(aM)
	n = l
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aJ)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	S = n + 16
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto q
	}
	U = T
r:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = U
	a1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = p + base.I32_trunc_sat_f64_u(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aj)
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aZ
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	aR = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aR)
	V = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if V != 0 {
		goto s
	}
	aS = Fn2581(m, 100592)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = base.F64_convert_i32_u(aS)
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn1456(m, b+288, b+24, 1065392, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
t:
	m.G0 = b + 368
	return
j:
	if z == 0 {
		goto e
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ax = Fn2487(m, b+184)
	a = m.M
	if ax == 0 {
		goto e
	}
	goto d
k:
	aC = Fn2503(m, L, 7)
	a = m.M
	j = aC
	goto l
m:
	P = N
	goto n
a:
	return
o:
	aN = Fn2503(m, R, 7)
	a = m.M
	n = aN
	goto p
q:
	U = S
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(V)
	goto t
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, p int64
	var as, b, at, q, r, s, au, av, aw, t, u, v, ax, w, x, y int32
	var z, ay, A, B, C, D, E, az, aA, aB, aC int32
	var c, F, h, G, d, H, i, I, e, J, j, K, g, f, L, k float64
	var N, O, l, P float64
	n = 0
	as = m.G0
	b = as - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if o == 1 {
		q = l4
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn1001(m, b+208, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = b + 208
b:
	c = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto c
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
d:
	if s&4194048 == 0 {
		goto e
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn2612(m, b+192, b+128, 88040, 1262168)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn2612(m, b+176, b+112, 87720, 1262240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if aa == 1 {
		t = b + 208
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn1001(m, b+176, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = b + 176
f:
	d = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if ad == 1 {
		w = b + 192
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn1001(m, b+160, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = b + 160
i:
	e = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
k:
	z = y & v
	if o == 1 {
		A = l4
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn1001(m, b+176, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = b + 176
l:
	g = base.F64_convert_i32_s(z)
	f = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
n:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		E = z
		goto o
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		D = 0
		goto p
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), O)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto q
	}
	P = l
r:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
p:
	E = D
o:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(E | C)
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto s
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn1531(m, b+176, b+48, 88040, b+32, 1262312, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn187(m, b+176, l1, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 224
	return
a:
	return
c:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		r = 0
		goto t
	}
	F = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto u
	}
	G = h
v:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
t:
	s = r
	goto d
u:
	G = base.F64_add(h, F)
	goto v
s:
	Fn2501(m, 42, 67560)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		u = 0
		goto w
	}
	H = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), H)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto x
	}
	I = i
y:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
w:
	v = u
	goto h
x:
	I = base.F64_add(i, H)
	goto y
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		x = 0
		goto z
	}
	J = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto A
	}
	K = j
B:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
z:
	y = x
	goto k
A:
	K = base.F64_add(j, J)
	goto B
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		B = 0
		goto C
	}
	L = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), L)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto D
	}
	N = k
E:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
C:
	C = B
	goto n
D:
	N = base.F64_add(k, L)
	goto E
q:
	P = base.F64_add(l, O)
	goto r
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, D, E, F, G, H, I, p, q, J, K, L, N, O, P int64
	var r, Q, R, S, T, U, s, d, V, W, X, t int64
	var Y, b, Z, c, e, u, aa, ab, ac, f, g, ad, v, ae, w, x int32
	var af, ag, ah, ai, y, aj, z, A, ak, al, am, h, an, ao, ap, aq int32
	var ar, as, at int32
	var i, B, au, j, k, av, l, C, aw float64
	n = 0
	Y = m.G0
	b = Y - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Z + l1
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = i
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o != 1 {
		goto h
	}
	if e != 1 {
		goto b
	}
	if base.F64_ne(B, i) != 0 {
		goto b
	}
a:
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 4607182418800017408
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	l = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto i
	}
	C = float64(0)
	if base.F64_gt(l, C)|base.F64_lt(l, C) != 1 {
		goto d
	}
e:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 224
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn2612(m, b+208, b+96, 4208, 1142144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ac != 7 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	p = base.I64_extend_i32_u(f)
	if f != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
m:
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn1531(m, b+208, b+80, 4208, b+64, 1142216, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+208))
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = av
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto a
	}
n:
	ai = 0
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	if y == ai {
		goto f
	}
	if uint32(l1) < uint32(y) {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	z = int32(uint32(l1) >> 5)
	A = aj + z&134217472 + z&224
	Q = *(*int64)(unsafe.Add(a, uint32(A)))
	R = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if Q&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(R^-1) == 0 {
		goto f
	}
o:
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(l1)>>9)))) = uint8(al)
f:
	goto a
h:
	u = base.I32_wrap_i64(o)
	if u&-129 != 67 {
		goto p
	}
	if e&127 == 67 {
		goto q
	}
p:
	if u != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(B) != base.I32_trunc_sat_f64_u(i) {
		goto b
	}
	goto a
q:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	aa = Fn2594(m, b+128, b+112)
	a = m.M
	if aa != 0 {
		goto a
	}
	goto b
c:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
	if f == 0 {
		goto j
	}
	goto m
l:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = k
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(q)
	g = base.I32_wrap_i64(q)
	if !(2 < uint32(g)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2352)) = uint8(g)
		*(*float64)(unsafe.Add(a, uint32(c)+2344)) = k
		goto a
	}
	ad = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if v == ad {
		goto g
	}
	if uint32(l1) < uint32(v) {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(l1) >> 5)
	x = ae + w&134217472 + w&224
	J = *(*int64)(unsafe.Add(a, uint32(x)))
	K = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if J&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(K^-1) == 0 {
		goto g
	}
r:
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(l1)>>9)))) = uint8(ag)
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+2352)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+2344)) = k
	goto n
d:
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = 4607182418800017408
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	aw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aw
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = Fn2579(m, ap+682, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aq)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn1682(m, b+160, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	goto e
i:
	if h&255 == 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	an = Fn2487(m, b+48)
	a = m.M
	if an != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, x, i, y, j, k, h, e, z, A, B, C, f, D, E int32
	var g, l, n, o, p, c, F, G, H, I, q, J, K, L, N, O int32
	var P, Q, R, S, T, U, V int32
	var W, X, Y, r, s, Z float64
	var aa, ab, d, t, ac, ad, ae, af, ag, u, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, v int64
	w = m.G0
	b = w - 336
	m.G0 = b
	Fn693(m, b+304, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(l6)))
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	X = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	i = b + 288
	y = 7
	j = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[2]))))
	h = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(z) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = e + k
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = 7
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(e)>>4)))) = uint8(B)
	f = e
f:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(f)
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	g = E + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(y)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	l = f + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto g
	}
	o = n
h:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = p + base.I32_trunc_sat_f64_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ab)
	F = 1793
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aa)
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(G)
	H = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(H)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d
	I = 7
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(I)
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	if q != 0 {
		goto i
	}
	J = Fn2581(m, 90448)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(J)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn1456(m, b+320, b+256, 1059200, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	Fn691(m, b+320, l1, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+320))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto b
	}
c:
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn367(m, b+320, l1, b+160, b+144, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn681(m, l6, l1, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if S != 7 {
		goto l
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto d
	}
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn696(m, b+320, l1, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn697(m, b+320, l1, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
n:
	m.G0 = b + 336
	return
a:
	return
e:
	C = Fn2503(m, k, 7)
	a = m.M
	f = C
	goto f
g:
	o = l
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto j
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn695(m, b+320, l1, b+192, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
k:
	if u == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	O = Fn2487(m, b+208)
	a = m.M
	if O == 0 {
		goto c
	}
	goto b
m:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto n
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, x, y, z, A, d, j, B, C, D, E, k, F, G, H, I int64
	var l, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, n int64
	var ai, b, aj, ak, o, al, p, q, h, e, am, an, ao, ap, f, aq int32
	var ar, g, r, s, t, u, c, as, v, at, au, av, aw, w, ax, ay int32
	var az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI float64
	i = 0
	ai = m.G0
	b = ai - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	Fn2612(m, b+320, b+240, 101656, 1281392)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l4))) = aE
	Fn693(m, b+288, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	o = b + 256
	al = 5
	p = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[2]))))
	h = p * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(am) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = e + q
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = 7
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(e)>>4)))) = uint8(ao)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(f)
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ar + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(al)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	r = f + 16
	s = 2147483647
	if uint32(r) < uint32(s) {
		goto f
	}
	t = s
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = u + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aF
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	as = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(as)
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	if v != 0 {
		goto h
	}
	at = Fn2581(m, 91408)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(at)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	Fn1456(m, b+304, b+224, 1059992, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	if base.I32_wrap_i64(k) == 0 {
		goto j
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	Fn1531(m, b+320, b+192, 91392, b+176, 1281464, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l6)))
	w = base.I32_trunc_sat_f64_u(aH)
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if l != 0 {
		goto k
	}
	if w != 0 {
		goto b
	}
c:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn688(m, l5, l1, b+128, b+112, b+96)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if az != 7 {
		goto l
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto m
	}
l:
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn696(m, b+320, l1, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn689(m, b+320, l1, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
o:
	m.G0 = b + 336
	return
a:
	return
d:
	ap = Fn2503(m, q, 7)
	a = m.M
	f = ap
	goto e
f:
	t = r
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(v)
	goto i
j:
	Fn2501(m, 42, 67560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn1531(m, b+320, b+160, 71024, b+144, 1281536, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
k:
	if l != 7 {
		goto b
	}
	if w == 0 {
		goto c
	}
	goto b
n:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto o
}
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, z, A, B, C, d, j, D, E, F, G, k, l, n, H, I int64
	var o, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, p int64
	var ai, b, aj, ak, q, al, r, s, h, e, am, an, ao, ap, f, aq int32
	var ar, g, t, u, v, w, c, as, x, at, au, av, aw, y, ax, ay int32
	var az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI float64
	i = 0
	ai = m.G0
	b = ai - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	Fn2612(m, b+336, b+240, 101656, 1281896)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+336))
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l4))) = aE
	Fn693(m, b+304, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+304))
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	q = b + 272
	al = 5
	r = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[2]))))
	h = r * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(am) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = e + s
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = 7
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(e)>>4)))) = uint8(ao)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(f)
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ar + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(al)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	t = f + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto f
	}
	v = u
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = w + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aF
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	as = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(as)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	if x != 0 {
		goto h
	}
	at = Fn2581(m, 91408)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(at)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	Fn1456(m, b+320, b+224, 1059992, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	if base.I32_wrap_i64(k) == 0 {
		goto j
	}
	l = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1531(m, b+336, b+192, 87784, b+176, 1281968, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l5)))
	y = base.I32_trunc_sat_f64_u(aH)
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if o != 0 {
		goto k
	}
	if y != 0 {
		goto b
	}
c:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn688(m, l5, l1, b+128, b+112, b+96)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if az != 7 {
		goto l
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto m
	}
l:
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn696(m, b+336, l1, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn689(m, b+336, l1, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
o:
	m.G0 = b + 352
	return
a:
	return
d:
	ap = Fn2503(m, s, 7)
	a = m.M
	f = ap
	goto e
f:
	v = t
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto i
j:
	Fn2501(m, 42, 67560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn1531(m, b+336, b+160, 71024, b+144, 1282040, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
k:
	if o != 7 {
		goto b
	}
	if y == 0 {
		goto c
	}
	goto b
n:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto o
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, s, t, f, u, v, w, x, g, y, z, h, A, B, C, D int64
	var i, E, F, j, G, H, k, l, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, n int64
	var V, a, W, X, Y, Z, aa, d, ab, ac, ad, ae, af int32
	var o, p, q, r, e, ag float64
	c = 0
	V = m.G0
	a = V - 384
	m.G0 = a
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
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = t
	Fn2612(m, a+352, a+224, 94248, 1201040)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(f+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+352))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto b
	}
e:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	m.G0 = a + 384
	return
a:
	return
h:
	Fn2501(m, 42, 67560)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	Fn727(m, a+368, a+192)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(g+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+368))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto c
	}
	e = float64(94136)
f:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = e
	A = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	B = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	D = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	Fn1683(m, a+320, a+160, a+144)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if d < 6 {
		goto d
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0) != 0 {
		goto d
	}
	if d|128 == 195 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = F
	j = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Fn1127(m, a+304, a+128, a+112)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	Fn1168(m, a+288, a+96, a+80)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	Fn568(m, a+272, a+64, a+48, a+32)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	Fn1531(m, a+368, a+16, 94248, a, 1201832, 1)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
g:
	if f == 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = v
	X = Fn2487(m, a+208)
	b = m.M
	if X != 0 {
		goto e
	}
	goto b
c:
	e = float64(4392)
	goto f
i:
	if g == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	Z = Fn2487(m, a+176)
	b = m.M
	if Z == 0 {
		goto c
	}
	e = float64(94136)
	goto f
d:
	G = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = H
	goto j
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, u, v, e, f, w, x, y, z, g, h, A, B, i, j, C int64
	var D, E, F, G, k, l, H, I, J, K, n, o, L, N, O, P int64
	var Q, R, p int64
	var S, b, T, d, U, V, q, r, W, X, Y, Z, aa int32
	var ab, s, t, ac float64
	c = 0
	S = m.G0
	b = S - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn2612(m, b+352, b+192, 93024, 1162808)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto c
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	f = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	Fn1127(m, b+336, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn1168(m, b+272, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if j != 1 {
		goto g
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(s, t) != 0 {
		goto b
	}
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 368
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	goto f
h:
	Fn2501(m, 42, 67560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if d < 6 {
		goto e
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ac) == 0) != 0 {
		goto e
	}
	if d|128 == 195 {
		goto e
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	l = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn1127(m, b+320, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
i:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn1168(m, b+304, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if G == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn1531(m, b+208, b+16, 93024, b, 1162880, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
g:
	q = base.I32_wrap_i64(i)
	r = base.I32_wrap_i64(j)
	if r&-129 != 67 {
		goto j
	}
	if q&-129 == 67 {
		goto k
	}
j:
	if r != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t) {
		goto b
	}
	goto d
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	W = Fn2594(m, b+112, b+96)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
e:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	goto i
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, u, h, v, w, x, y, z, e, A, B, C, D, E, F, G int64
	var f, H, I, J, K, L, N, O, P, j, Q, R, S, T int64
	var U, b, V, W, X, Y, Z, aa, ab, ac, k, ad, ae, af, l, ag int32
	var n, o, p, ah, c, q, ai, g, aj, r, s, t, i float64
	d = 0
	U = m.G0
	b = U - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	if 1 < uint64(h+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
d:
	ah = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = ah
h:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = c
	if 1 < uint64(e+-1) {
		goto i
	}
	q = float64(0)
	if base.F64_gt(c, q)|base.F64_lt(c, q) == 1 {
		goto e
	}
	f = e
	g = c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	aa = Fn2593(m, b+80, 30872, 5)
	a = m.M
	if aa == 0 {
		goto j
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ac + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1360)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	aj = *(*float64)(unsafe.Add(a, uint32(k)+1352))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aj
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn2612(m, b+192, b+64, 68448, 1169936)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn1683(m, b+176, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(j+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+176))
	s = float64(0)
	i = base.F64_convert_i32_s(base.F64_gt(r, s) | base.F64_lt(r, s))
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 256
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn2612(m, b+240, b+144, 94288, 1169792)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	c = p
	goto h
g:
	if h == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	V = Fn2487(m, b+160)
	a = m.M
	if V == 0 {
		goto d
	}
	goto c
a:
	return
e:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn2612(m, b+208, b+112, 94288, 1169864)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn1699(m, b+240, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = G
	g = ai
	goto b
i:
	if e == 0 {
		f = 0
		g = c
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	X = Fn2487(m, b+128)
	a = m.M
	if X == 0 {
		f = e
		g = c
		goto b
	}
	goto e
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	ag = Fn2593(m, b, 93288, 8)
	a = m.M
	if ag != 0 {
		goto l
	}
	t = float64(0)
m:
	i = t
	goto f
k:
	if j == 0 {
		l = ab
		goto n
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	af = Fn2487(m, b+16)
	a = m.M
	l = af
n:
	i = base.F64_convert_i32_s(l)
	goto f
l:
	t = float64(1)
	goto m
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, y, z, o, A, B, C, D, E, F, G, H, p, q, d, r int64
	var s, t, I, c, J, K, L, N int64
	var O, b, P, i, e, Q, R, S, T, U, l, V, u, v, w, n int32
	var j, W, X, Y, f, k, x, Z, aa, ab, ac int32
	var g float64
	_, _ = Q, R
	h = 0
	O = m.G0
	b = O - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	Fn2612(m, b+368, b+208, 87784, 1236320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	o = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if o != 1 {
		goto f
	}
	if base.F64_eq(g, float64(5)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(27)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(6)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(3)) != 0 {
		goto c
	}
d:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	u = 72
	v = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[2]))))
	n = v * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if uint32(W) <= uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = j + w
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(j)>>4)))) = uint8(u)
	f = j
h:
	k = V + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	p = 4648128231818395648
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	Fn2574(m, f, x, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	r = 4648128231818395648
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(f)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn776(m, b+400, b+176, b+160, b+144, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn984(m, b+272, b+112, b+96, b+80, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn2499(m, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 416
	return
b:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn2612(m, b+400, b, 87856, 1236392)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = b + 400
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn2612(m, b+400, b+32, 87856, 1236464)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn2612(m, b+384, b+16, 72688, 1236536)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = b + 384
	goto e
f:
	i = base.I32_trunc_sat_f64_u(g)
	e = base.I32_wrap_i64(o)
	Q = base.B2i32(e != 1)
	if e != 1 {
		goto i
	}
	if i == 5 {
		goto b
	}
i:
	if e != 1 {
		goto j
	}
	if i == 27 {
		goto b
	}
j:
	R = base.B2i32(e != 1)
	if e != 1 {
		goto k
	}
	if i == 6 {
		goto b
	}
k:
	if e != 1 {
		goto d
	}
	if i != 3 {
		goto d
	}
	goto c
g:
	Y = Fn2503(m, w, u)
	a = m.M
	f = Y
	goto h
}
func Fn953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, O, b, v, n, w, P, o, Q, R, x, y, S, T, z, p int32
	var q, c, A, U, V, B, W, C, X, D, E, d, F, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, G, H, r, I, J, ah, s, ai, aj int32
	var g, K, ak, al, h, am, an, ao, i, e, j, ap, aq, ar, as, at int64
	var au, av, aw, L, ax, ay, az, aA, aB, aC, aD, N int64
	var k, t, aE, l, f, aF, aG float64
	_, _, _, _, _, _ = R, T, U, Z, ab, ad
	u = 0
	O = m.G0
	b = O - 272
	m.G0 = b
	v = -1
	g = 0
	k = float64(0)
	n = u
	w = u
e:
	if v != 1 {
		goto f
	}
	e = g
	f = k
	d = n
	F = w
g:
	if F != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+232)) = f
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn1682(m, b+184, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = aa + -1
i:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 272
	return
a:
	ag = int32(m.ExcTag)
	aC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ag == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	ak = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn2612(m, b+232, b+128, 65040, 1051704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = b + 240
	h = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if h == 0 {
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+232))
	if h != 7 {
		i = h
		l = t
		goto b
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		i = h
		l = t
		goto b
	}
l:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	am = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	Fn2612(m, b+216, b+112, 65056, 1051776)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+216))
	i = ao
	l = aE
b:
	R = 0
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = y
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	if x < S {
		C = y
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	T = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	if z <= p {
		A = p
		goto m
	}
	q = p
n:
	if q != 0 {
		goto o
	}
	c = 8
p:
	if c < z {
		q = c
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	A = c
m:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	B = Fn906(m, V, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = B
	if B != 0 {
		goto q
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	D = X + C*164 + -164
	E = b + 148
	if E == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	e = i
	f = l
	d = o
	F = 0
	goto g
q:
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	C = W
	goto c
o:
	c = q << 1
	goto p
r:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = ac + -1
	at = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	ad = 8
	au = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	av = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn2612(m, b+168, b+96, 65056, 1051848)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	aF = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	ay = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn1682(m, b+152, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto i
j:
	G = int32(aC)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 148
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if J == 0 {
		goto d
	}
	if I == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if ah == I {
		goto s
	}
	s = 0
t:
	if s != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(b)+268))
		aG = *(*float64)(unsafe.Add(a, uint32(b)+256))
		aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
		v = s
		g = aD
		k = aG
		n = ai
		w = H
		goto e
	}
	Fn20(m, r, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	s = J
	goto t
}
func Fn970(m *base.Module) {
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
	aR = *(*int32)(unsafe.Add(a, _consts[52]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[53]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(Y) < uint32(aT) {
		Z = X
		goto n
	}
c:
	aU = Fn2540(m, E, W)
	a = m.M
	Z = aU
n:
	if Z != 0 {
		goto o
	}
	aa = 0
	aV = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(aV+d<<3))) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*uint8)(unsafe.Add(a, uint32(aW+d))) = uint8(aa)
	aX = *(*int32)(unsafe.Add(a, _consts[55]))
	ab = aX + d<<2
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aY == aa {
		goto p
	}
	aZ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[56]))
	if ac == aZ {
		goto q
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[57]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	a4 = Fn906(m, l, ag<<2)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[52]))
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
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	if A == a6 {
		O = z
		goto d
	}
	ak = A & 3
	a7 = 0
	al = *(*int32)(unsafe.Add(a, _consts[58]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a9 == a8 {
		goto x
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[60]))
	au = (O - bb) << 1
	av = 512
	if uint32(av) < uint32(au) {
		goto y
	}
	aw = av
z:
	*(*int32)(unsafe.Add(a, _consts[61])) = aw
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bc
x:
	if J == 0 {
		goto A
	}
	aL = 3
	*(*int64)(unsafe.Add(a, _consts[62])) = aL
	*(*int64)(unsafe.Add(a, _consts[63])) = aL
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[65])) = base.F64_convert_i32_u(y)
	m.Host.Op(m, int32(12), int32(2))
	a = m.M
A:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[66]))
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
	bf = *(*int32)(unsafe.Add(a, _consts[67]))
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
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aA) < uint32(bg) {
		aB = az
		goto E
	}
h:
	bh = Fn2540(m, F, ay)
	a = m.M
	aB = bh
E:
	if aB != 0 {
		S = h
		j = n
		o = i
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(bi+B))) = 0
	if i != h {
		aD = h
		R = n
		goto F
	}
	aC = h<<1 + 64
	bj = Fn906(m, n, aC<<2)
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
	bk = *(*int32)(unsafe.Add(a, _consts[66]))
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
	*(*int64)(unsafe.Add(a, _consts[62])) = aM
	*(*int64)(unsafe.Add(a, _consts[63])) = aM
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, _consts[65])) = base.F64_convert_i32_u(j)
	m.Host.Op(m, int32(17), int32(2))
	a = m.M
	p = j
e:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 1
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
	bm = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))+-4))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[69]))) = C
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
	bn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aJ)&65535)%64))<<(uint(aI)%32)+-4))) = bn
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70]))) = C
	goto i
}
func Fn1036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, O, P, d, v, Q, R, S, w, T, U, V, W, X, x, Y int64
	var Z, aa, y, ab, ac, ad, ae, af, ag int64
	var ah, b, h, z, ai, A, B, i, k, l, C, n, o, D, aj, E int32
	var F, r, p, ak, al, am, an, e, G, H, q, I, J, s, c, K int32
	var f, ao, ap, aq, L, ar, as, at, au, N, t, av int32
	var aw, g, u float64
	j = 0
	ah = m.G0
	b = ah - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&-129 == 67 {
		goto c
	}
	if h < 6 {
		goto c
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = base.I32_trunc_sat_f64_u(aw)
	if base.B2i32(h == 7)&base.B2i32(z == 0) != 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn1122(m, b+208, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto e
	}
	i = base.I32_trunc_sat_f64_s(g)
k:
	k = 0
	if k < i {
		goto l
	}
	l = k
m:
	C = 4
	if C < l {
		goto n
	}
	n = C
o:
	if 16777217 <= l {
		goto p
	}
	o = n << 3
	D = o + 16
	if uint32(D) < 8193 {
		goto q
	}
	aj = Fn2503(m, D, 72)
	a = m.M
	e = aj
f:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	q = H + e
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	I = e + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	if o == G {
		goto r
	}
	base.MemoryFill(m, H+I, int32(0), o)
r:
	if i < 1 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	s = J + z
	c = k
t:
	switch h + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto u
	case 5:
		goto v
	default:
	}
	if h == 195 {
		goto g
	}
u:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(c)
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn1121(m, b+208, b+32, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
h:
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn2586(m, b+208, e, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	N = c + 1
	if N < c {
		goto w
	}
	t = N
x:
	if t < i {
		c = t
		goto t
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = b + 224
	return
c:
	Fn2501(m, 42, 5296)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	if base.F64_lt(g, float64(0)) != 0 {
		goto y
	}
	A = 2147483647
z:
	if base.F64_ne(g, g) != 0 {
		goto A
	}
	B = A
B:
	i = B
	goto k
y:
	A = -2147483648
	goto z
A:
	B = 0
	goto B
l:
	l = i
	goto m
n:
	n = l
	goto o
p:
	Fn2571(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[71]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	r = E * 12
	p = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if !(uint32(ak) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = p + F
		al = *(*int32)(unsafe.Add(a, _consts[5]))
		am = 72
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(p)>>4)))) = uint8(am)
		e = p
		goto f
	}
	an = Fn2503(m, F, 72)
	a = m.M
	e = an
	goto f
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	goto h
b:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	goto i
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	goto b
g:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(c)
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn1086(m, b+192, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
v:
	u = base.F64_convert_i32_s(c)
	if -1 < c {
		f = c
		goto C
	}
	if base.F64_gt(u, float64(0)) != 0 {
		goto D
	}
	K = 0
E:
	f = K
C:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(u, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ao) <= uint32(f) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(ap) <= uint32(f) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = *(*int64)(unsafe.Add(a, uint32(J+aq+f<<3)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	goto b
D:
	K = -1
	goto E
j:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn1121(m, b+176, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
F:
	if d&4398046511104 != 0 {
		L = b + 208
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
w:
	t = 2147483647
	goto x
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ba, b, ab, bb, e, ac, D, bc, bd, E, ad, ae, f, af, g, ag int32
	var ah, be, h, k, bf, bg, bh, F, bi, ai, G, r, bj, bk, aj, bl int32
	var bm, bn, bo, ak, al, H, s, bp, bq, br, am, bs, i, l, bt, bu int32
	var bv, I, bw, an, J, t, bx, by, ao, bz, bA, bB, bC, n, ap, K int32
	var L, aq, ar, as, at, au, u, av, bD, aw, v, bE, w, x, ax, o int32
	var ay, az, p, N, bF, O, P, bG, aA, y, aB, aC, aD, aE, aF, aG int32
	var Q, R, aH, bH, bI, aI, aJ int32
	var aK, aL, bJ, bK, bL, bM, bN, bO, aM, bP, bQ, aN, S, bR, bS, aO int64
	var aP, T, aQ, U, aR, aS, z, aT, aU, aV, bT, bU, bV, aW, V, bW int64
	var bX, aX, aY, W, aZ, X, a0, a1, A, a2, a3, a4, bY, Y, a5, bZ int64
	var b0, b1 int64
	var b2, b3, b4, b5, j, a6, a7, c, a8, Z, a9, aa, B, b6, C, d float64
	var q float64
	_, _, _, _, _, _ = bg, bl, bo, bu, bz, bC
	ba = m.G0
	b = ba - 64
	m.G0 = b
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aK == 0 {
		goto q
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = base.B2i32(aK != 0) | base.B2i32(base.I32_trunc_sat_f64_u(b2) != 0)
r:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	Fn1418(m, b+48, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bM
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = base.I32_trunc_sat_f64_u(b3)
	D = *(*int32)(unsafe.Add(a, uint32(e+ac)))
	if ab != 0 {
		goto s
	}
	f = D
a:
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aM == 195 {
		a5 = aM
		a9 = a8
		goto g
	}
	af = e + base.I32_trunc_sat_f64_u(a8)
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = g + 6
	if uint32(ag) < 8193 {
		goto t
	}
	ah = 195
	be = m.G0
	h = be - 32
	m.G0 = h
	k = ag
h:
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	if bf != 0 {
		goto u
	}
	Fn2505(m)
	a = m.M
	goto h
q:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l3))) = aL
	ab = 0
	goto r
f:
	return
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc != 1 {
		goto v
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = b4
w:
	E = 0
	a6 = float64(0)
	if base.F64_gt(j, a6)|base.F64_lt(j, a6) != 1 {
		f = E
		goto a
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = j
		goto x
	}
	a7 = base.F64_trunc(j)
	if base.F64_eq(a7, float64(0)) != 0 {
		f = E
		goto a
	}
	c = a7
x:
	if base.F64_le(c, float64(0)) != 0 {
		f = E
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(D)) != 0 {
		f = D
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_s(c)
	goto a
v:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	Fn989(m, b+48, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	j = b5
	goto w
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto y
	}
	ad = 2147483647
z:
	if base.F64_ne(c, c) != 0 {
		goto A
	}
	ae = ad
B:
	f = ae
	goto a
y:
	ad = -2147483648
	goto z
A:
	ae = 0
	goto B
g:
	u = base.I32_trunc_sat_f64_u(a9)
	aa = float64(0)
	if base.I32_wrap_i64(a5) != 0 {
		goto C
	}
	if u == 0 {
		q = aa
		goto b
	}
C:
	av = *(*int32)(unsafe.Add(a, uint32(e+u)))
	if av != -1 {
		y = av
		goto D
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	B = float64(0)
	bD = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)))
	v = aw + base.I32_trunc_sat_f64_u(b6)
	bE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(aw+(bE-w)+-4)))
	if x < bD {
		d = B
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < ax {
		P = ax
		goto j
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_wrap_i64(b1)
	if 83 <= o {
		goto E
	}
	p = 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < N {
		goto F
	}
	if x < w {
		d = B
		goto c
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(p)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto k
	}
	O = base.I32_trunc_sat_f64_s(C)
G:
	if O < 0 {
		d = B
		goto c
	}
	P = O
j:
	d = base.F64_convert_i32_u(P)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aA = base.I32_trunc_sat_f64_s(d)
H:
	y = aA
D:
	aB = f - y
	if aB < 0 {
		q = aa
		goto b
	}
	if 1 <= y {
		goto I
	}
	q = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 64
	return
e:
	if g < 1 {
		goto m
	}
	ap = 4
	K = n + e + ap
	L = af + ap
	aq = g
J:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(ar) <= 255 {
		goto K
	}
	Y = 0
	Z = float64(0)
L:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l2))) = Z
	a5 = Y
	a9 = Z
	goto g
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[71]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[2]))))
	H = ak * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(bp) <= uint32(s) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = s + al
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	br = 195
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(s)>>4)))) = uint8(br)
	n = s
	goto e
N:
	n = aj
	goto e
O:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	bT = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bT) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[74]))
	bo = Fn2475(m, bn, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))) = r + ai
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(r)>>4)))) = uint8(ah)
	aj = r
	goto n
u:
	bg = 0
	bP = *(*int64)(unsafe.Add(a, _consts[75]))
	bQ = *(*int64)(unsafe.Add(a, _consts[76]))
	aN = bP + bQ
	S = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	bR = *(*int64)(unsafe.Add(a, _consts[78]))
	if bR < 51 {
		U = S
		goto Q
	}
	bS = *(*int64)(unsafe.Add(a, _consts[79]))
	aO = bS << 1
	aP = 134217728
	if aO < aP {
		goto R
	}
	T = aP
S:
	if S < T {
		goto T
	}
	aQ = S
U:
	U = aQ
Q:
	aR = 134217728
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(aS) < uint64(aR) {
		goto V
	}
	z = 0
W:
	aT = 1048576
	if uint64(aT) < uint64(z) {
		goto X
	}
	aU = aT
Y:
	if uint64(z) < uint64(U) {
		goto Z
	}
	aV = U
aa:
	if aN < aV {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, aN)
	a = m.M
ab:
	if uint32(k) < 8193 {
		goto ac
	}
	bh = Fn2525(m, k, ah)
	a = m.M
	aj = bh
	goto n
R:
	T = aO
	goto S
T:
	aQ = T
	goto U
V:
	z = int64(uint64(aR-aS) >> 2)
	goto W
X:
	aU = z
	goto Y
Z:
	aV = aU
	goto aa
ac:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[71]))))
	bi = Fn2523(m, F)
	a = m.M
	if bi == 0 {
		goto O
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[2]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	if uint32(bj) <= uint32(r) {
		k = ai
		goto h
	}
	goto P
M:
	am = 195
	bs = m.G0
	i = bs - 32
	m.G0 = i
	l = al
o:
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	if bt != 0 {
		goto ad
	}
	Fn2505(m)
	a = m.M
	goto o
ae:
	n = ao
	goto e
af:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bA
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bY = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bY) >> 20)
	bB = *(*int32)(unsafe.Add(a, _consts[74]))
	bC = Fn2475(m, bB, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3]))) = t + an
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(t)>>4)))) = uint8(am)
	ao = t
	goto p
ad:
	bu = 0
	bU = *(*int64)(unsafe.Add(a, _consts[75]))
	bV = *(*int64)(unsafe.Add(a, _consts[76]))
	aW = bU + bV
	V = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	bW = *(*int64)(unsafe.Add(a, _consts[78]))
	if bW < 51 {
		X = V
		goto ah
	}
	bX = *(*int64)(unsafe.Add(a, _consts[79]))
	aX = bX << 1
	aY = 134217728
	if aX < aY {
		goto ai
	}
	W = aY
aj:
	if V < W {
		goto ak
	}
	aZ = V
al:
	X = aZ
ah:
	a0 = 134217728
	a1 = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(a1) < uint64(a0) {
		goto am
	}
	A = 0
an:
	a2 = 1048576
	if uint64(a2) < uint64(A) {
		goto ao
	}
	a3 = a2
ap:
	if uint64(A) < uint64(X) {
		goto aq
	}
	a4 = X
ar:
	if aW < a4 {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, aW)
	a = m.M
as:
	if uint32(l) < 8193 {
		goto at
	}
	bv = Fn2525(m, l, am)
	a = m.M
	ao = bv
	goto p
ai:
	W = aX
	goto aj
ak:
	aZ = W
	goto al
am:
	A = int64(uint64(a0-a1) >> 2)
	goto an
ao:
	a3 = A
	goto ap
aq:
	a4 = a3
	goto ar
at:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[71]))))
	bw = Fn2523(m, I)
	a = m.M
	if bw == 0 {
		goto af
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[2]))))
	J = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if uint32(bx) <= uint32(t) {
		l = an
		goto o
	}
	goto ag
m:
	at = 0
	if at < g {
		goto au
	}
	au = at
av:
	*(*int32)(unsafe.Add(a, uint32(e+n))) = au
	Y = 195
	Z = base.F64_convert_i32_u(n)
	goto L
K:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ar)
	as = aq + -1
	if as != 0 {
		K = K + 1
		L = L + 2
		aq = as
		goto J
	}
	goto m
au:
	au = g
	goto av
E:
	if !(85 <= uint32(o)) {
		p = 2
		goto d
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto d
	}
	if o == 90 {
		goto aw
	}
	ay = 8
ax:
	if o == 89 {
		goto ay
	}
	az = ay
az:
	p = az
	goto d
aw:
	ay = 4
	goto ax
ay:
	az = 2
	goto az
k:
	bF = Fn2490(m, C)
	a = m.M
	O = bF
	goto G
F:
	if N*p+w <= x {
		P = N
		goto j
	}
	d = B
	goto c
l:
	bG = Fn2490(m, d)
	a = m.M
	aA = bG
	goto H
I:
	aC = aB + ac
	aD = 2147483647
	if uint32(aC) < uint32(aD) {
		goto aA
	}
	aE = aD
aB:
	aF = 2147483647
	if uint32(u) < uint32(aF) {
		goto aC
	}
	aG = aF
aD:
	Q = aG + e + 4
	R = aE + e + 4
	aH = y
aE:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bH != bI {
		q = aa
		goto b
	}
	aI = 1
	aJ = aH + -1
	if aJ != 0 {
		Q = Q + aI
		R = R + aI
		aH = aJ
		goto aE
	}
	q = float64(1)
	goto b
aA:
	aE = aC
	goto aB
aC:
	aG = u
	goto aD
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, b, a8, a9, D, e, ab, E, ba, bb, ac, ad, f, ae, g, af int32
	var ag, bc, h, k, bd, be, bf, F, bg, ah, G, r, bh, bi, ai, bj int32
	var bk, bl, bm, aj, ak, H, s, bn, bo, bp, al, bq, i, l, br, bs int32
	var bt, I, bu, am, J, t, bv, bw, an, bx, by, bz, bA, n, ao, K int32
	var L, ap, aq, ar, as, at, u, au, bB, av, v, bC, w, x, aw, o int32
	var ax, ay, p, N, bD, O, P, bE, az, y, aA, aB, aC, aD, aE, Q int32
	var R, aF, bF, bG, aG, aH int32
	var aI, bH, bI, bJ, bK, bL, bM, aJ, bN, bO, aK, S, bP, bQ, aL, aM int64
	var T, aN, U, aO, aP, z, aQ, aR, aS, bR, bS, bT, aT, V, bU, bV int64
	var aU, aV, W, aW, X, aX, aY, A, aZ, a0, a1, bW, Y, a2, bX, bY int64
	var bZ int64
	var b0, b1, b2, j, a3, a4, c, a5, Z, a6, aa, B, b3, C, d, q float64
	_, _, _, _, _, _ = be, bj, bm, bs, bx, bA
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 != 0 {
		goto q
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l3))) = aI
q:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	Fn1418(m, b+48, b+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bK
	D = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = base.I32_trunc_sat_f64_u(b0)
	E = *(*int32)(unsafe.Add(a, uint32(e+ab)))
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba != 1 {
		goto r
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = b1
s:
	a3 = float64(0)
	if base.F64_gt(j, a3)|base.F64_lt(j, a3) != 1 {
		f = D
		goto a
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = j
		goto t
	}
	a4 = base.F64_trunc(j)
	if base.F64_eq(a4, float64(0)) != 0 {
		f = D
		goto a
	}
	c = a4
t:
	if base.F64_le(c, float64(0)) != 0 {
		f = D
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(E)) != 0 {
		f = E
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_s(c)
a:
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aJ == 195 {
		a6 = a5
		a2 = aJ
		goto h
	}
	ae = e + base.I32_trunc_sat_f64_u(a5)
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = g + 6
	if uint32(af) < 8193 {
		goto u
	}
	ag = 195
	bc = m.G0
	h = bc - 32
	m.G0 = h
	k = af
i:
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	if bd != 0 {
		goto v
	}
	Fn2505(m)
	a = m.M
	goto i
f:
	return
r:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	Fn989(m, b+48, b+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	j = b2
	goto s
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	ac = 2147483647
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	ad = ac
z:
	f = ad
	goto a
w:
	ac = -2147483648
	goto x
y:
	ad = 0
	goto z
h:
	u = base.I32_trunc_sat_f64_u(a6)
	aa = float64(0)
	if base.I32_wrap_i64(a2) != 0 {
		goto A
	}
	if u == 0 {
		q = aa
		goto b
	}
A:
	au = *(*int32)(unsafe.Add(a, uint32(e+u)))
	if au != -1 {
		y = au
		goto B
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	B = float64(0)
	bB = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)))
	v = av + base.I32_trunc_sat_f64_u(b3)
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(av+(bC-w)+-4)))
	if x < bB {
		d = B
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < aw {
		P = aw
		goto j
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_wrap_i64(bZ)
	if 83 <= o {
		goto C
	}
	p = 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < N {
		goto D
	}
	if x < w {
		d = B
		goto c
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(p)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto k
	}
	O = base.I32_trunc_sat_f64_s(C)
E:
	if O < 0 {
		d = B
		goto c
	}
	P = O
j:
	d = base.F64_convert_i32_u(P)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	az = base.I32_trunc_sat_f64_s(d)
F:
	y = az
B:
	if E-f < y {
		q = aa
		goto b
	}
	if 1 <= y {
		goto G
	}
	q = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 64
	return
e:
	if g < 1 {
		goto m
	}
	ao = 4
	K = n + e + ao
	L = ae + ao
	ap = g
H:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(aq) <= 255 {
		goto I
	}
	Z = float64(0)
	Y = 0
J:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l2))) = Z
	a6 = Z
	a2 = Y
	goto h
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[71]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	H = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(bn) <= uint32(s) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = s + ak
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	bp = 195
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(s)>>4)))) = uint8(bp)
	n = s
	goto e
L:
	n = ai
	goto e
M:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bk
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	bR = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bR) >> 20)
	bl = *(*int32)(unsafe.Add(a, _consts[74]))
	bm = Fn2475(m, bl, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))) = r + ah
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(r)>>4)))) = uint8(ag)
	ai = r
	goto n
v:
	be = 0
	bN = *(*int64)(unsafe.Add(a, _consts[75]))
	bO = *(*int64)(unsafe.Add(a, _consts[76]))
	aK = bN + bO
	S = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	bP = *(*int64)(unsafe.Add(a, _consts[78]))
	if bP < 51 {
		U = S
		goto O
	}
	bQ = *(*int64)(unsafe.Add(a, _consts[79]))
	aL = bQ << 1
	aM = 134217728
	if aL < aM {
		goto P
	}
	T = aM
Q:
	if S < T {
		goto R
	}
	aN = S
S:
	U = aN
O:
	aO = 134217728
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(aP) < uint64(aO) {
		goto T
	}
	z = 0
U:
	aQ = 1048576
	if uint64(aQ) < uint64(z) {
		goto V
	}
	aR = aQ
W:
	if uint64(z) < uint64(U) {
		goto X
	}
	aS = U
Y:
	if aK < aS {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, aK)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	bf = Fn2525(m, k, ag)
	a = m.M
	ai = bf
	goto n
P:
	T = aL
	goto Q
R:
	aN = T
	goto S
T:
	z = int64(uint64(aO-aP) >> 2)
	goto U
V:
	aR = z
	goto W
X:
	aS = aR
	goto Y
aa:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[71]))))
	bg = Fn2523(m, F)
	a = m.M
	if bg == 0 {
		goto M
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[2]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	if uint32(bh) <= uint32(r) {
		k = ah
		goto i
	}
	goto N
K:
	al = 195
	bq = m.G0
	i = bq - 32
	m.G0 = i
	l = ak
o:
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	if br != 0 {
		goto ab
	}
	Fn2505(m)
	a = m.M
	goto o
ac:
	n = an
	goto e
ad:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = by
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bW = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bW) >> 20)
	bz = *(*int32)(unsafe.Add(a, _consts[74]))
	bA = Fn2475(m, bz, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3]))) = t + am
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(t)>>4)))) = uint8(al)
	an = t
	goto p
ab:
	bs = 0
	bS = *(*int64)(unsafe.Add(a, _consts[75]))
	bT = *(*int64)(unsafe.Add(a, _consts[76]))
	aT = bS + bT
	V = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	bU = *(*int64)(unsafe.Add(a, _consts[78]))
	if bU < 51 {
		X = V
		goto af
	}
	bV = *(*int64)(unsafe.Add(a, _consts[79]))
	aU = bV << 1
	aV = 134217728
	if aU < aV {
		goto ag
	}
	W = aV
ah:
	if V < W {
		goto ai
	}
	aW = V
aj:
	X = aW
af:
	aX = 134217728
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(aY) < uint64(aX) {
		goto ak
	}
	A = 0
al:
	aZ = 1048576
	if uint64(aZ) < uint64(A) {
		goto am
	}
	a0 = aZ
an:
	if uint64(A) < uint64(X) {
		goto ao
	}
	a1 = X
ap:
	if aT < a1 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, aT)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	bt = Fn2525(m, l, al)
	a = m.M
	an = bt
	goto p
ag:
	W = aU
	goto ah
ai:
	aW = W
	goto aj
ak:
	A = int64(uint64(aX-aY) >> 2)
	goto al
am:
	a0 = A
	goto an
ao:
	a1 = a0
	goto ap
ar:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[71]))))
	bu = Fn2523(m, I)
	a = m.M
	if bu == 0 {
		goto ad
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[2]))))
	J = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if uint32(bv) <= uint32(t) {
		l = am
		goto o
	}
	goto ae
m:
	as = 0
	if as < g {
		goto as
	}
	at = as
at:
	*(*int32)(unsafe.Add(a, uint32(e+n))) = at
	Z = base.F64_convert_i32_u(n)
	Y = 195
	goto J
I:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aq)
	ar = ap + -1
	if ar != 0 {
		K = K + 1
		L = L + 2
		ap = ar
		goto H
	}
	goto m
as:
	at = g
	goto at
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
		goto au
	}
	ax = 8
av:
	if o == 89 {
		goto aw
	}
	ay = ax
ax:
	p = ay
	goto d
au:
	ax = 4
	goto av
aw:
	ay = 2
	goto ax
k:
	bD = Fn2490(m, C)
	a = m.M
	O = bD
	goto E
D:
	if N*p+w <= x {
		P = N
		goto j
	}
	d = B
	goto c
l:
	bE = Fn2490(m, d)
	a = m.M
	az = bE
	goto F
G:
	aA = f + ab
	aB = 2147483647
	if uint32(aA) < uint32(aB) {
		goto ay
	}
	aC = aB
az:
	aD = 2147483647
	if uint32(u) < uint32(aD) {
		goto aA
	}
	aE = aD
aB:
	Q = aE + e + 4
	R = aC + e + 4
	aF = y
aC:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bF != bG {
		q = aa
		goto b
	}
	aG = 1
	aH = aF + -1
	if aH != 0 {
		Q = Q + aG
		R = R + aG
		aF = aH
		goto aC
	}
	q = float64(1)
	goto b
ay:
	aC = aA
	goto az
aA:
	aE = u
	goto aB
}
func Fn1111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, F, af, ag, ah, ai, t, d, e, G, H, aj, I, J, u int32
	var k, ak, al, am, an, f, K, L, v, w, l, n, o, ao, N, ap int32
	var O, aq, ar, x, y, P, z, A, Q, as, R, at, S, au, av, aw int32
	var ax, ay, T, U, V int32
	var p, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, q, aK, aL, aM int64
	var aN int64
	var aO, aP, aQ, aR, aS, g, B, W, X, i, aT, aU, h, C, Y, Z float64
	var j, r, aa, D, s, ab, E, c, ac, ad float64
	ae = m.G0
	b = ae - 144
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch F {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto j
	default:
	}
	if F == 67 {
		goto e
	}
d:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az&4294967167 != 67 {
		goto k
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aF
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 195 {
		goto e
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(aP)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+t)))
	G = e << 1
	H = G + 6
	if uint32(H) < 8193 {
		goto m
	}
	aj = Fn2503(m, H, 67)
	a = m.M
	f = aj
f:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto g
	}
	K = e & 3
	if uint32(e) < 4 {
		y = 0
		goto n
	}
	L = 0
	v = f
	w = t
o:
	l = d + v
	n = 4
	o = d + w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(ao)
	N = 6
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+N))) = uint16(ap)
	O = 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+N))))
	*(*uint16)(unsafe.Add(a, uint32(l+O))) = uint16(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(ar)
	x = L + n
	if e&-4 != x {
		L = x
		v = v + O
		w = w + n
		goto o
	}
	if K == 0 {
		goto g
	}
	y = x
n:
	P = 4
	z = y + t + d + P
	A = f + y<<1 + d + P
	Q = K
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(as)
	R = Q + -1
	if R != 0 {
		z = z + 1
		A = A + 2
		Q = R
		goto p
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
e:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(aQ))))
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(S)
q:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av != 1 {
		goto r
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = aR
s:
	B = float64(0)
	if base.F64_gt(g, B)|base.F64_lt(g, B) != 1 {
		i = B
		goto b
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	i = g
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax != 1 {
		goto u
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = aT
v:
	C = float64(0)
	if base.F64_gt(h, C)|base.F64_lt(h, C) != 1 {
		j = C
		goto c
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	j = h
c:
	r = base.F64_convert_i32_s(S)
	aa = float64(0)
	if base.F64_lt(i, aa) != 0 {
		goto x
	}
	D = i
y:
	if base.F64_gt(D, r) != 0 {
		goto z
	}
	s = D
A:
	ab = float64(0)
	if base.F64_lt(j, ab) != 0 {
		goto B
	}
	E = j
C:
	if base.F64_gt(E, r) != 0 {
		goto D
	}
	c = E
E:
	if base.F64_gt(s, c) != 0 {
		goto F
	}
	ac = c
	ad = s
G:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1540(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
j:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		goto d
	}
	Fn2501(m, 42, 28864)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 28864)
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
k:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn982(m, b+128, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+13)>>3))+uint32(_consts[71]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[2]))))
	u = I * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if !(uint32(ak) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = k + J
		al = *(*int32)(unsafe.Add(a, _consts[5]))
		am = 67
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(k)>>4)))) = uint8(am)
		f = k
		goto f
	}
	an = Fn2503(m, J, 67)
	a = m.M
	f = an
	goto f
r:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn989(m, b+128, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = aS
	goto s
t:
	W = float64(0)
	X = base.F64_trunc(g)
	if base.F64_eq(X, W) != 0 {
		i = W
		goto b
	}
	i = X
	goto b
u:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn989(m, b+128, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = aU
	goto v
w:
	Y = float64(0)
	Z = base.F64_trunc(h)
	if base.F64_eq(Z, Y) != 0 {
		j = Y
		goto c
	}
	j = Z
	goto c
F:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	V = base.I32_trunc_sat_f64_s(c)
H:
	ac = s
	ad = base.F64_convert_i32_s(V)
	goto G
x:
	D = aa
	goto y
z:
	s = r
	goto A
B:
	E = ab
	goto C
D:
	c = r
	goto E
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto I
	}
	T = 2147483647
J:
	if base.F64_ne(c, c) != 0 {
		goto K
	}
	U = T
L:
	V = U
	goto H
I:
	T = -2147483648
	goto J
K:
	U = 0
	goto L
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, u, k, d, l, v, w, x, y, z, A, B, C, n, D, o int64
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, b, p, i, q, r, h, j, e, U, V, W, s, f, X, Y int32
	var Z, t, aa, ab, ac, ad int32
	var ae, c, af float64
	g = 0
	T = m.G0
	b = T - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch p + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto j
	default:
	}
	if p == 195 {
		goto e
	}
i:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn1121(m, b+176, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
b:
	m.G0 = b + 192
	return
e:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn1086(m, b+176, b+128, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
j:
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(ae)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	h = base.I32_trunc_sat_f64_s(c)
l:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	e = j + i
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(U) <= uint32(h) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(V) <= uint32(h) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int64)(unsafe.Add(a, uint32(j+W+h<<3)))
	if u == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(i)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_u(c)
m:
	if 2147483646 < uint32(f) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(X) <= uint32(f) {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(f) < uint32(Y) {
		goto o
	}
n:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
p:
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto b
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto q
	}
	q = 2147483647
r:
	if base.F64_ne(c, c) != 0 {
		goto s
	}
	r = q
t:
	h = r
	goto l
q:
	q = -2147483648
	goto r
s:
	r = 0
	goto t
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn1134(m, b+144, b+64)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(af, float64(0)) != 0 {
		goto u
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto v
	}
	s = 0
w:
	f = s
	goto m
v:
	s = -1
	goto w
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn1121(m, b+160, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
o:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+Z+f<<3)))
	if d == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		t = b + 144
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
u:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn1121(m, l0, b+48, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, i, d, j, k, e, l, h, u, v, w, n, f, x, y int32
	var o, g, z, A, B, C int32
	var p, D, E, F, G, H, I, J, K, L, q, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var r int64
	var ai, c, s, aj float64
	t = m.G0
	b = t - 288
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 72 {
		goto i
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(ai)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	e = base.I32_trunc_sat_f64_s(c)
j:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + d
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(u) <= uint32(e) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(v) <= uint32(e) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int64)(unsafe.Add(a, uint32(l+w+e<<3)))
	if D == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(d)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_u(c)
k:
	if 2147483646 < uint32(f) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	Fn2578(m, d, f, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 288
	return
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn1126(m, b+256, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
i:
	if 11 < uint32(i+-80) {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn1126(m, b+272, b+224, b+208, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	j = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	k = j
o:
	e = k
	goto j
l:
	j = -2147483648
	goto m
n:
	k = 0
	goto o
c:
	s = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = s
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn1134(m, b+256, b+112)
	a = m.M
	if base.F64_le(c, float64(2.147483646e+09)) == 0 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(aj, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = s
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	g = base.I32_trunc_sat_f64_u(c)
q:
	if 2147483646 < uint32(g) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn2578(m, d, g, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto r
	}
	n = 0
s:
	f = n
	goto k
r:
	n = -1
	goto s
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn1126(m, b+256, b+176, b+160, b+144)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto a
	}
b:
	return
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto t
	}
	o = 0
u:
	g = o
	goto q
t:
	o = -1
	goto u
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn1126(m, b+240, b+48, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1150(m, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ne(aP, float64(0)) != 0 {
		goto a
	}
	Fn2501(m, 42, 46144)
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
	al = Fn1328(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn1328(m)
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
	*(*int32)(unsafe.Add(a, _consts[80])) = 1
d:
	if i != 36 {
		goto k
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1419(m, b+112, b+48)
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
	as = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = as + 1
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
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G == aA {
		goto a
	}
	H = int32(uint32(c) >> 4)
	if uint32(c) < uint32(G) {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	I = int32(uint32(c) >> 5)
	J = aB + I&134217472 + I&224
	ac = *(*int64)(unsafe.Add(a, uint32(J)))
	ad = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(H))%64))&(ad^-1) == 0 {
		goto p
	}
o:
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
p:
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aE+H))))
	if K == 7 {
		goto a
	}
	if K == 246 {
		goto a
	}
	aF = 7
	aG = *(*int32)(unsafe.Add(a, _consts[82]))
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
	Fn1129(m, b+112, b+64)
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
	g = Fn1151(m, x, b+32, base.I32_trunc_sat_f64_u(q), 0)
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
	au = *(*int32)(unsafe.Add(a, _consts[83]))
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
	h = Fn1151(m, B, b+16, ay, ax)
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
	Fn1504(m, b+112, b)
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
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>4)))) = uint8(aF)
	goto c
r:
	if c&8191 != 0 {
		goto c
	}
	goto i
q:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[84]))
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
func Fn1155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, j, o, Q, R, S, p, T, U, c, d, V, W, X int32
	var k, q, f, l, r, Y, s, Z, aa, t, u, v, g, w, ab, ac int32
	var ad, n, x, ae, y, af, z, ag, A, B int32
	var ah, ai, h, aj, ak, C, al, am, an, ao, D, ap, aq, ar, E, as int64
	var at, F int64
	var G, H, I, au, i, J, K, L, N, e float64
	O = m.G0
	b = O - 160
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	if P != 0 {
		e = float64(0)
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn1507(m, b+144, b+96)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if h == 0 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	j = base.I32_trunc_sat_f64_u(G)
	if h != 7 {
		goto g
	}
	if j == 0 {
		goto c
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	o = base.I32_wrap_i64(h)
	if o == 7 {
		p = j
		goto f
	}
	if o != 33 {
		goto h
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn1245(m, b+144, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(C+-1) {
		goto i
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+144))
	I = float64(0)
	i = base.F64_convert_i32_u(base.F64_gt(H, I) | base.F64_lt(H, I) ^ 1)
e:
	J = float64(0)
	if base.F64_ne(i, J) != 0 {
		e = J
		goto a
	}
j:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + j
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if V != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	k = W
l:
	if k < 1 {
		goto c
	}
	q = d + 12
	f = 0
	l = c + 8
m:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if r != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	s = c + Y + f*20
	u = s + 18
	v = s
o:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(g)
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = K
	if g == 5 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	L = float64(0)
	ab = Fn1083(m, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	if ab != -1 {
		e = L
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if n != 0 {
		goto p
	}
	x = q
q:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if n != 0 {
		goto r
	}
	y = 20
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae+f*y+16))))
	if af&8 != 0 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	F = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	z = Fn2607(m, b+16, b)
	a = m.M
	if z != 2 {
		A = z
		goto t
	}
	if 1 < uint32((g+-1)&255) {
		goto b
	}
	if g == 2 {
		goto u
	}
	N = K
v:
	if base.F64_ne(N, float64(0)) != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+304))
	A = base.B2i32(ag == 0)
t:
	if A != 0 {
		e = L
		goto a
	}
b:
	B = f + 1
	if k != B {
		f = B
		l = l + 12
		goto m
	}
c:
	e = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 160
	return
f:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+p)+4)))
	i = base.F64_convert_i32_u(U & 1)
	goto e
h:
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn1129(m, b+128, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	if base.I32_wrap_i64(D) != 7 {
		goto j
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+112))
	p = base.I32_trunc_sat_f64_u(au)
	goto f
d:
	return
i:
	if base.B2i32(C == 0) != 0 {
		i = base.F64_convert_i32_u(int32(1))
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	R = Fn2487(m, b+64)
	a = m.M
	i = base.F64_convert_i32_u(base.B2i32(R == 0))
	goto e
k:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	k = X
	goto l
n:
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	aa = *(*int32)(unsafe.Add(a, uint32(c+Z+r*24)+8))
	t = l + aa
	u = t + 9
	v = t
	goto o
p:
	x = c + ad + n*24 + 8
	goto q
r:
	y = 12
	goto s
u:
	N = base.F64_convert_i32_u(w)
	goto v
}
func Fn1158(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, b, f, R, u, S, T, U, V, W, X, v, w, Y, x, Z int32
	var aa, g, ab, ac, ad, ae, y, af, ag, c, z, A, i, h, j, ah int32
	var ai, k, aj, ak, l, n, o, B, C, al, am, D, an, E, ao, F int32
	var ap, aq, ar, G, as, at, H, au, av, d int32
	var I, aw, ax, J, ay, K, p, az, aA, L, aB, N float64
	var q, aC, aD, aE, aF, aG, aH, aI, r, O, P, e, aJ, aK, aL, aM int64
	var aN, aO, aP, s, aQ, t int64
	_ = Z
	Q = m.G0
	b = Q - 128
	m.G0 = b
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f = base.I32_wrap_i64(q)
	if f == 7 {
		goto h
	}
	g = 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	if f == 7 {
		goto e
	}
	if f != 33 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn1131(m, b+96, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+96))
	J = aw
	r = aF
j:
	if base.I32_wrap_i64(r) != 0 {
		K = J
		P = r
		goto k
	}
l:
	Fn1412(m, b+64, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto f
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+64))
	K = ay
	P = O
k:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	p = K
	e = P
m:
	z = base.I32_trunc_sat_f64_u(p)
	if e != 7 {
		goto n
	}
	if z == 0 {
		goto f
	}
n:
	A = 1
	i = base.I32_wrap_i64(e)
	if i != 7 {
		d = A
		goto b
	}
	h = c + z
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if j != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	k = ah
p:
	if k < 1 {
		goto q
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[83]))
	l = c + 17
	n = c + 16
	o = aj
	B = k
r:
	if j != 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
	if al&4 == 0 {
		goto g
	}
	E = c + C + o*20 + 18
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao != 5 {
		d = A
		goto b
	}
g:
	F = B + -1
	if F != 0 {
		l = l + 12
		n = n + 20
		o = o + 1
		B = F
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	if i == 7 {
		goto d
	}
	if i != 33 {
		goto u
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	Fn1131(m, b+96, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	az = *(*float64)(unsafe.Add(a, uint32(b)+96))
	L = az
	s = aM
v:
	if base.I32_wrap_i64(s) != 0 {
		N = L
		t = s
		goto w
	}
x:
	Fn1412(m, b+112, 7)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+112))
	N = aB
	t = aQ
w:
	if t != 0 {
		p = N
		e = t
		goto m
	}
f:
	H = 0
	if g == H {
		d = H
		goto b
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[85])) = av
	d = au
b:
	m.G0 = b + 128
	return d
h:
	R = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(I))+5)))
	if S != 0 {
		g = R
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[85]))
	V = *(*int32)(unsafe.Add(a, _consts[81]))
	if U == V {
		d = T
		goto b
	}
	W = Fn1328(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = u + W
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if w&16 != 0 {
		g = 1
		goto c
	}
	Y = w | 16
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(Y)
	x = 1
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = aa + x
	g = x
	goto c
a:
	return 0
e:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = ae + base.I32_trunc_sat_f64_u(ax)
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	af = *(*int32)(unsafe.Add(a, uint32(y)+8))
	J = base.F64_convert_i32_s(af)
	r = aI
	goto j
i:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn1129(m, b+112, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 7 {
		goto l
	}
	goto e
o:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	k = ai
	goto p
s:
	am = *(*int32)(unsafe.Add(a, uint32(c+ak+j*24)+8))
	D = l + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D+-1))))
	if an&4 == 0 {
		goto g
	}
	E = D
	goto t
d:
	aA = *(*float64)(unsafe.Add(a, uint32(b)+112))
	G = c + base.I32_trunc_sat_f64_u(aA)
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	as = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = base.F64_convert_i32_s(as)
	s = aP
	goto v
u:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn1129(m, b+112, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar != 7 {
		goto x
	}
	goto d
	goto d
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, l, n, c, o, e, p, q, r, s, t, u, v, w, g, x int64
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, h, i int64
	var N, O, P, Q, j int64
	var R, a, S, T, k, U, V, W, X, Y int32
	var Z, aa, f float64
	d = 0
	R = m.G0
	a = R - 304
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	S = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if S != 5 {
		goto c
	}
	T = *(*int32)(unsafe.Add(b, _consts[0]))
	Z = *(*float64)(unsafe.Add(b, uint32(l2)))
	c = *(*int64)(unsafe.Add(b, uint32(T+base.I32_trunc_sat_f64_u(Z))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4664506557025746944
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
e:
	p = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q
	Fn982(m, a+288, a+176)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	Fn1167(m, a+208, a+160, a+144)
	b = m.M
	g = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	x = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = 4664515353118769152
	if g&4294967167 == 67 {
		goto g
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	Fn982(m, a+272, a+128)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	A = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	Fn1167(m, a+224, a+112, a+96)
	b = m.M
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
c:
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn1129(m, a+224, a+80)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	Fn2604(m, a+208, a+64, a+48)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	i = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	N = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	Fn1516(m, a+288, a+32, a+16, a, 2)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = a + 304
	return
d:
	if c&4398046511104 == 0 {
		goto i
	}
	k = a + 288
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	o = *(*int64)(unsafe.Add(b, uint32(a)+296))
	aa = *(*float64)(unsafe.Add(b, uint32(a)+288))
	e = o
	f = aa
j:
	if base.I32_wrap_i64(e) != 0 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 0
	goto h
i:
	e = int64(uint64(c)>>43) & 255
	f = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto j
b:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4664506557025746944
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	if e&4294967167 == 67 {
		goto f
	}
	goto e
a:
	return
}
func Fn1227(m *base.Module, l0 int32, l1 int32) {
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
	Fn2501(m, 42, 5200)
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
	Fn1365(m, b+208, b+176, b+160, b+144)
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
	Fn1122(m, b+272, b+128)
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
	Fn1506(m, b+272, b+16, b)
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
	Fn1124(m, b+240, b+112, b+96)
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
	Fn1228(m, b+256, b+80, b+64)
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
	Fn1506(m, b+256, b+48, b+32)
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
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, o, p, e, q, L, g, r, N, O, s, P, Q, R, t int32
	var u, S, T, v, h, i, c, w, U, V, x, W, y, X, z, A int32
	var B, Y, Z, C, D, j, E, F, aa, k, ab, ac, ad, ae, af int32
	var ag, ah, l, ai, f float64
	var n, G, H, aj, ak, al, d, am, an, ao, ap, I, J, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA int64
	_, _, _, _, _ = R, T, U, ac, ae
	K = m.G0
	b = K - 256
	m.G0 = b
	o = -1
	p = 0
j:
	if o == 1 {
		B = p
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 6 {
		goto d
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = 0
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == q) == q {
		goto k
	}
d:
	Fn2501(m, 42, 37544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 256
	return
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = af + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = ad + -1
	goto b
a:
	Z = int32(m.ExcTag)
	aA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if B != 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn1140(m, b+160, b+40, b+24, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
k:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g&-129 == 67 {
		goto e
	}
	if g < 6 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ah) == r) == r {
		goto q
	}
e:
	Fn2501(m, 42, 37576)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
q:
	if e != 33 {
		goto r
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(n) != 7 {
		f = l
		d = n
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		f = l
		d = n
		goto f
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn1127(m, b+208, b+136, b+120)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+208))
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	f = ai
	d = al
f:
	s = base.I32_wrap_i64(d)
	if s != 5 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn1243(m, l0, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
r:
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = u
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	if t < S {
		y = u
		goto h
	}
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	if v <= h {
		w = h
		goto t
	}
	i = h
u:
	if i != 0 {
		goto v
	}
	c = 8
w:
	if c < v {
		i = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	w = c
t:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	x = Fn906(m, V, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = x
	if x != 0 {
		goto x
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = f
	if s&-129 == 67 {
		am = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn982(m, b+176, b+104)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	z = X + y*164 + -164
	A = b + 156
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	B = 0
	goto c
x:
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	y = W
	goto h
v:
	c = i << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = int32(aA)
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	E = b + 156
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F == 0 {
		goto i
	}
	if E == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == E {
		goto z
	}
	k = 0
A:
	if k != 0 {
		goto B
	}
	Fn20(m, j, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o = k
	p = D
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = F
	goto A
}
func Fn1262(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1131(m, b+128, b+80)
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
	Fn1412(m, b+96, e)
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
	C = Fn2607(m, b+48, b+32)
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
	Fn2501(m, 42, 41344)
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
	Fn1129(m, b+144, b+64)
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
	Fn1131(m, b+128, b+16)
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
	Fn1412(m, b+144, n)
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
	Fn1129(m, b+144, b)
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
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, k, A, B, l, n, C, D, E, F, G, H, o, c, p int64
	var q, r, g, I, J, s, d, t, K, L, N, O int64
	var P, b, Q, R, u, v, S, T, h, e, U, V, W, w, X, Y int32
	var Z, aa, x, f int32
	var y, z, ab float64
	i = 0
	P = m.G0
	b = P - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 32 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn1139(m, b+176, b+112, b+96, -1793307432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if n != 1 {
		goto f
	}
	if l != 1 {
		goto a
	}
	if base.F64_ne(z, y) != 0 {
		goto a
	}
	f = l2
e:
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 192
	return
a:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn1277(m, b+144, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+144))
	e = h + base.I32_trunc_sat_f64_u(ab)
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(U) < 2 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(V) {
		goto h
	}
g:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn1682(m, b+144, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z != 0 {
		goto j
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	f = b + 176
	goto e
d:
	return
f:
	u = base.I32_wrap_i64(l)
	v = base.I32_wrap_i64(n)
	if v&-129 != 67 {
		goto k
	}
	if u&-129 == 67 {
		goto l
	}
k:
	if v != u {
		goto a
	}
	if base.I32_trunc_sat_f64_u(z) != base.I32_trunc_sat_f64_u(y) {
		goto a
	}
	f = l2
	goto e
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	S = Fn2594(m, b+80, b+64)
	a = m.M
	if S != 0 {
		f = l2
		goto e
	}
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+W)+8))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		w = b + 144
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+aa)))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		x = b + 144
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
}
func Fn1312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	l = Fn1514(m, c+16, c, x, l4)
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
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	if ai == aw {
		goto a
	}
	aj = int32(uint32(b) >> 4)
	if uint32(b) < uint32(ai) {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = int32(uint32(b) >> 5)
	al = ax + ak&134217472 + ak&224
	aR = *(*int64)(unsafe.Add(a, uint32(al)))
	aS = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(aj))%64))&(aS^-1) == 0 {
		goto m
	}
l:
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>9)))) = uint8(az)
m:
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aj))))
	if am == 7 {
		goto a
	}
	if am == 246 {
		goto a
	}
	aB = 7
	aC = *(*int32)(unsafe.Add(a, _consts[82]))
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
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(b)>>4)))) = uint8(aB)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto d
n:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[84]))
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
func Fn1313(m *base.Module) int32 {
	b := m.M
	var C, a, h, D, E, c, F, g, i, j, k, G, H, I, J, K int32
	var L, N, O, P, l int32
	var n, o, p, q, r, Q, s, t, u, d, v, R, S, w, e, x int64
	var T, U, y, f, z, V, W, A, B, X, Y, Z, aa int64
	_ = L
	C = m.G0
	a = C - 464
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[86]))
	if h != 0 {
		l = h
		goto b
	}
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	E = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	c = Fn2481(m, E, 7)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = D + c
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 281474977103872
	i = c + 16
	j = 2147483647
	if uint32(i) < uint32(j) {
		goto c
	}
	k = j
d:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(b, _consts[86])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	n = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	o = 4678219666047369216
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = o
	p = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = q
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	Q = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	Fn1312(m, a+400, a+240, a+224, a+208, 10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 4676197664163889152
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = t
	u = 4678217467024113664
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	v = 4678218566535741440
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	R = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	Fn1519(m, a+400, a+192, a+176, a+160, a+144, 3)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = w
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	x = 4674584680605941760
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	T = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	Fn1312(m, a+400, a+128, a+112, a+96, 10)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = 4644759328190889984
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = y
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	V = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	Fn1312(m, a+400, a+80, a+64, a+48, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4625196817309499392
	K = *(*int32)(unsafe.Add(b, _consts[88]))
	if K != 0 {
		goto e
	}
	L = Fn1311(m)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = A
	B = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
	X = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aa
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn1312(m, a+400, a+32, a+16, a, 10)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, _consts[86]))
	l = P
b:
	m.G0 = a + 464
	return l
a:
	return 0
c:
	k = i
	goto d
}
func Fn1352(m *base.Module) int32 {
	b := m.M
	var A, a, e, B, C, c, D, d, f, g, h, E, F, G, H, I int32
	var J, K, L, N, O, i int32
	var j, k, l, n, o, P, p, q, r, s, Q, R, t, u, v, S int64
	var T, U, V, W, w, x, X, Y, Z, aa, y, z, ab, ac, ad, ae int64
	A = m.G0
	a = A - 464
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[89]))
	if e != 0 {
		i = e
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	C = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	c = Fn2481(m, C, 7)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = B + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977038336
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[89])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(c)
	j = 4676251540233650176
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = j
	k = 4678931050070540288
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	Fn1312(m, a+448, a+240, a+224, a+208, 10)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	r = 4678932149582168064
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = s
	Q = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	Fn1312(m, a+448, a+192, a+176, a+160, 10)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = 4625196817309499392
	G = *(*int32)(unsafe.Add(b, _consts[90]))
	if G != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 1
	t = 4678165789977608192
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = u
	Fn1129(m, a+448, a+144)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = 4644477853214179328
	I = Fn1352(m)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = base.F64_convert_i32_u(I)
	v = 7
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	Fn1516(m, a+384, a+128, a+112, a+96, 0)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = w
	x = 4678165789977608192
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = x
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	Fn1312(m, a+448, a+80, a+64, a+48, 10)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = 4674622064001286144
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	ab = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ac
	ad = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	ae = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	Fn1312(m, a+448, a+32, a+16, a, 2)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, _consts[89]))
	i = O
b:
	m.G0 = a + 464
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, i, G, H, I, j, l, J, K, L, n, N, O, P int32
	var k, o, Q int32
	var p, R, S, q, r, T, U, g, s, t, V, W, X, Y, Z, aa int64
	var u, v, ab, ac, h, w, x, ad, ae, af, ag, ah, ai, c int64
	var y, z, e, A, B, aj, ak, f, C, D, al, am, d float64
	E = m.G0
	b = E - 240
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = float64(0)
	i = base.F64_gt(y, z) | base.F64_lt(y, z)
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != 0 {
		goto g
	}
	e = base.F64_convert_i32_s(i)
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(q+-1) {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
	c = 2
	d = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 240
	return
f:
	if base.B2i32(p == 0) != 0 {
		i = 0
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	F = Fn2487(m, b+160)
	a = m.M
	i = F
	goto d
g:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	n = Fn2481(m, L, 34)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(K+n))) = base.I64_extend_i32_u(i) | -2234207627640832
	f = base.F64_convert_i32_u(n)
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(u+-1) {
		goto i
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto c
	}
	c = 34
	d = f
	goto a
e:
	g = 2
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) == 57560 {
		c = g
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	s = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1139(m, b+224, b+48, b+32, 132808088)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if j&-129 == 67 {
		c = g
		d = e
		goto a
	}
	if j < 6 {
		c = g
		d = e
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+224))
	l = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ak) != l) == l {
		c = g
		d = e
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1148(m, b+192, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = g
	d = e
	goto a
h:
	r = 2
	if q == 0 {
		c = r
		d = e
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	H = Fn2487(m, b+64)
	a = m.M
	if H == 0 {
		c = r
		d = e
		goto a
	}
	goto e
b:
	return
c:
	h = 34
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(al) == 57560 {
		c = h
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 34
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	w = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn1139(m, b+224, b+128, b+112, 132808088)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if k&-129 == 67 {
		c = h
		d = f
		goto a
	}
	if k < 6 {
		c = h
		d = f
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+224))
	o = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(am) != o) == o {
		c = h
		d = f
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn1148(m, b+192, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = h
	d = f
	goto a
i:
	v = 34
	if u == 0 {
		c = v
		d = f
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	O = Fn2487(m, b+144)
	a = m.M
	if O == 0 {
		c = v
		d = f
		goto a
	}
	goto c
	goto c
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, E, F, G, f, d, h, H, I, J, K, L, p, N, O, P int64
	var Q, q, r, R, S, T, U int64
	var V, b, g, i, W, X, Y, Z, aa, s, t, u, e, ab, v, j int32
	var w, x, y, ac, k, ad, ae, af, z int32
	var ag, ah, ai, c, A, l, B, n, C, D float64
	_ = ab
	o = 0
	V = m.G0
	b = V - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = g + base.I32_trunc_sat_f64_u(ag)
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+Y)+4))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E != 1 {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = ah
h:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
j:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(n)
	e = base.I32_wrap_i64(f)
	ab = base.B2i32(e&-129 == 67)
	v = t
k:
	j = v & (W + -1)
	w = *(*int32)(unsafe.Add(a, uint32(g+X+j<<2)))
	switch w + 1 {
	case 0:
		goto b
	case 1:
		z = -1
		goto l
	default:
	}
	d = *(*int64)(unsafe.Add(a, uint32(g+Z+w<<3+-8)))
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
f:
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	C = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if h != 1 {
		goto n
	}
	if f != 1 {
		goto c
	}
	if base.F64_ne(C, n) != 0 {
		goto c
	}
a:
	z = j
l:
	m.G0 = b + 176
	return z
g:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn1001(m, b+144, b+128)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		ai = *(*float64)(unsafe.Add(a, uint32(b)+144))
		c = ai
		goto h
	}
	return 0
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		s = 0
		goto o
	}
	A = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), A)), c)
	if base.F64_lt(l, float64(0)) != 0 {
		goto p
	}
	B = l
q:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
o:
	t = s
	goto j
p:
	B = base.F64_add(l, A)
	goto q
b:
	v = j + 1
	goto k
m:
	if d&4398046511104 != 0 {
		x = b + 144
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
c:
	D = *(*float64)(unsafe.Add(a, uint32(b)+160))
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if p != 1 {
		goto r
	}
	if f != 1 {
		goto d
	}
	if base.F64_ne(D, n) != 0 {
		goto d
	}
	goto a
n:
	y = base.I32_wrap_i64(h)
	if y&-129 != 67 {
		goto s
	}
	if e&-129 == 67 {
		goto t
	}
s:
	if y != e {
		goto c
	}
	if base.I32_trunc_sat_f64_u(C) != u {
		goto c
	}
	goto a
t:
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	ac = Fn2594(m, b+112, b+96)
	a = m.M
	if ac != 0 {
		goto a
	}
	goto c
d:
	q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	ae = Fn2607(m, b+48, b+32)
	a = m.M
	if ae&-3 != 0 {
		goto b
	}
	if f&4294967295 != 1 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	af = Fn2607(m, b+16, b)
	a = m.M
	if af&-3 != 0 {
		goto b
	}
	goto a
r:
	k = base.I32_wrap_i64(p)
	if k&-129 != 67 {
		goto u
	}
	if e&-129 == 67 {
		goto v
	}
u:
	if k != e {
		goto e
	}
	if base.I32_trunc_sat_f64_u(D) == u {
		goto a
	}
e:
	if k != 1 {
		goto b
	}
	goto d
v:
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	ad = Fn2594(m, b+80, b+64)
	a = m.M
	if ad != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, f, c, E, l, n, F, o, p, G, H, I, q, J int32
	var K, g, L, N, O, h, P, Q, r, R, S, T, U, i, s, V int32
	var W, t, X, Y, d, u, Z, aa, v, w, ab, x, y, ac, ad, ae int32
	var z, af, ag, j, ah, ai, aj, k, ak, al, A, am, an, ao, ap, aq int32
	var ar, as, at float64
	var au, av, e, aw, ax, ay, az, aA, aB, B, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK int64
	C = m.G0
	b = C - 144
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 30 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f&-129 == 67 {
		goto d
	}
	if f < 5 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ar) == 0) != 0 {
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(as)
	if c == 0 {
		goto b
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	if l == E {
		goto b
	}
	n = int32(uint32(c) >> 4)
	if uint32(c) < uint32(l) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	o = int32(uint32(c) >> 5)
	p = F + o&134217472 + o&224
	au = *(*int64)(unsafe.Add(a, uint32(p)))
	av = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(n))%64))&(av^-1) == 0 {
		goto j
	}
i:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(c)>>9)))) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I+n))))
	if q == 30 {
		goto b
	}
	if q == 246 {
		goto b
	}
	J = 30
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	g = int32(uint32(c) >> 13)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+g))))
	switch L + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn987(m, b+128, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(at))+8))
	if s != 0 {
		goto m
	}
	d = -1
e:
	u = i + c
	Z = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Z <= d {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
n:
	if c == 0 {
		goto a
	}
	aa = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if v == aa {
		goto a
	}
	w = int32(uint32(c) >> 4)
	if uint32(c) < uint32(v) {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	x = int32(uint32(c) >> 5)
	y = ab + x&134217472 + x&224
	aH = *(*int64)(unsafe.Add(a, uint32(y)))
	aI = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(w))%64))&(aI^-1) == 0 {
		goto p
	}
o:
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(c)>>9)))) = uint8(ad)
p:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ae+w))))
	if z == 30 {
		goto a
	}
	if z == 246 {
		goto a
	}
	af = 30
	ag = *(*int32)(unsafe.Add(a, _consts[82]))
	j = int32(uint32(c) >> 13)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+j))))
	switch ah + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
a:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 144
	return
d:
	Fn2501(m, 42, 38696)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 38640)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>4)))) = uint8(J)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	h = O + g*12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if P&8 == N {
		r = g
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = Q
s:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	S = base.I32_rem_u_s(c-r<<13, R)
	if S == 0 {
		goto f
	}
	goto b
c:
	return
m:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	V = Fn1376(m, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(V)
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	t = Fn1377(m, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if t == -1 {
		d = -1
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+s+t<<2)))
	d = Y + -1
	goto e
g:
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(c)>>4)))) = uint8(af)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[84]))
	k = aj + j*12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ak&8 == ai {
		A = j
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = al
t:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	an = base.I32_rem_u_s(c-A<<13, am)
	if an == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, n, f, D, g, o, c, p, q, r, E, F, s, t, u int64
	var G, H, v, I, J, w, K int64
	var L, b, h, N, i, e, O, P, Q, x, R, S, T, y, U, j int32
	var V, W, k, X, Y, Z int32
	var aa, ab, z, A, B, C float64
	d = 0
	L = m.G0
	b = L - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	h = base.I32_trunc_sat_f64_u(aa)
	Fn2578(m, h, 2, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = i + h
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < 2 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(P) < 2 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+Q)+8))
	if uint64(f) < 18444492273895866368 {
		goto b
	}
	if f&4398046511104 == 0 {
		goto f
	}
	x = b + 128
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+128))
	z = ab
	g = D
g:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	if base.I32_wrap_i64(g) != 6 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto i
	}
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn1693(m, b+128, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+128))
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	j = base.I32_wrap_i64(s)
	if j&-129 == 67 {
		goto d
	}
	if j < 6 {
		goto d
	}
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(A) == 0) != 0 {
		goto d
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1139(m, b+176, b+48, b+32, 931225541)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(v+-1) {
		goto j
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+176))
	C = float64(0)
	k = base.F64_gt(B, C) | base.F64_lt(B, C)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(k)
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn2578(m, h, 2, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 208
		return
	}
a:
	return
d:
	Fn2501(m, 42, 4344)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 4272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	g = int64(uint64(f)>>43) & 255
	goto g
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+T)))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
		goto c
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		goto c
	}
	if c&4398046511104 != 0 {
		y = b + 128
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
j:
	if base.B2i32(v == 0) != 0 {
		k = 0
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	W = Fn2487(m, b+16)
	a = m.M
	k = W
	goto e
}
func Fn1460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, p, q, r, s, c, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, h, J, K, L, N, O, e, i, j, P int64
	var Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, b, f, k, ab, l, ac, n, ad, ae, af, ag, ah, ai int32
	var aj, g, ak, al, o float64
	d = 0
	aa = m.G0
	b = aa - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != k) == k {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	r = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1164(m, b+320, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+320))
	c = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if c == 1 {
		goto c
	}
	if base.I32_wrap_i64(c) != 6 {
		goto h
	}
	l = base.I32_trunc_sat_f64_u(g)
	if l != 62840 {
		n = l
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn1033(m, l0, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	m.G0 = b + 336
	return
b:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C&4294967167 != 67 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if h != 0 {
		goto f
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto f
	}
	o = float64(0)
	e = 195
k:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Fn1163(m, b+256, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn1164(m, b+288, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn1682(m, l0, b+112, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto e
	}
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1682(m, l0, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
d:
	if c != 7 {
		goto c
	}
	if n == 0 {
		goto b
	}
	goto c
h:
	if c == 0 {
		goto b
	}
	n = base.I32_trunc_sat_f64_u(g)
	goto d
i:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	Fn982(m, b+320, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
f:
	if h&4294967167 != 67 {
		goto l
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	al = *(*float64)(unsafe.Add(a, uint32(b)+320))
	o = al
	e = O
	goto k
l:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn982(m, b+320, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, l, v, w, x, y, z, A, B, C, c, n, e, D int64
	var E, F, o, G, H, I, J, K, L, N, O, P, p int64
	var Q, b, f, R, g, S, T, q, r, h, U, V, W, X, s, Y int32
	var Z, aa, ab, ac, ad int32
	var ae, af, ag, i, t, u float64
	d = 0
	Q = m.G0
	b = Q - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 6 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(af) == 0) != 0 {
		goto d
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	l = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	Fn1139(m, b+256, b+144, b+128, 1083501751)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn1465(m, b+224, b+112, b+96, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	ag = *(*float64)(unsafe.Add(a, uint32(b)+224))
	q = base.I32_trunc_sat_f64_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(q)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = r + q
	i = float64(0)
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn1088(m, b+192, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(V) < 3 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(W) <= 2 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = *(*int64)(unsafe.Add(a, uint32(r+X)+16))
	if c == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(c) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
f:
	e = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	if 1 < uint64(e+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+176))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto b
	}
k:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 272
	return
c:
	Fn2501(m, 42, 40960)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn1466(m, b+256, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2501(m, 42, 41000)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2501(m, 42, 41048)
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
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	goto f
i:
	if c&4398046511104 != 0 {
		s = b + 256
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto f
b:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = i
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn1468(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = base.F64_add(i, float64(1))
	goto h
j:
	if e == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Y = Fn2487(m, b+64)
	a = m.M
	if Y != 0 {
		goto k
	}
	goto b
	goto b
}
func Fn1503(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, b, au, G, c, r, H, k, I, av, J, K, s, t, aw, L int32
	var u, d, N, O, P, v, w, l, Q, ax, R, g, x, ay, S, az int32
	var T, U, aA, V, n, aB, y, z, o, W, X, aC, p, A, q, aD int32
	var Y, h, Z, aa, aE, ab, ac, aF, ad, B, aG, aH, ae, C, af, ag int32
	var i, ah, aI, aJ, D, E, F, aK, ai, aL, e, aM, aj, aN, f int32
	var aO, aP, ak, aQ, al, am, an, aR, aS, aT, ao, ap, aq, ar, aU int64
	var as, aV, j, aW float64
	at = m.G0
	b = at - 160
	m.G0 = b
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn1129(m, b+144, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	G = 304
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+304))
	H = r + G
	if r < 4 {
		s = G
		t = 374761393
		goto g
	}
	k = 308
	I = 374761393
h:
	av = *(*int32)(unsafe.Add(a, uint32(c+k)))
	J = base.I32_rotl(av*-1028477379+I, int32(17)) * 668265263
	K = k + 4
	if K <= H {
		k = K
		I = J
		goto h
	}
	s = k + 0
	t = J
g:
	as = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if s == H {
		u = t
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+s)+4))
	L = -1
	u = base.I32_rotl(aw&int32(int64(L<<(uint(r<<3)%32))^int64(L))*-1028477379+t, int32(17)) * 668265263
i:
	d = 0
	N = base.I32_trunc_sat_f64_u(as)
	if N == d {
		f = d
		goto a
	}
	O = (int32(uint32(u)>>15) ^ u) * -2048144777
	P = (int32(uint32(O)>>13) ^ O) * -1028477379
	v = int32(uint32(P)>>16) ^ P
	ak = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn1504(m, b+144, b+80)
	a = m.M
	w = c + N
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if Q&8 != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	R = ax * 20
	if R < 1 {
		f = d
		goto a
	}
	g = l
k:
	x = c + g
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay != v {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if S == 304 {
		e = g
		goto b
	}
	al = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(S)
	am = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	aR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	az = Fn2594(m, b+16, b)
	a = m.M
	if az != 0 {
		e = g
		goto b
	}
l:
	T = g + 20
	if T < R+l {
		g = T
		goto k
	}
	f = d
a:
	m.G0 = b + 160
	return f
f:
	return 0
b:
	if e == 0 {
		f = d
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aW))))
	aj = c + e
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+17)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(aj)+8)) = base.F64_convert_i32_u(aM)
	f = e
	goto a
j:
	if Q&32 == 0 {
		goto m
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	U = b + 144
	aA = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(b+64)))
	n = V + base.I32_trunc_sat_f64_u(aV)
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = V + aB
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	o = z & 31
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = int32(1) << (uint(z) % 32)
	if X < 16 {
		p = aA
		goto c
	}
	if 15 < uint32(o) {
		goto n
	}
	j = base.F64_convert_i32_u(int32(5) << (uint(o) % 32))
o:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(j)
c:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if p == 0 {
		goto p
	}
	base.MemoryFill(m, A, int32(0), p)
p:
	if W < 1 {
		goto q
	}
	q = 0
r:
	aD = *(*int32)(unsafe.Add(a, uint32(y+q*20)))
	Y = aD
s:
	h = Y & int32(int64(int32(2)<<(uint(o)%32))+int64(int32(-1)))
	if X < 32769 {
		goto t
	}
	Z = 2
	aa = A + int32(uint32(h)>>(uint(Z)%32))*20 + h<<(uint(Z)%32)&12
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE != 0 {
		goto e
	}
	ab = q + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	B = ab
u:
	if B != W {
		q = B
		goto r
	}
q:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(U))) = ao
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ao
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	aH = aG & 223
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(aH)
m:
	ae = c + l
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+19)))
	af = int32(int64(ae) + int64(int32(20)<<(uint(C)%32)))
	ag = v
v:
	i = ag & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto w
	}
	ah = 2
	aI = *(*int32)(unsafe.Add(a, uint32(af+int32(uint32(i)>>(uint(ah)%32))*20+i<<(uint(ah)%32)&12)))
	D = aI
x:
	if D == 0 {
		f = d
		goto a
	}
	E = l + -20 + D*20
	F = c + E
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if aK != v {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ai == 304 {
		e = E
		goto b
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(ai)
	aq = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aL = Fn2594(m, b+48, b+32)
	a = m.M
	if aL != 0 {
		e = E
		goto b
	}
y:
	ag = i + 1
	goto v
d:
	aC = Fn2490(m, j)
	a = m.M
	p = aC
	goto c
n:
	j = base.F64_convert_i32_s(int32(10) << (uint(o) % 32))
	goto o
z:
	ad = q + 1
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(ad)
	B = ad
	goto u
e:
	Y = h + 1
	goto s
t:
	ac = A + h>>3*20 + h<<1&14
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if aF == 0 {
		goto z
	}
	goto e
w:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(af+i>>3*20+i<<1&14))))
	D = aJ
	goto x
}
func Fn1514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, V, W, b, i, d, c, r, X, Y, Z, s, t, u, v, w int32
	var l, aa, ab, ac, x, y, ad, g, z, ae, A, af, ag, B, C, ah int32
	var e, D, j, E, F, G, ai, aj, ak, H, n, I, J, k, K, L int32
	var al, N, am, an, ao, O, P, ap, Q, R, aq, ar, as, S, at, au int32
	var o, av, aw, ax, p, ay, az, T, aA, aB, aC, f int32
	var aD, aE, h float64
	var aF, aG, aH, aI, aJ, aK, aL, aM, U, aN, aO int64
	_ = X
	q = l3
	V = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = base.I32_trunc_sat_f64_u(aD)
	c = i + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&16 == V {
		s = r
		goto h
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = Y + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = Z
h:
	if s&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t|128 != 195 {
		goto b
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(aE)
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto i
	}
	w = v
j:
	l = i + w
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa < 1 {
		goto b
	}
	if t == 67 {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	x = ab
l:
	if 9 < uint32(x+-48) {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 1
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if y != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ad
n:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	C = 1
	ah = Fn1515(m, b, B+C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	D = e + C
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	j = i + ah + e*20
	*(*int32)(unsafe.Add(a, uint32(j))) = l2
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto d
	}
	G = base.I32_trunc_sat_f64_s(h)
o:
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&40 != 8 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = i + ak
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H)+19)))
	I = int32(int64(H) + int64(int32(20)<<(uint(n)%32)))
	J = l2
p:
	k = J & int32(int64(int32(2)<<(uint(n)%32))+int64(int32(-1)))
	if int32(1)<<(uint(n)%32) < 32769 {
		goto q
	}
	K = 2
	L = I + int32(uint32(k)>>(uint(K)%32))*20 + k<<(uint(K)%32)&12
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = D
e:
	if uint32(base.I32_wrap_i64(U)) < 3 {
		f = e
		goto a
	}
	if d == 0 {
		f = e
		goto a
	}
	ao = 0
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	if O == ao {
		f = e
		goto a
	}
	P = int32(uint32(d) >> 4)
	if uint32(d) < uint32(O) {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = int32(uint32(d) >> 5)
	R = ap + Q&134217472 + Q&224
	aN = *(*int64)(unsafe.Add(a, uint32(R)))
	aO = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aN&(int64(1)<<(uint(base.I64_extend_i32_u(P))%64))&(aO^-1) == 0 {
		goto s
	}
r:
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(d)>>9)))) = uint8(ar)
s:
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(as+P))))
	if S == 7 {
		f = e
		goto a
	}
	if S == 246 {
		f = e
		goto a
	}
	at = 7
	au = *(*int32)(unsafe.Add(a, _consts[82]))
	o = int32(uint32(d) >> 13)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+o))))
	switch av + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
c:
	f = e
a:
	m.G0 = b + 80
	return f
i:
	w = u
	goto j
k:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	x = ac
	goto l
m:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 63 < uint32(g) {
		goto v
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	z = Fn1151(m, y, b+48, l2, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto w
	}
	if z != 0 {
		aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
		A = g + 1
		af = Fn1515(m, b+32, A)
		a = m.M
		ag = 0
		*(*uint8)(unsafe.Add(a, uint32(i+af+g+g<<3&448))) = uint8(ag)
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
		f = g
		goto a
	}
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn1504(m, b+64, b+16)
	a = m.M
	B = g
	goto n
w:
	return 0
d:
	if base.F64_lt(h, float64(0)) != 0 {
		goto x
	}
	E = 2147483647
y:
	if base.F64_ne(h, h) != 0 {
		goto z
	}
	F = E
A:
	G = F
	goto o
x:
	E = -2147483648
	goto y
z:
	F = 0
	goto A
B:
	an = e + 1
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(an)
	goto e
f:
	J = k + 1
	goto p
q:
	N = I + k>>3*20 + k<<1&14
	am = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if am == 0 {
		goto B
	}
	goto f
g:
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>4)))) = uint8(at)
	goto c
u:
	if d&8191 != 0 {
		goto c
	}
	goto g
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[84]))
	p = ax + o*12
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if ay&8 == aw {
		T = o
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	T = az
C:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aB = base.I32_rem_u_s(d-T<<13, aA)
	if aB == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, P, Q, y, R, aJ, aK, aL, aM, aN, S, T, p, U, V int32
	var z, aO, e, W, X, aP, f, n, aQ, aR, aS, A, aT, Y, B, q int32
	var aU, aV, Z, aW, aX, aY, aZ, aa, ab, C, r, a0, a1, a2, ac, a3 int32
	var g, o, a4, a5, a6, D, a7, ad, E, s, a8, a9, ae, ba, bb, bc int32
	var bd, t, af, ag, ah, ai, aj int32
	var be, bf, bg, h, F, ak, al, i, bh, bi, j, G, am, an, k, l float64
	var ao, u, c, ap, v, H, d float64
	var bj, bk, bl, bm, bn, bo, aq, I, bp, bq, ar, as, J, at, K, au int64
	var av, w, aw, ax, ay, br, bs, bt, az, L, bu, bv, aA, aB, N, aC int64
	var O, aD, aE, x, aF, aG, aH, bw int64
	_, _, _, _, _, _ = aR, aW, aZ, a5, ba, bd
	aI = m.G0
	b = aI - 48
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(be)
	y = P + Q
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(R)
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK != 1 {
		goto n
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = bf
o:
	F = float64(0)
	if base.F64_gt(h, F)|base.F64_lt(h, F) != 1 {
		i = F
		goto a
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto p
	}
	i = h
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM != 1 {
		goto q
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = bh
r:
	G = float64(0)
	if base.F64_gt(j, G)|base.F64_lt(j, G) != 1 {
		k = G
		goto b
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	k = j
b:
	l = base.F64_convert_i32_s(R)
	if base.F64_lt(i, float64(0)) == 0 {
		u = i
		goto d
	}
	ao = base.F64_add(i, l)
	if base.F64_lt(ao, float64(0)) == 0 {
		u = ao
		goto d
	}
	u = float64(0)
d:
	if base.F64_gt(u, l) != 0 {
		goto t
	}
	c = u
u:
	if base.F64_lt(k, float64(0)) == 0 {
		v = k
		goto e
	}
	ap = base.F64_add(k, l)
	if base.F64_lt(ap, float64(0)) == 0 {
		v = ap
		goto e
	}
	v = float64(0)
e:
	if base.F64_gt(v, l) != 0 {
		goto v
	}
	H = v
w:
	if base.F64_gt(c, H) != 0 {
		goto x
	}
	d = H
y:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	p = base.I32_trunc_sat_f64_s(c)
z:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_s(d)
A:
	if p != 0 {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == aO {
		aj = Q
		goto h
	}
B:
	e = z - p
	W = e + 6
	if uint32(W) < 8193 {
		goto C
	}
	X = 195
	aP = m.G0
	f = aP - 32
	m.G0 = f
	n = W
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if aQ != 0 {
		goto D
	}
	Fn2505(m)
	a = m.M
	goto i
n:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	Fn989(m, b+32, b+16)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		bg = *(*float64)(unsafe.Add(a, uint32(b)+32))
		h = bg
		goto o
	}
E:
	return
p:
	ak = float64(0)
	al = base.F64_trunc(h)
	if base.F64_eq(al, ak) != 0 {
		i = ak
		goto a
	}
	i = al
	goto a
q:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn989(m, b+32, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto E
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+32))
	j = bi
	goto r
s:
	am = float64(0)
	an = base.F64_trunc(j)
	if base.F64_eq(an, am) != 0 {
		k = am
		goto b
	}
	k = an
	goto b
t:
	c = l
	goto u
v:
	H = l
	goto w
x:
	d = c
	goto y
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto F
	}
	S = 2147483647
G:
	if base.F64_ne(c, c) != 0 {
		goto H
	}
	T = S
I:
	p = T
	goto z
F:
	S = -2147483648
	goto G
H:
	T = 0
	goto I
g:
	if base.F64_lt(d, float64(0)) != 0 {
		goto J
	}
	U = 2147483647
K:
	if base.F64_ne(d, d) != 0 {
		goto L
	}
	V = U
M:
	z = V
	goto A
J:
	U = -2147483648
	goto K
L:
	V = 0
	goto M
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aj)
	m.G0 = b + 48
	return
c:
	af = P + t
	if e == 0 {
		goto N
	}
	ag = 4
	base.MemoryCopy(m, af+ag, y+p+ag, e)
N:
	ah = 0
	if ah < e {
		goto O
	}
	ai = ah
P:
	*(*int32)(unsafe.Add(a, uint32(af))) = ai
	aj = t
	goto h
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[71]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[2]))))
	C = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(a0) <= uint32(r) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = r + ab
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = 195
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(r)>>4)))) = uint8(a2)
	t = r
	goto c
R:
	t = Z
	goto c
S:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	br = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(br) >> 20)
	aY = *(*int32)(unsafe.Add(a, _consts[74]))
	aZ = Fn2475(m, aY, 16784746, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = f + 32
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = q + Y
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(q)>>4)))) = uint8(X)
	Z = q
	goto j
D:
	aR = 0
	bn = *(*int64)(unsafe.Add(a, _consts[75]))
	bo = *(*int64)(unsafe.Add(a, _consts[76]))
	aq = bn + bo
	I = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	bp = *(*int64)(unsafe.Add(a, _consts[78]))
	if bp < 51 {
		K = I
		goto U
	}
	bq = *(*int64)(unsafe.Add(a, _consts[79]))
	ar = bq << 1
	as = 134217728
	if ar < as {
		goto V
	}
	J = as
W:
	if I < J {
		goto X
	}
	at = I
Y:
	K = at
U:
	au = 134217728
	av = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(av) < uint64(au) {
		goto Z
	}
	w = 0
aa:
	aw = 1048576
	if uint64(aw) < uint64(w) {
		goto ab
	}
	ax = aw
ac:
	if uint64(w) < uint64(K) {
		goto ad
	}
	ay = K
ae:
	if aq < ay {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, aq)
	a = m.M
af:
	if uint32(n) < 8193 {
		goto ag
	}
	aS = Fn2525(m, n, X)
	a = m.M
	Z = aS
	goto j
V:
	J = ar
	goto W
X:
	at = J
	goto Y
Z:
	w = int64(uint64(au-av) >> 2)
	goto aa
ab:
	ax = w
	goto ac
ad:
	ay = ax
	goto ae
ag:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[71]))))
	aT = Fn2523(m, A)
	a = m.M
	if aT == 0 {
		goto S
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[2]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(aU) <= uint32(q) {
		n = Y
		goto i
	}
	goto T
Q:
	ac = 195
	a3 = m.G0
	g = a3 - 32
	m.G0 = g
	o = ab
k:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a4 != 0 {
		goto ah
	}
	Fn2505(m)
	a = m.M
	goto k
ai:
	t = ae
	goto c
aj:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	bw = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bw) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[74]))
	bd = Fn2475(m, bc, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = g + 32
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = s + ad
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(s)>>4)))) = uint8(ac)
	ae = s
	goto l
ah:
	a5 = 0
	bs = *(*int64)(unsafe.Add(a, _consts[75]))
	bt = *(*int64)(unsafe.Add(a, _consts[76]))
	az = bs + bt
	L = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	bu = *(*int64)(unsafe.Add(a, _consts[78]))
	if bu < 51 {
		O = L
		goto al
	}
	bv = *(*int64)(unsafe.Add(a, _consts[79]))
	aA = bv << 1
	aB = 134217728
	if aA < aB {
		goto am
	}
	N = aB
an:
	if L < N {
		goto ao
	}
	aC = L
ap:
	O = aC
al:
	aD = 134217728
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(aE) < uint64(aD) {
		goto aq
	}
	x = 0
ar:
	aF = 1048576
	if uint64(aF) < uint64(x) {
		goto as
	}
	aG = aF
at:
	if uint64(x) < uint64(O) {
		goto au
	}
	aH = O
av:
	if az < aH {
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, az)
	a = m.M
aw:
	if uint32(o) < 8193 {
		goto ax
	}
	a6 = Fn2525(m, o, ac)
	a = m.M
	ae = a6
	goto l
am:
	N = aA
	goto an
ao:
	aC = N
	goto ap
aq:
	x = int64(uint64(aD-aE) >> 2)
	goto ar
as:
	aG = x
	goto at
au:
	aH = aG
	goto av
ax:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[71]))))
	a7 = Fn2523(m, D)
	a = m.M
	if a7 == 0 {
		goto aj
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(a8) <= uint32(s) {
		o = ad
		goto k
	}
	goto ak
O:
	ai = e
	goto P
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, Q, R, y, S, aN, aO, aP, aQ, aR, T, U, V, W, X int32
	var p, Y, Z, z, aS, f, aa, ab, aT, g, k, aU, aV, aW, A, aX int32
	var ac, B, q, aY, aZ, ad, a0, a1, a2, a3, ae, af, C, r, a4, a5 int32
	var a6, ag, a7, h, l, a8, a9, ba, D, bb, ah, E, s, bc, bd, ai int32
	var be, bf, bg, bh, t, aj, ak, al, am, an int32
	var bi, bj, bk, i, F, ao, ap, n, bl, bm, j, G, aq, ar, o, u float64
	var as, H, v, at, I, c, d, e float64
	var bn, bo, bp, bq, br, bs, au, J, bt, bu, av, aw, K, ax, L, ay int64
	var az, w, aA, aB, aC, bv, bw, bx, aD, N, by, bz, aE, aF, O, aG int64
	var P, aH, aI, x, aJ, aK, aL, bA int64
	_, _, _, _, _, _ = aV, a0, a3, a9, be, bh
	aM = m.G0
	b = aM - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = base.I32_trunc_sat_f64_u(bi)
	y = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(S)
l:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO != 1 {
		goto m
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = bj
n:
	F = float64(0)
	if base.F64_gt(i, F)|base.F64_lt(i, F) != 1 {
		n = F
		goto a
	}
	if base.F64_ne(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
	n = i
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ != 1 {
		goto p
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = bl
q:
	G = float64(0)
	if base.F64_gt(j, G)|base.F64_lt(j, G) != 1 {
		o = G
		goto b
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	o = j
b:
	u = base.F64_convert_i32_s(S)
	as = float64(0)
	if base.F64_lt(n, as) != 0 {
		goto s
	}
	H = n
t:
	if base.F64_gt(H, u) != 0 {
		goto u
	}
	v = H
v:
	at = float64(0)
	if base.F64_lt(o, at) != 0 {
		goto w
	}
	I = o
x:
	if base.F64_gt(I, u) != 0 {
		goto y
	}
	c = I
z:
	if base.F64_gt(v, c) != 0 {
		goto A
	}
	d = c
	e = v
B:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(e)
C:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto e
	}
	z = base.I32_trunc_sat_f64_s(d)
D:
	if p != 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == aS {
		an = R
		goto f
	}
E:
	f = z - p
	aa = f + 6
	if uint32(aa) < 8193 {
		goto F
	}
	ab = 195
	aT = m.G0
	g = aT - 32
	m.G0 = g
	k = aa
g:
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	if aU != 0 {
		goto G
	}
	Fn2505(m)
	a = m.M
	goto g
m:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn989(m, b+32, b+16)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		bk = *(*float64)(unsafe.Add(a, uint32(b)+32))
		i = bk
		goto n
	}
H:
	return
o:
	ao = float64(0)
	ap = base.F64_trunc(i)
	if base.F64_eq(ap, ao) != 0 {
		n = ao
		goto a
	}
	n = ap
	goto a
p:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn989(m, b+32, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto H
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+32))
	j = bm
	goto q
r:
	aq = float64(0)
	ar = base.F64_trunc(j)
	if base.F64_eq(ar, aq) != 0 {
		o = aq
		goto b
	}
	o = ar
	goto b
A:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	V = base.I32_trunc_sat_f64_s(c)
I:
	d = v
	e = base.F64_convert_i32_s(V)
	goto B
s:
	H = as
	goto t
u:
	v = u
	goto v
w:
	I = at
	goto x
y:
	c = u
	goto z
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto J
	}
	T = 2147483647
K:
	if base.F64_ne(c, c) != 0 {
		goto L
	}
	U = T
M:
	V = U
	goto I
J:
	T = -2147483648
	goto K
L:
	U = 0
	goto M
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto N
	}
	W = 2147483647
O:
	if base.F64_ne(e, e) != 0 {
		goto P
	}
	X = W
Q:
	p = X
	goto C
N:
	W = -2147483648
	goto O
P:
	X = 0
	goto Q
e:
	if base.F64_lt(d, float64(0)) != 0 {
		goto R
	}
	Y = 2147483647
S:
	if base.F64_ne(d, d) != 0 {
		goto T
	}
	Z = Y
U:
	z = Z
	goto D
R:
	Y = -2147483648
	goto S
T:
	Z = 0
	goto U
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(an)
	m.G0 = b + 48
	return
c:
	aj = Q + t
	if f == 0 {
		goto V
	}
	ak = 4
	base.MemoryCopy(m, aj+ak, y+p+ak, f)
V:
	al = 0
	if al < f {
		goto W
	}
	am = al
X:
	*(*int32)(unsafe.Add(a, uint32(aj))) = am
	an = t
	goto f
F:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[71]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[2]))))
	C = ae * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(a4) <= uint32(r) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = r + af
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(a6)
	t = r
	goto c
Z:
	t = ad
	goto c
aa:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bv = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bv) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[74]))
	a3 = Fn2475(m, a2, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = q + ac
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(q)>>4)))) = uint8(ab)
	ad = q
	goto i
G:
	aV = 0
	br = *(*int64)(unsafe.Add(a, _consts[75]))
	bs = *(*int64)(unsafe.Add(a, _consts[76]))
	au = br + bs
	J = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	bt = *(*int64)(unsafe.Add(a, _consts[78]))
	if bt < 51 {
		L = J
		goto ac
	}
	bu = *(*int64)(unsafe.Add(a, _consts[79]))
	av = bu << 1
	aw = 134217728
	if av < aw {
		goto ad
	}
	K = aw
ae:
	if J < K {
		goto af
	}
	ax = J
ag:
	L = ax
ac:
	ay = 134217728
	az = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(az) < uint64(ay) {
		goto ah
	}
	w = 0
ai:
	aA = 1048576
	if uint64(aA) < uint64(w) {
		goto aj
	}
	aB = aA
ak:
	if uint64(w) < uint64(L) {
		goto al
	}
	aC = L
am:
	if au < aC {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, au)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	aW = Fn2525(m, k, ab)
	a = m.M
	ad = aW
	goto i
ad:
	K = av
	goto ae
af:
	ax = K
	goto ag
ah:
	w = int64(uint64(ay-az) >> 2)
	goto ai
aj:
	aB = w
	goto ak
al:
	aC = aB
	goto am
ao:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[71]))))
	aX = Fn2523(m, A)
	a = m.M
	if aX == 0 {
		goto aa
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[2]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(aY) <= uint32(q) {
		k = ac
		goto g
	}
	goto ab
Y:
	ag = 195
	a7 = m.G0
	h = a7 - 32
	m.G0 = h
	l = af
j:
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a8 != 0 {
		goto ap
	}
	Fn2505(m)
	a = m.M
	goto j
aq:
	t = ai
	goto c
ar:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bA = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bA) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[74]))
	bh = Fn2475(m, bg, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = s + ah
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(s)>>4)))) = uint8(ag)
	ai = s
	goto k
ap:
	a9 = 0
	bw = *(*int64)(unsafe.Add(a, _consts[75]))
	bx = *(*int64)(unsafe.Add(a, _consts[76]))
	aD = bw + bx
	N = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	by = *(*int64)(unsafe.Add(a, _consts[78]))
	if by < 51 {
		P = N
		goto at
	}
	bz = *(*int64)(unsafe.Add(a, _consts[79]))
	aE = bz << 1
	aF = 134217728
	if aE < aF {
		goto au
	}
	O = aF
av:
	if N < O {
		goto aw
	}
	aG = N
ax:
	P = aG
at:
	aH = 134217728
	aI = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(aI) < uint64(aH) {
		goto ay
	}
	x = 0
az:
	aJ = 1048576
	if uint64(aJ) < uint64(x) {
		goto aA
	}
	aK = aJ
aB:
	if uint64(x) < uint64(P) {
		goto aC
	}
	aL = P
aD:
	if aD < aL {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, aD)
	a = m.M
aE:
	if uint32(l) < 8193 {
		goto aF
	}
	ba = Fn2525(m, l, ag)
	a = m.M
	ai = ba
	goto k
au:
	O = aE
	goto av
aw:
	aG = O
	goto ax
ay:
	x = int64(uint64(aH-aI) >> 2)
	goto az
aA:
	aK = x
	goto aB
aC:
	aL = aK
	goto aD
aF:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[71]))))
	bb = Fn2523(m, D)
	a = m.M
	if bb == 0 {
		goto ar
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(bc) <= uint32(s) {
		l = ah
		goto j
	}
	goto as
W:
	am = f
	goto X
}
func Fn1584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, aF, b, g, d, h, x, R, aG, j, aH, S, k, T, l, n int32
	var U, aI, V, W, y, o, aJ, aK, aL, aM, f, X, Y, p, Z, aa int32
	var c, aN, ab, aO, ac, ad, z, A, q, ae, r, af, ag, ah, ai, e int32
	var s, B, C, D, aj, ak, aP, aQ, E, al, F, am, t, aR, aS, an int32
	var ao, ap, aT, aq, u, aU, ar, as, aV, aW, aX, at, aY, G, aZ, a0 int32
	var a1, H, a2, a3, au, a4, a5, a6, v, I, J, K, av, aw, a7, a8 int32
	var L, a9, ax, ay, ba, az, aA, bb, bc, bd, aB, be, bf, N, bg, bh int32
	var bi, O, bj, bk, aC, bl, bm, bn int32
	var bo, w, P float64
	var aD, bp, bq, br, aE, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, Q int64
	i = 0
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bo)
	h = g + d
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(x)
	R = g + x
	aG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = (j - aH) << 1
	if i < S {
		goto i
	}
	k = i
j:
	T = 4
	if T < k {
		goto k
	}
	l = T
l:
	if 16777217 <= k {
		goto m
	}
	n = l << 3
	U = n + 16
	if uint32(U) < 8193 {
		goto n
	}
	aI = Fn2503(m, U, 72)
	a = m.M
	f = aI
c:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	p = Y + f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	Z = f + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	if n == X {
		goto o
	}
	base.MemoryFill(m, Y+Z, int32(0), n)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 72
	w = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	aa = 0
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == aa {
		ab = aa
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+c)+4))
	ab = aN
p:
	if j < 1 {
		e = i
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+f)+4))
	ac = g + ab
	ad = j
	z = ac
	A = g + aG
	q = 0
r:
	aD = *(*int64)(unsafe.Add(a, uint32(A)))
	if aD == -1 {
		r = q
		goto s
	}
	ae = q << 3
	*(*int64)(unsafe.Add(a, uint32(g+aO+ae))) = aD
	if c == 0 {
		goto t
	}
	bp = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(ac+ae))) = bp
t:
	r = q + 1
s:
	af = 8
	ag = ad + -1
	if ag != 0 {
		ad = ag
		z = z + af
		A = A + af
		q = r
		goto r
	}
	ah = 0
	if ah < r {
		goto u
	}
	ai = ah
v:
	e = ai
q:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	B = s + f
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) <= uint32(e) {
		E = s
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(D) <= uint32(e) {
		E = s
		goto d
	}
	if uint32(C) < uint32(D) {
		goto w
	}
	aj = D
x:
	ak = (aj - e) << 3
	if ak == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryFill(m, s+aP+e<<3, int32(0), ak)
y:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aQ
d:
	*(*int32)(unsafe.Add(a, uint32(E+f))) = e
	al = -1
	F = j + al
	P = base.F64_convert_i32_s(F)
	if al < F {
		t = F
		goto z
	}
	if base.F64_gt(P, float64(0)) != 0 {
		goto A
	}
	am = 0
B:
	t = am
z:
	if 2147483646 < uint32(t) {
		goto e
	}
	if base.F64_ne(P, base.F64_convert_i32_u(t)) != 0 {
		goto e
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	Fn2578(m, x, t, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto C
	}
D:
	if -1 < f {
		ap = f
		goto E
	}
	if base.F64_lt(w, float64(0)) != 0 {
		goto F
	}
	an = 2147483647
G:
	if base.F64_ne(w, w) != 0 {
		goto H
	}
	ao = an
I:
	ap = ao
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if d == 0 {
		goto a
	}
	aT = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	if aq == aT {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(bx)
	if uint32(d) < uint32(aq) {
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = int32(uint32(d) >> 5)
	as = aU + ar&134217472 + ar&224
	by = *(*int64)(unsafe.Add(a, uint32(as)))
	bz = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if by&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bz^-1) == 0 {
		goto K
	}
J:
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(d)>>9)))) = uint8(aW)
K:
	if u < 1 {
		goto a
	}
	if uint32(u+-196) < 52 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(d)>>4)))))
	if at == u&255 {
		goto a
	}
	if at == 246 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[82]))
	G = int32(uint32(d) >> 13)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+G))))
	switch aZ + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
a:
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	I = v + c
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(J) <= uint32(e) {
		L = v
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(K) <= uint32(e) {
		L = v
		goto f
	}
	if uint32(J) < uint32(K) {
		goto N
	}
	av = K
O:
	aw = (av - e) << 3
	if aw == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	base.MemoryFill(m, v+a7+e<<3, int32(0), aw)
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = a8
f:
	*(*int32)(unsafe.Add(a, uint32(L+c))) = e
	a9 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	if ax == a9 {
		goto b
	}
	ay = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ax) {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	az = int32(uint32(c) >> 5)
	aA = ba + az&134217472 + az&224
	bA = *(*int64)(unsafe.Add(a, uint32(aA)))
	bB = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if bA&(int64(1)<<(uint(base.I64_extend_i32_u(ay))%64))&(bB^-1) == 0 {
		goto R
	}
Q:
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(c)>>9)))) = uint8(bc)
R:
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bd+ay))))
	if aB == 72 {
		goto b
	}
	if aB == 246 {
		goto b
	}
	be = 72
	bf = *(*int32)(unsafe.Add(a, _consts[82]))
	N = int32(uint32(c) >> 13)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+N))))
	switch bg + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
b:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	m.G0 = b + 128
	return
i:
	k = S
	goto j
k:
	l = k
	goto l
m:
	Fn2571(m, base.I64_extend_i32_u(l))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+23)>>3))+uint32(_consts[71]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[2]))))
	y = V * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if !(uint32(aJ) <= uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = o + W
		aK = *(*int32)(unsafe.Add(a, _consts[5]))
		aL = 72
		*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(o)>>4)))) = uint8(aL)
		f = o
		goto c
	}
	aM = Fn2503(m, W, 72)
	a = m.M
	f = aM
	goto c
u:
	ai = r
	goto v
w:
	aj = C
	goto x
A:
	am = -1
	goto B
e:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = P
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	bs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	bu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	Fn1126(m, b+80, b+48, b+32, b+16)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		goto D
	}
C:
	return
F:
	an = -2147483648
	goto G
H:
	ao = 0
	goto I
g:
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(d)>>4)))) = uint8(u)
	goto a
M:
	if d&8191 != 0 {
		goto a
	}
	goto g
L:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[84]))
	H = a1 + G*12
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if a2&8 == a0 {
		au = G
		goto U
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	au = a3
U:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	a5 = base.I32_rem_u_s(d-au<<13, a4)
	if a5 == 0 {
		goto g
	}
	goto a
N:
	av = J
	goto O
h:
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(c)>>4)))) = uint8(be)
	goto b
T:
	if c&8191 != 0 {
		goto b
	}
	goto h
S:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[84]))
	O = bi + N*12
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bj&8 == bh {
		aC = N
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aC = bk
V:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bm = base.I32_rem_u_s(c-aC<<13, bl)
	if bm == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn1623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, aR, aS, V, w, aT, aU, W, X, x, Y, y, Z, aa, l, ab int64
	var ac, ad, aV, aW, aX, ae, z, aY, aZ, af, ag, A, ah, B, ai, aj int64
	var n, ak, al, am, a0, e, an, ao, a1, a2, a3, a4, a5, ap, aq int64
	var a6, b, f, o, c, ar, as, at, a7, g, j, a8, a9, ba, C, bb int32
	var au, D, p, bc, bd, av, be, bf, bg, bh, aw, ax, E, q, bi, bj int32
	var bk, ay, bl, h, k, bm, bn, bo, F, bp, az, G, r, bq, br, aA int32
	var bs, bt, bu, bv, d, H, aB, aC, s, I, J, bw, bx, by, aD, bz int32
	var aE, K, aF, aG, aH, L, N, aI, t, u, v, bA, aJ, bB, aK, bC int32
	var bD, O, P, aL, Q, R, aM, bE, aN int32
	var bF, aO, i, aP, S, aQ, T float64
	_, _, _, _, _, _ = a9, be, bh, bn, bs, bv
	U = 0
	a6 = m.G0
	b = a6 - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = f + base.I32_trunc_sat_f64_u(bF)
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = c << 1
	as = ar + 6
	if uint32(as) < 8193 {
		goto i
	}
	at = 67
	a7 = m.G0
	g = a7 - 32
	m.G0 = g
	j = as
e:
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a8 != 0 {
		goto j
	}
	Fn2505(m)
	a = m.M
	goto e
a:
	H = 0
	aB = f + d
	if H < c {
		goto k
	}
	aC = H
l:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if c < 1 {
		goto b
	}
	s = H
	I = aB + 4
	aO = float64(1)
	J = f
m:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bw) <= uint32(s) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bx) <= uint32(s) {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(J+by)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	if base.I32_wrap_i64(ao) != 1 {
		goto o
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
p:
	i = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
r:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(K)
	if K&65280 != 0 {
		goto s
	}
	T = aO
t:
	aF = s + 1
	if c != aF {
		s = aF
		I = I + 2
		aO = T
		J = J + 8
		goto m
	}
	aG = base.F64_eq(T, float64(0))
	if aG == 0 {
		goto u
	}
	if aG != 0 {
		goto v
	}
	ap = 195
w:
	aq = ap
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 48
	return
i:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+13)>>3))+uint32(_consts[71]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[2]))))
	E = aw * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(bi) <= uint32(q) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = q + ax
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = 67
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(q)>>4)))) = uint8(bk)
	d = q
	goto a
z:
	d = av
	goto a
A:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	aV = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(aV) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[74]))
	bh = Fn2475(m, bg, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = g + 32
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3]))) = p + au
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(p)>>4)))) = uint8(at)
	av = p
	goto f
j:
	a9 = 0
	aR = *(*int64)(unsafe.Add(a, _consts[75]))
	aS = *(*int64)(unsafe.Add(a, _consts[76]))
	V = aR + aS
	w = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	aT = *(*int64)(unsafe.Add(a, _consts[78]))
	if aT < 51 {
		y = w
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, _consts[79]))
	W = aU << 1
	X = 134217728
	if W < X {
		goto D
	}
	x = X
E:
	if w < x {
		goto F
	}
	Y = w
G:
	y = Y
C:
	Z = 134217728
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(aa) < uint64(Z) {
		goto H
	}
	l = 0
I:
	ab = 1048576
	if uint64(ab) < uint64(l) {
		goto J
	}
	ac = ab
K:
	if uint64(l) < uint64(y) {
		goto L
	}
	ad = y
M:
	if V < ad {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, V)
	a = m.M
N:
	if uint32(j) < 8193 {
		goto O
	}
	ba = Fn2525(m, j, at)
	a = m.M
	av = ba
	goto f
D:
	x = W
	goto E
F:
	Y = x
	goto G
H:
	l = int64(uint64(Z-aa) >> 2)
	goto I
J:
	ac = l
	goto K
L:
	ad = ac
	goto M
O:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[71]))))
	bb = Fn2523(m, C)
	a = m.M
	if bb == 0 {
		goto A
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[2]))))
	D = C * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if uint32(bc) <= uint32(p) {
		j = au
		goto e
	}
	goto B
y:
	ay = 67
	bl = m.G0
	h = bl - 32
	m.G0 = h
	k = ax
g:
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	if bm != 0 {
		goto P
	}
	Fn2505(m)
	a = m.M
	goto g
Q:
	d = aA
	goto a
R:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	a0 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a0) >> 20)
	bu = *(*int32)(unsafe.Add(a, _consts[74]))
	bv = Fn2475(m, bu, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = h + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))) = r + az
	br = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(r)>>4)))) = uint8(ay)
	aA = r
	goto h
P:
	bn = 0
	aW = *(*int64)(unsafe.Add(a, _consts[75]))
	aX = *(*int64)(unsafe.Add(a, _consts[76]))
	ae = aW + aX
	z = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	aY = *(*int64)(unsafe.Add(a, _consts[78]))
	if aY < 51 {
		B = z
		goto T
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[79]))
	af = aZ << 1
	ag = 134217728
	if af < ag {
		goto U
	}
	A = ag
V:
	if z < A {
		goto W
	}
	ah = z
X:
	B = ah
T:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(aj) < uint64(ai) {
		goto Y
	}
	n = 0
Z:
	ak = 1048576
	if uint64(ak) < uint64(n) {
		goto aa
	}
	al = ak
ab:
	if uint64(n) < uint64(B) {
		goto ac
	}
	am = B
ad:
	if ae < am {
		goto ae
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2524(m, ae)
	a = m.M
ae:
	if uint32(k) < 8193 {
		goto af
	}
	bo = Fn2525(m, k, ay)
	a = m.M
	aA = bo
	goto h
U:
	A = af
	goto V
W:
	ah = A
	goto X
Y:
	n = int64(uint64(ai-aj) >> 2)
	goto Z
aa:
	al = n
	goto ab
ac:
	am = al
	goto ad
af:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[71]))))
	bp = Fn2523(m, F)
	a = m.M
	if bp == 0 {
		goto R
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[2]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	if uint32(bq) <= uint32(r) {
		k = az
		goto g
	}
	goto S
k:
	aC = c
	goto l
b:
	aq = 195
	goto x
c:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	goto d
n:
	if e&4398046511104 != 0 {
		aD = b + 16
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
o:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn989(m, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		goto p
	}
	return
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aE = 0
		goto ag
	}
	aP = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aP)), i)
	if base.F64_lt(S, float64(0)) != 0 {
		goto ah
	}
	aQ = S
ai:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
ag:
	K = aE
	goto r
ah:
	aQ = base.F64_add(S, aP)
	goto ai
s:
	T = float64(0)
	goto t
u:
	aH = c & 3
	if uint32(c) < 4 {
		P = 0
		goto aj
	}
	L = f
	N = f
	aI = 0
ak:
	t = N + d
	u = 4
	v = L + d
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+u))))
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(bA)
	aJ = 6
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(t+5))) = uint8(bB)
	aK = 8
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v+aK))))
	*(*uint8)(unsafe.Add(a, uint32(t+aJ))) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v+10))))
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(bD)
	O = aI + u
	if c&2147483644 != O {
		L = L + aK
		N = N + u
		aI = O
		goto ak
	}
	if aH == 0 {
		goto b
	}
	P = O
aj:
	aL = 4
	Q = d + P + f + aL
	R = d + P<<1 + f + aL
	aM = aH
al:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bE)
	aN = aM + -1
	if aN != 0 {
		Q = Q + 1
		R = R + 2
		aM = aN
		goto al
	}
	goto b
v:
	ap = 67
	goto w
}
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, k, d, D, E, l, F, G, H, n, g, o, p int32
	var q, I, J, K, h, L, N, O int32
	var r, s, t, u, v, P, i, w, x, y, z, Q, j, c, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, e, f, af, ag float64
	_ = N
	A = m.G0
	b = A - 192
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(B) <= uint32(b) {
		goto h
	}
	Fn962(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(r)
	if k == 6 {
		goto i
	}
	if k != 33 {
		goto j
	}
	d = b - (l4<<3+39)&-16
	m.G0 = d
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	u = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(u) {
		goto l
	}
	v = u
m:
	i = v
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto c
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(y) {
		goto o
	}
	z = y
p:
	j = z
f:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	if l4 < 1 {
		goto g
	}
	l = l4 << 3
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, d+24, l5, l)
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn1719(m, l0, 486, b+128, 0, b+112, b+96, l4+3, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	m.G0 = b + 192
	return
a:
	return
q:
	Fn2501(m, 42, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	K = m.G0
	h = K - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(h))) = 16784570
	L = *(*int32)(unsafe.Add(a, _consts[74]))
	N = Fn2475(m, L, 16784588, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = H + base.I32_trunc_sat_f64_u(af)
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1843 <= uint32(g) {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
	q = p & 7
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(R != 0)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0) != 1 {
		goto s
	}
	if q != 0 {
		goto q
	}
s:
	if q == 0 {
		goto t
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn1720(m, l0, p&39, g, b+32, o, b+16, b, l4, l5)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
j:
	Fn2501(m, 42, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto e
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
u:
	P = Fn2603(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = P
	goto e
l:
	v = 9221120237041090560
	goto m
c:
	j = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
v:
	Q = Fn2603(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = Q
	goto f
o:
	z = 9221120237041090560
	goto p
t:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn1719(m, l0, g, b+80, o, b+64, b+48, l4, l5)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2445(m *base.Module, l0 int32) {
	a := m.M
	var l, U, b, v, w, x, n, o, y, p, V, q, z, A, B, W int32
	var h, X, Y, C, r, s, i, D, Z, aa, E, ab, F, G, c, H int32
	var e, d, I, ac, j, ad, J, ae, K, L, af, ag, ah, ai, aj, ak int32
	var al, am, an, k, ao, N, ap, O, P, aq, ar, as, at, Q, R, t int32
	var S, T, au, u, av, aw, ax, ay int32
	var f, g, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	_, _, _ = W, Y, Z
	l = 0
	U = m.G0
	b = U - 208
	m.G0 = b
	v = -1
	w = l
	x = l
	n = l
	o = l
j:
	if v == 1 {
		c = w
		H = x
		e = n
		d = o
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	p = y + l0
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	q = y + V
	f = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if 18444492273895866367 < uint64(f) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
f:
	g = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if 18444492273895866367 < uint64(g) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
g:
	B = *(*int32)(unsafe.Add(a, uint32(p)+28))
	W = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = h + 1
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	if h < X {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	Y = 0
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	if C <= r {
		D = r
		goto m
	}
	s = r
n:
	if s != 0 {
		goto o
	}
	i = 8
p:
	if i < C {
		s = i
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = i
	D = i
m:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	E = Fn906(m, aa, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = E
	if E != 0 {
		goto h
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = b + 208
	return
b:
	goto q
c:
	at = int32(m.ExcTag)
	aX = int64(m.ExcVals[0])
	m.ExcPending = 0
	if at == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
e:
	if H != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	az = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	I = b + 72
	ac = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch ac {
	case 0:
		goto a
	default:
	case 2:
		goto u
	}
	Fn2504(m, 16784443)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if f&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
		z = b + 176
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
l:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
		A = b + 160
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	F = ab + h*164
	G = b + 124
	if G == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	c = q
	H = 0
	e = B
	d = h
	goto e
o:
	i = s << 1
	goto p
v:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	am = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[97])) = am
	aN = *(*int64)(unsafe.Add(a, _consts[98]))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[98])) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aN
	aP = *(*int64)(unsafe.Add(a, _consts[99]))
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[99])) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aP
	an = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[100])) = an
	k = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if k == al {
		goto d
	}
	ao = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if N == ao {
		goto d
	}
	if uint32(k) < uint32(N) {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	O = int32(uint32(k) >> 5)
	P = ap + O&134217472 + O&224
	aR = *(*int64)(unsafe.Add(a, uint32(P)))
	aS = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(aS^-1) == 0 {
		goto d
	}
w:
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(k)>>9)))) = uint8(ar)
d:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	Fn1039(m, b+128, b+104, b+88)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	goto b
x:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = d
	if ah == ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aF = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	Fn1216(m, b+144, b+56, b+40)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	goto b
a:
	ah = Fn2622(m, c)
	a = m.M
	goto x
u:
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = e
	aB = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aC
	j = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if j == 0 {
		goto a
	}
	ad = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	if J == ad {
		goto a
	}
	if uint32(j) < uint32(J) {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	K = int32(uint32(j) >> 5)
	L = ae + K&134217472 + K&224
	aD = *(*int64)(unsafe.Add(a, uint32(L)))
	aE = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if aD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(aE^-1) == 0 {
		goto a
	}
z:
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(j)>>9)))) = uint8(ag)
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	Fn2617(m, b+24, c, b+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	goto b
r:
	Q = int32(aX)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 124
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if T == 0 {
		goto i
	}
	if S == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if au == S {
		goto A
	}
	u = 0
B:
	if u != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(b)+204))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+200))
		ax = *(*int32)(unsafe.Add(a, uint32(b)+196))
		v = u
		w = av
		x = R
		n = aw
		o = ax
		goto j
	}
	Fn20(m, t, R)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	u = T
	goto B
}
func Fn2640(m *base.Module, l0 float64) float64 {
	u := m.M
	var P, f, Q, R, v, w int32
	var l, n, x, j, y int64
	var z, g, h, A, a, B, C, k, D, E, F, G, o, p, H, q float64
	var c, i, I, b, r, e, s, J, K, L, N, O, t, d float64
	P = m.G0
	f = P - 16
	m.G0 = f
	l = base.I64_reinterpret_f64(l0)
	n = int64(uint64(l)>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(l0, l0)
		} else {
			Q = Fn2641(m, l0, f)
			u = m.M
			o = *(*float64)(unsafe.Add(u, uint32(f)+8))
			p = *(*float64)(unsafe.Add(u, uint32(f)))
			j = base.I64_reinterpret_f64(p)
			R = base.B2i32(4604249089280835584 < uint64(j&9223372002495037440))
			if 4604249089280835584 < uint64(j&9223372002495037440) {
				if j < 0 {
					H = base.F64_neg(o)
				} else {
					H = o
				}
				q = float64(0)
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), H))
				v = base.I32_wrap_i64(int64(uint64(j) >> 63))
			} else {
				q = o
				c = p
				v = 0
			}
			w = Q & 1
			i = base.F64_mul(c, c)
			I = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			r = base.F64_add(base.F64_mul(I, float64(0.3333333333333341)), base.F64_add(q, base.F64_mul(i, base.F64_add(q, base.F64_mul(I, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
			e = base.F64_add(c, r)
			if R == 0 {
				if w == 0 {
					d = e
				} else {
					N = base.F64_div(float64(-1), e)
					y = -4294967296
					O = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & y)
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(N) & y)
					d = base.F64_add(base.F64_mul(N, base.F64_add(base.F64_add(base.F64_mul(O, t), float64(1)), base.F64_mul(base.F64_sub(r, base.F64_sub(O, c)), t))), t)
				}
			} else {
				if w != 0 {
					s = float64(-1)
				} else {
					s = float64(1)
				}
				J = base.F64_add(c, base.F64_sub(r, base.F64_div(base.F64_mul(e, e), base.F64_add(s, e))))
				K = base.F64_sub(s, base.F64_add(J, J))
				if v&1 != 0 {
					L = base.F64_neg(K)
				} else {
					L = K
				}
				d = L
			}
		}
	} else {
		if uint64(n) < 1044381696 {
			d = l0
		} else {
			z = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), float64(3.061616997868383e-17))
			x = l & 9223372002495037440
			if 4604249089280835584 < uint64(x) {
				g = z
			} else {
				g = l0
			}
			h = base.F64_mul(g, g)
			A = base.F64_mul(g, h)
			a = base.F64_mul(h, h)
			B = float64(0)
			C = base.F64_add(base.F64_mul(A, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), B)), B))
			k = base.F64_add(g, C)
			if uint64(x) < 4604249089280835585 {
				d = k
			} else {
				D = float64(1)
				E = base.F64_add(z, base.F64_sub(C, base.F64_div(base.F64_mul(k, k), base.F64_add(k, D))))
				F = base.F64_sub(D, base.F64_add(E, E))
				if l < 0 {
					G = base.F64_neg(F)
				} else {
					G = F
				}
				d = G
			}
		}
	}
	m.G0 = f + 16
	return d
}
