package p296

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p295"
	"unsafe"
)

func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, p, P, Q, R, S, T, U, V, W, X, q, Y, Z, aa int64
	var ab, ac, ad, ae, af, r, s, t, u, ag, i, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as int64
	var at, g, au, v, w float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 2
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4692730608193896448
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 733392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9394(m, b+224, b+184, 2488416, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	f = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto j
	}
	if o != 33 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8721(m, c+32, c+16)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(q+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(au))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+120, 376, 5508456)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	i = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = r<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ag = Fn9997(m, g)
	a = m.M
	i = ag
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, f, B, C, D int32
	var c, g, E, F, h, i, G, H, I, J, K, L, N, O, j, k int64
	var l, P, Q, n, R, d, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var o, p, ag, e, q, ah float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+336, b+208, 97528, 2627952)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	x = Fn10129(m, b+192, 98968, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10129(m, b+176, 98992, 16)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + l1
	ah = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 6328, 2628024)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2400
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		P = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto a
}
func Fn452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, n, e, f, T, g, i, U, o, p, q, V, W int32
	var X, r, s, t, u, Y, v, Z, w, aa, x, y int32
	var h, ab, ac, ad, ae, z, A, af, ag, j, ah, ai, aj, ak, B, al int64
	var am, C, D, E, an, ao int64
	var ap, aq, c, F, k, G, H, d, I, ar, J, as, K, l, L, N float64
	var O, P float64
	Q = m.G0
	b = Q - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(R-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto e
	}
	f = n
f:
	if f == 0 {
		g = n
		goto g
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = T
g:
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[4])))
	if int32(uint32(i)>>16) != g {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	o = e + U
	p = i & 65535
	q = p << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	aq = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aq
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9881(m, b+208, b+112, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if base.I32_wrap_i64(j) == 4 {
		goto i
	}
	if j == 1 {
		r = b + 208
		goto j
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn9067(m, b+176, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = b + 176
j:
	c = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	u = int32(uint32(t)>>6) & 1
	if u != 0 {
		goto m
	}
	H = float64(0)
n:
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	if u == 0 {
		goto d
	}
	if j == 1 {
		v = b + 208
		goto o
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9067(m, b+176, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = b + 176
o:
	d = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
q:
	N = base.F64_convert_i32_u(y & 2)
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	O = float64(0)
	if base.F64_eq(N, O) != 0 {
		goto s
	}
	P = O
t:
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
d:
	m.G0 = b + 2272
	return
a:
	return
e:
	f = base.I32_trunc_sat_f64_u(ap)
	goto f
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn9162(m, b+176, b+128, 261480, 2982552)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		x = 0
		goto u
	}
	K = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), K)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto v
	}
	L = l
w:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
u:
	y = x
	goto q
i:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	C = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn9070(m, b+192, 6, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	I = float64(0)
	ar = *(*float64)(unsafe.Add(a, uint32(b)+192))
	w = base.F64_gt(ar, I)
	if w != 0 {
		goto x
	}
	J = I
y:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	if w == 0 {
		goto d
	}
	D = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9070(m, b+176, 6, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+176))
	N = as
	goto r
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		s = 0
		goto z
	}
	F = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(k, float64(0)) != 0 {
		goto A
	}
	G = k
B:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
z:
	t = s
	goto l
A:
	G = base.F64_add(k, F)
	goto B
m:
	H = float64(1)
	goto n
x:
	J = float64(1)
	goto y
v:
	L = base.F64_add(l, K)
	goto w
s:
	P = float64(1)
	goto t
}
func Fn1006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, e, l, n, f, g, c, h, b, o, i, p, q, r int32
	var d, s float64
	var j, t, u, v, w, x, y, z, A, B int64
	k = m.G0
	e = k - 2160
	m.G0 = e
	if 33030144 <= uint32(e+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(l-(e+112)) < 131073 {
		goto a
	}
	Fn8678(m, e+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(g)+8))
	h = 42
	Fn9120(m, e+96, h)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(e)+96))
	b = f + base.I32_trunc_sat_f64_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = d
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+91)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+163)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+165)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+166)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+167)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+233)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+234)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+238)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+307)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+309)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+310)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+311)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+376)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+377)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	if i != 0 {
		goto c
	}
	p = Fn10115(m, 314328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = base.F64_convert_i32_u(p)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	t = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	Fn9394(m, e+64, e+48, 2225472, e+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	Fn10004(m, l0, e+16, e)
	a = m.M
f:
	m.G0 = e + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(i)
	goto d
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, f, B, C, D int32
	var c, g, E, F, h, i, G, H, I, J, K, L, N, O, j, k int64
	var l, P, Q, n, R, d, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var o, p, ag, e, q, ah float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+336, b+208, 97528, 2630328)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	x = Fn10129(m, b+192, 99456, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10129(m, b+176, 99488, 11)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + l1
	ah = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 6328, 2630400)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2400
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		P = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto a
}
func Fn1219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var r, a, s, t, g, c, u, h, v, w, x, y, z, A, B, C int32
	var D, i, E int32
	var j, k, F, G, H, I, J, d, K, L, N, O, P, Q, l, R int64
	var S, T, U, V, e, W, X, Y, Z, aa, ab, n, f, o, p, ac int64
	var ad, ae, af, ag int64
	var q, ah, ai, aj float64
	r = m.G0
	a = r - 2624
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(s-(a+576)) < 131073 {
		goto b
	}
	Fn8678(m, a+576)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	h = g + u
	j = int64(*(*uint8)(unsafe.Add(b, uint32(h)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = j
	q = *(*float64)(unsafe.Add(b, uint32(h)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = q
	Fn9120(m, a+528, 2)
	b = m.M
	ah = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = ah
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	F = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = F
	Fn10157(m, a+496, a+288, 721928, 5513064)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = H
	Fn10157(m, a+480, a+272, 722080, 5513136)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	Fn10157(m, a+464, a+256, 710072, 5513208)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	K = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Q
	Fn9876(m, a+448, a+240, a+224, a+208, a+192)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = ai
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	R = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	Fn10157(m, a+416, a+176, 721928, 5513280)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	Fn10157(m, a+400, a+160, 722080, 5513352)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = V
	Fn10157(m, a+384, a+144, 710072, 5513424)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	W = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ab
	Fn9876(m, l0, a+128, a+112, a+96, a+80)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	i = g + D
	aj = *(*float64)(unsafe.Add(b, uint32(i)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = aj
	n = int64(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = n
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f
	o = 4694346684128296960
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	ac = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	af = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	Fn9933(m, a+304, a+64, a+48, a+32, a+16, a)
	b = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = a + 2624
		return
	}
a:
	return
}
func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, p, P, Q, R, S, T, U, V, W, X, q, Y, Z, aa int64
	var ab, ac, ad, ae, af, r, s, t, u, ag, i, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as int64
	var at, g, au, v, w float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 2
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683538553546735616
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 732600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9394(m, b+224, b+184, 2487480, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	f = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto j
	}
	if o != 33 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8721(m, c+32, c+16)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(q+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(au))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+120, 376, 5506296)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	i = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = r<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ag = Fn9997(m, g)
	a = m.M
	i = ag
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, p, P, Q, R, S, T, U, V, W, X, q, Y, Z, aa int64
	var ab, ac, ad, ae, af, r, s, t, u, ag, i, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as int64
	var at, g, au, v, w float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 2
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4692091654499205120
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 732672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9394(m, b+224, b+184, 2487624, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	f = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto j
	}
	if o != 33 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8721(m, c+32, c+16)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(q+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(au))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+120, 376, 5506440)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	i = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = r<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ag = Fn9997(m, g)
	a = m.M
	i = ag
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn1498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, A, f, B, C, D, E, F, G, H, I int32
	var g, J, h, e, K, L, i, N, O, P int32
	var c, j, Q, k, R, l, n, o, p, q, S, T, U, r, s, t int64
	var u, V, W, X, Y, Z, aa, ab, ac int64
	var d, ad float64
	_ = E
	v = m.G0
	b = v - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	y = Fn9404(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(y)
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn10157(m, b+240, b+144, 96568, 2098896)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch f {
	case 0:
		goto e
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto f
	case 3:
		goto d
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	}
	if f == 67 {
		goto j
	}
	if f != 195 {
		goto d
	}
j:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = d
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	B = Fn10129(m, b+128, 536, 9)
	a = m.M
	if B != 0 {
		goto k
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = 4681372515640016896
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9239(m, l0, b, 1310672564)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	m.G0 = b + 2368
	return
a:
	return
f:
	d = float64(96584)
	goto b
d:
	d = float64(111656)
	goto b
g:
	d = float64(96632)
	goto b
h:
	d = float64(96616)
	goto b
i:
	d = float64(96600)
	goto b
e:
	d = float64(536)
	goto b
k:
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	if D != 0 {
		goto m
	}
	E = Fn9367(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	G = Fn10129(m, b+112, 536, 9)
	a = m.M
	if G != 0 {
		goto n
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	g = 2
	J = Fn10113(m, I+g, H)
	a = m.M
	Fn9120(m, b+256, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+256))
	e = h + base.I32_trunc_sat_f64_u(ad)
	K = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_convert_i32_u(J)
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(L)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	if i != 0 {
		goto o
	}
	N = Fn10115(m, 96648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(N)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn9394(m, b+240, b+96, 2099040, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
p:
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	u = 4680772732047065088
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn8814(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
q:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto l
n:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	goto q
o:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(i)
	goto p
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, p, P, Q, R, S, T, U, V, W, X, q, Y, Z, aa int64
	var ab, ac, ad, ae, af, r, s, t, u, ag, i, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as int64
	var at, g, au, v, w float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 2
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694348058517831680
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 733328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9394(m, b+224, b+184, 2488272, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	f = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto j
	}
	if o != 33 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8721(m, c+32, c+16)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(q+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(au))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+120, 376, 5508312)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	i = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = r<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ag = Fn9997(m, g)
	a = m.M
	i = ag
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn1771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, p, P, Q, R, S, T, U, V, W, X, q, Y, Z, aa int64
	var ab, ac, ad, ae, af, r, s, t, u, ag, i, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as int64
	var at, g, au, v, w float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 2
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4684526189866385408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 732704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9394(m, b+224, b+184, 2487696, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	f = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto j
	}
	if o != 33 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8721(m, c+32, c+16)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(q+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(au))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+120, 376, 5506512)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	i = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = r<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ag = Fn9997(m, g)
	a = m.M
	i = ag
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn2068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, e, w, f, x, y, z, A, B, C int32
	var c, g, D, E, F, G, H, I, h, J, K, i, j, L, N, O int64
	var k, P, Q, R, S, T, U, V, W int64
	var l, n, o, X, p, d, q float64
	r = m.G0
	b = r - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn10157(m, b+208, b+48, 97528, 3572808)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	A = Fn10129(m, b+32, 102032, 14)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.F64_convert_i32_s(A)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	q = float64(0)
	if base.F64_gt(d, q)|base.F64_lt(d, q) != 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn10157(m, b+192, b+16, 97528, 3572880)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	C = Fn10129(m, b, 98056, 13)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(C)
b:
	m.G0 = b + 2272
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn10157(m, b+208, b+128, 97528, 3572664)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	h = 2
	e = Fn10129(m, b+112, 137248, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(e)
	if e == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn10157(m, b+192, b+96, 3152, 3572736)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x = base.B2i32(f == 1)
	if x == 0 {
		goto g
	}
	if f == 1 {
		goto h
	}
	o = float64(0)
i:
	k = h
	p = o
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	goto b
f:
	if g == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	u = Fn10003(m, b+144)
	a = m.M
	if u == 0 {
		goto e
	}
	goto d
g:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	j = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn8774(m, b+176, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	X = *(*float64)(unsafe.Add(a, uint32(b)+176))
	k = O
	p = X
	goto j
h:
	o = float64(1)
	goto i
}
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, h, d, e, A, f, g, B, i, j, k, C, D int32
	var E, l, F, G, H, I int32
	var c, J, K, L, N, n, o, p, q, O, P, r, Q, R, s, S int64
	var T, U, t, u, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak int64
	var al, am, v, w, an float64
	x = m.G0
	b = x - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = A
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[15])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + B
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	am = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = am
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	q = 4681486864849305600
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn9870(m, l0, b+208, b+192, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(r+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
e:
	m.G0 = b + 2416
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(al)
	goto g
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	Fn9162(m, b+288, b+224, 310312, 3639048)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	an = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = an
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn10157(m, b+320, b+144, 376, 3639120)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn8763(m, b+256, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4688754361830998016
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn9218(m, b+304, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9933(m, b+288, b+64, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto e
j:
	if r == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	E = Fn10003(m, b+160)
	a = m.M
	if E != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, i, j, g, d, x, h, e, y, k, f, l, z int32
	var A, B, C, D, E, F, G, H, I, J, K int32
	var c, L, N, n, O, P, Q, o, p, R, S, T, U, V, W, X int64
	var Y, q, Z, aa, ab, ac, ad, r, ae, af, ag, s, ah, ai, aj, t int64
	var ak, al float64
	u = m.G0
	b = u - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	i = 0
	j = 1
	g = Fn10114(m, i, j)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	x = Fn10113(m, d+2986, i)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + h
	y = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(x)
	Fn10056(m, g)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	k = 2
	Fn9120(m, b+304, k)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, uint32(b)+304))
	f = h + base.I32_trunc_sat_f64_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(j)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if l != 0 {
		goto c
	}
	z = Fn10115(m, 443744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(z)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	Fn9394(m, b+224, b+192, 2261544, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn9304(m, b+224, b+160, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn10113(m, d+2984, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(C)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn9166(m, b+320, b+112, 102440, b+96, 3796728, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn10113(m, d+2985, 0)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(G)
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9166(m, b+224, b+80, 107224, b+64, 3796800, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	I = Fn10113(m, d+2987, g)
	a = m.M
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(I)
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn9166(m, b+224, b+48, 101768, b+32, 3798096, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	al = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = al
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9166(m, b+224, b+16, 443896, b, 3798168, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2384
	return
}
func Fn2723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, h, d, e, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E int32
	var c, j, F, G, H, I, J, K, L, N, f, O, P, Q, i, k int64
	var l, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, g, ad, ae int64
	var af, ag int64
	var ah, ai, aj, ak float64
	n = m.G0
	b = n - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(o-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, q, 2)
	a = m.M
	e = h + d
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ah
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	Fn9551(m, b+320, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+320))
	s = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ai))+12))
	if s == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	Fn10157(m, b+288, b+208, 435952, 4503552)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	Fn9881(m, b+304, b+192, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	i = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(i)
	aj = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aj
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = k
	l = 4680882133454028800
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	w = Fn10003(m, b+128)
	a = m.M
	if w == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9554(m, b+2384, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = Fn10113(m, z+5053, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(A)
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ak))+12))
	if B == y {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn10157(m, b+272, b+96, 167048, 4503768)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9870(m, b+2384, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 2400
	return
a:
	return
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn8739(m, b+304, b+160, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9190(m, b+2384, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var c, d, E, F, G, H, I, J, K, L, N, O, P, Q, e, f int64
	var R, S, T, U, V, W, g, h, X, Y, Z, aa, ab, ac, i, j int64
	var ad, ae, af, ag, ah, ai, k, l, aj, ak, n int64
	var o, p float64
	q = m.G0
	b = q - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(d+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto b
	}
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn10157(m, b+304, b+32, 444040, 3931152)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9881(m, b+304, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2400
		return
	}
a:
	return
b:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	Fn10157(m, b+336, b+256, 444040, 3930864)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	Fn9881(m, b+304, b+240, b+224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	Fn10157(m, b+320, b+208, 444072, 3930936)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	f = 4687777995505532928
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn9870(m, b+304, b+192, b+176, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn10157(m, b+304, b+144, 444040, 3931008)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn9881(m, b+304, b+128, b+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn10157(m, b+304, b+96, 444072, 3931080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn9870(m, b+304, b+80, b+64, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
e:
	if d == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	t = Fn10003(m, b+272)
	a = m.M
	if t == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, k, c, d, G, e, i, H, l, n, o, I, J int32
	var K, L, p, f, N, g, j, O, q, r, s, P, Q, R int32
	var h, S, T, U, V, t, u, W, X, v, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, w, x, y, z, A, B, ah, ai, aj, ak, al, am, C int64
	var an, ao, ap, aq, ar float64
	D = m.G0
	b = D - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto h
	}
	d = k
i:
	if d == 0 {
		e = k
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = G
j:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[17])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + H
	n = i & 65535
	o = n << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = T
	ao = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ao
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9881(m, b+256, b+160, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if Y != v {
		goto l
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_gt(ap, float64(0)) != 0 {
		goto d
	}
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2336
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(an)
	goto i
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	Fn9162(m, b+2320, b+176, 451256, 4007616)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
d:
	p = 0
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad == 7 {
		goto m
	}
	f = p
n:
	if f == 0 {
		g = p
		goto o
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = N
o:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[18])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + O
	r = j & 65535
	s = r << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ae
	ar = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ar
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	Fn10157(m, b+224, b+80, 441968, 4007760)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn9933(m, b+2320, b+64, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	K = Fn10149(m, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 1 {
		goto e
	}
	goto d
m:
	f = base.I32_trunc_sat_f64_u(aq)
	goto n
f:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn9162(m, b+2320, b+96, 441472, 4007688)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, f, B, C, D int32
	var c, g, E, F, h, i, G, H, I, J, K, L, N, O, j, k int64
	var l, P, Q, n, R, d, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var o, p, ag, e, q, ah float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+336, b+208, 97528, 2689800)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	x = Fn10129(m, b+192, 98472, 16)
	a = m.M
	if x != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10129(m, b+176, 98376, 14)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + l1
	ah = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 6328, 2689872)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2400
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		P = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto a
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, g, h, c, v, i, w, x, y, z, j, f, A int32
	var B, C, D, E, k, F, G, H, I, J, K int32
	var d, l, L, N, O, n, o, P, Q, R, S, p, T, e, U, V int64
	var W, X, Y, Z, aa, ab, q, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var r int64
	var al float64
	s = m.G0
	b = s - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	g = 2
	Fn9120(m, b+304, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = h + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if i != 0 {
		goto c
	}
	w = Fn10115(m, 537816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(w)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	Fn9394(m, b+320, b+192, 2327856, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn9304(m, b+320, b+160, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	if base.I32_wrap_i64(p) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	Fn9166(m, b+224, b+112, 537840, b+96, 4471224, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	j = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	A = Fn10113(m, f+4760, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(A)
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == j {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn9166(m, b+320, b+80, 537864, b+64, 4471296, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn10113(m, f+4759, 0)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(D)
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9166(m, b+224, b+48, 537944, b+32, 4471368, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	k = 0
	F = Fn10113(m, f+4758, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(F)
	G = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if G == k {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9166(m, b+224, b+16, 537840, b, 4471440, 1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, f, B, C, D int32
	var c, g, E, F, h, i, G, H, I, J, K, L, N, O, j, k int64
	var l, P, Q, n, R, d, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var o, p, ag, e, q, ah float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+336, b+208, 97528, 2642568)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	x = Fn10129(m, b+192, 98352, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10129(m, b+176, 98400, 14)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + l1
	ah = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 6328, 2642640)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2400
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		P = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto a
}
func Fn3812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, f, B, C, D int32
	var c, g, E, F, h, i, G, H, I, J, K, L, N, O, j, k int64
	var l, P, Q, n, R, d, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var o, p, ag, e, q, ah float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+336, b+208, 97528, 2657112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	x = Fn10129(m, b+192, 98512, 12)
	a = m.M
	if x != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10129(m, b+176, 106168, 14)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + l1
	ah = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 6328, 2657184)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2400
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		P = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto a
}
func Fn3881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var c, E, F, G, H, I, J, d, K, L, N, O, P, Q, R, S int64
	var e, T, U, V, W, f, g, X, Y, Z, aa, ab, ac, ad, ae, h int64
	var i, af, ag, ah, ai, aj, ak, j int64
	var k, l, n, o float64
	p = m.G0
	b = p - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	Fn10157(m, b+416, b+272, 101680, 4287840)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	Fn9881(m, b+368, b+256, b+240)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(d+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+368))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto c
	}
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2480
	return
a:
	return
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	Fn10157(m, b+400, b+208, 101616, 4287912)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn9881(m, b+352, b+192, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(e+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+352))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn10157(m, b+384, b+144, 454800, 4287984)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	i = 4691872027051556864
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn9870(m, b+336, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn10015(m, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d == 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
b:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn10157(m, b+384, b+64, 454800, 4288056)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	g = 4691873813757952000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9870(m, b+304, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn10015(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	x = Fn10003(m, b+160)
	a = m.M
	if x != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn3908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, f, B, C, D int32
	var c, g, E, F, h, i, G, H, I, J, K, L, N, O, j, k int64
	var l, P, Q, n, R, d, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var o, p, ag, e, q, ah float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+336, b+208, 97528, 2687640)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	x = Fn10129(m, b+192, 101744, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10129(m, b+176, 107128, 13)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + l1
	ah = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 6328, 2687712)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2400
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		P = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto a
}
func Fn3934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, g, z, h, f, A, B, C, i, D, E, F, G int32
	var d, H, I, j, k, J, K, L, N, O, P, Q, R, l, e, n int64
	var S, T, U, V, W, X, Y, Z, o, p, q, c, r, s, t, aa int64
	var ab, ac, ad int64
	var u, v, ae float64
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
		goto b
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g != 1 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	Fn9419(m, b+368, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	v = *(*float64)(unsafe.Add(a, uint32(b)+368))
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if k != 1 {
		goto g
	}
	if j != 1 {
		goto a
	}
	if base.F64_ne(v, u) != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2496
	return
b:
	return
a:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	i = C + l1
	ae = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ae
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn9870(m, b+416, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if V&4294967167 != 67 {
		goto h
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4692495312705552384
	Fn10143(m, b+384, 3, b+288)
	a = m.M
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	t = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn9118(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn10015(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(u) {
		goto a
	}
	goto c
f:
	if g&-129 == 67 {
		goto c
	}
	goto a
g:
	h = base.I32_wrap_i64(j)
	f = base.I32_wrap_i64(k)
	if f&-129 != 67 {
		goto j
	}
	if h&-129 == 67 {
		goto k
	}
j:
	if f != h {
		goto a
	}
	if f != 4 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	A = Fn10146(m, b+192, b+176)
	a = m.M
	if A != 0 {
		goto a
	}
	goto c
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	B = Fn10130(m, b+160, b+144)
	a = m.M
	if B == 0 {
		goto a
	}
	goto c
h:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn9072(m, b+336, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, f, B, C, D int32
	var c, g, E, F, h, i, G, H, I, J, K, L, N, O, j, k int64
	var l, P, Q, n, R, d, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var o, p, ag, e, q, ah float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+336, b+208, 97528, 2641272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	x = Fn10129(m, b+192, 100624, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10129(m, b+176, 102808, 17)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + l1
	ah = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 6328, 2641344)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2400
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		P = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto a
}
func Fn4015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, h, d, c, C, i, D, E, F, j, G, H, I int32
	var J, K, L, N int32
	var k, l, O, e, n, f, o, P, Q, p, q, R, r, s, g, t int64
	var u, v, w, x, y, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae float64
	z = m.G0
	b = z - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = h + d
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + C
	ab = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ab
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	Fn10157(m, b+352, b+208, 129072, 2715000)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	n = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	o = 4682073454302724096
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	Fn9876(m, b+320, b+192, b+176, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+320))
	p = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ac
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = h + F
	ad = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ad
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn10157(m, b+320, b+128, 129072, 2715072)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	t = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn9870(m, b+320, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+320))
	v = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ae
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = Fn10113(m, I+425, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	K = Fn10115(m, 138832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(K)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	x = 4683599026686263296
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9183(m, b+320, b+64, b+48, b+32, 1044242923)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2432
	return
a:
	return
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto f
}
func Fn4063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, j, d, e, D, f int32
	var g, E, k, l, n, F, G int32
	var c, H, I, o, J, K, L, N, p, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, h, i, ae, af, ag, ah, ai int64
	var aj, q int64
	var ak, r, s, al, am float64
	t = m.G0
	b = t - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	Fn10157(m, b+288, b+192, 132312, 6104112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto g
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto b
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	Fn10157(m, b+272, b+176, 132312, 6104184)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	Fn10157(m, b+256, b+160, 700752, 6104256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(p+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+256))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto c
	}
b:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa == 7 {
		goto i
	}
	e = j
j:
	if e == 0 {
		f = j
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = D
k:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[20])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + E
	l = g & 65535
	n = l << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	am = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = am
f:
	h = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn9876(m, b+208, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2352
		return
	}
a:
	return
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn10157(m, b+240, b+128, 132312, 6104328)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn10157(m, b+224, b+112, 111736, 6104400)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn9887(m, b+208, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	if p == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	z = Fn10003(m, b+144)
	a = m.M
	if z != 0 {
		goto b
	}
	goto c
i:
	e = base.I32_trunc_sat_f64_u(al)
	goto j
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9162(m, b+208, b+64, 872136, 6104472)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, n, c, e, f, g, D, h, k, E, o, p, q int32
	var F, G, r, i, H, j, l, I, s, t, u, J, K, L, N, O int32
	var d, v, P, Q, R, S, T, U, w, x, V, W, X, Y, y, Z int64
	var aa, ab, ac, ad, ae, af, ag, z, ah, ai, aj, ak, al, am, an, ao int64
	var ap int64
	var aq, ar, as, at, au, av float64
	A = m.G0
	b = A - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, n, 2)
	a = m.M
	f = c + e
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aq
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto g
	}
	g = 0
h:
	if g == 0 {
		h = n
		goto i
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = D
i:
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[21])))
	if int32(uint32(k)>>16) != h {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	o = c + E
	p = k & 65535
	q = p << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	as = *(*float64)(unsafe.Add(a, uint32(o+q+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = as
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn9870(m, b+208, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = at
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	r = 0
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto l
	}
	i = r
m:
	if i == 0 {
		j = r
		goto n
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = H
n:
	if j == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[22])))
	if int32(uint32(l)>>16) != j {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	s = c + I
	t = l & 65535
	u = t << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	av = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = av
e:
	af = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = Fn10113(m, K+7418, e)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(L)
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn9876(m, b+160, b+64, b+48, b+32, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn10157(m, l0, b, 111736, 5860680)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
g:
	g = base.I32_trunc_sat_f64_u(ar)
	goto h
c:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	Fn9162(m, b+160, b+144, 597888, 5860464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto j
l:
	i = base.I32_trunc_sat_f64_u(au)
	goto m
d:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn9162(m, b+160, b+80, 598576, 5860536)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, c, g, v, w, x, y, z, A, d, B, e int32
	var f, C, h, i, j, D, E, F int32
	var k, l, G, H, I, n, o, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, p, q, ag int64
	var ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq float64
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
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + l1
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ao
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	Fn10157(m, b+352, b+256, 376, 3560568)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	Fn8763(m, b+304, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = 4688560160589742080
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	Fn9218(m, b+336, b+224, b+208, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn9933(m, l0, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	Fn10157(m, b+384, b+96, 97528, 3560640)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	A = Fn10129(m, b+80, 97696, 15)
	a = m.M
	if A == 0 {
		goto e
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto f
	}
	d = 0
g:
	if d == 0 {
		e = u
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
h:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[23])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + C
	i = f & 65535
	j = i << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	aq = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn10157(m, b+320, b+48, 130952, 3560784)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	m.G0 = b + 2448
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ap)
	goto g
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn9162(m, b+272, b+64, 308856, 3560712)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, o, D, p, q, c, r, i, E, F, G, s, H int32
	var I, J, K, L, N int32
	var f, O, P, t, Q, R, d, S, j, u, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, v, g, k, ag, ah, l, ai, aj, ak int64
	var w int64
	var e, al, am, x, an, h, n, y, z float64
	A = m.G0
	b = A - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+240)) < 131073 {
		goto f
	}
	Fn8678(m, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn10157(m, b+192, b+144, 433376, 3728184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if p != 72 {
		goto l
	}
	if t != 1 {
		goto d
	}
	if base.F64_gt(e, float64(-1))&base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		c = base.I32_trunc_sat_f64_u(e)
		goto m
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto n
	}
	q = 0
o:
	c = q
m:
	if 2147483646 < uint32(c) {
		goto h
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto h
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+192))
	r = base.I32_trunc_sat_f64_u(al)
	i = o + r
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(E) <= uint32(c) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(F) <= uint32(c) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(o+G+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	n = base.F64_reinterpret_i64(d)
	k = 1
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
q:
	m.G0 = b + 2288
	return
a:
	return
r:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto q
j:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn10157(m, b+208, b+16, 317016, 3728112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	if 1 < uint64(l+-1) {
		goto s
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto g
	}
e:
	goto r
k:
	if g != 7 {
		n = h
		k = g
		goto i
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto j
	}
	n = h
	k = g
	goto i
c:
	an = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if v == 0 {
		goto j
	}
	h = an
	g = v
	goto k
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn9878(m, b+176, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
l:
	if p&-129 != 67 {
		goto d
	}
	if t != 1 {
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn9060(m, b+176, b+128, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
n:
	q = -1
	goto o
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn9878(m, b+176, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(r)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn9424(m, b+176, b+32, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
p:
	if d&4398046511104 == 0 {
		goto t
	}
	s = b + 176
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	am = *(*float64)(unsafe.Add(a, uint32(b)+176))
	x = am
	j = S
u:
	if base.I32_wrap_i64(j) != 0 {
		h = x
		g = j
		goto k
	}
	goto b
t:
	x = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	j = int64(uint64(d)>>43) & 255
	goto u
s:
	if l == 0 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	N = Fn10003(m, b)
	a = m.M
	if N != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, a, t, u, v, w, e, x, y, z, A, B, C, f, D, E int32
	var g int32
	var c, h, i, F, G, j, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, ag int64
	var ah, l, n, ai, aj, o int64
	var d, p, ak, q, r float64
	s = m.G0
	a = s - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(t-(a+384)) < 131073 {
		goto c
	}
	Fn8678(m, a+384)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	v = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if v == 1 {
		goto e
	}
	d = float64(0)
f:
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	p = float64(0)
	if base.F64_gt(d, p)|base.F64_lt(d, p) != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	e = w + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i
	ak = *(*float64)(unsafe.Add(b, uint32(e)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = ak
	if i != 6 {
		goto h
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	Fn8778(m, a+288, a+176)
	b = m.M
	j = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(j+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+288))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto b
	}
d:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ad
	Fn9881(m, a+336, a+80, a+64)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
k:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	ag = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ah
	l = 4691409132656263168
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	f = Fn10151(m, a+48, a+32)
	b = m.M
	if f != 2 {
		g = f
		goto l
	}
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	ai = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	o = 4691409132656263168
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = o
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	D = Fn9093(m, a+16, a)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = D
l:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(g)
g:
	m.G0 = a + 2432
	return
a:
	return
e:
	d = float64(1)
	goto f
h:
	S = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = T
	Fn10157(m, a+304, a+240, 96720, 6222624)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	Fn9870(m, a+352, a+224, a+208, a+192)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
b:
	J = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	Fn10157(m, a+320, a+144, 96720, 3901776)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	Fn9870(m, a+336, a+128, a+112, a+96)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
i:
	if j == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	x = Fn10003(m, a+160)
	b = m.M
	if x == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, f, B, C, D int32
	var c, g, E, F, h, i, G, H, I, J, K, L, N, O, j, k int64
	var l, P, Q, n, R, d, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var o, p, ag, e, q, ah float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+336, b+208, 97528, 2625216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	x = Fn10129(m, b+192, 98096, 16)
	a = m.M
	if x != 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10129(m, b+176, 98120, 17)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + l1
	ah = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 6328, 2625288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2400
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	u = Fn10003(m, b+224)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ag = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
h:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		P = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto a
}
func Fn5766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, s, t, u, v, f, w, x, y int32
	var z int32
	var c, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var d, Q, R, S, T, g, h, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah int64
	var ai, i, j, k float64
	l = m.G0
	b = l - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	Fn10157(m, b+336, b+224, 139696, 5096976)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	e = Fn10129(m, b+208, 98904, 14)
	a = m.M
	if e != 0 {
		goto e
	}
	i = base.F64_convert_i32_u(e)
	d = 2
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if 1 < uint64(d+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
d:
	m.G0 = b + 2400
	return
a:
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	Fn10157(m, l0, b+192, 129200, 5097048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	Fn10157(m, b+320, b+176, 183536, 5097120)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	Fn10157(m, b+304, b+160, 111736, 5097192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn9886(m, b+240, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+240))
	i = ai
	d = P
	goto f
b:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn10157(m, b+240, b+96, 139696, 5097264)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	f = Fn10129(m, b+80, 599464, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(f)
	if f == 0 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn10157(m, b+288, b+64, 111688, 5097336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn10157(m, b+272, b+48, 183536, 5097408)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn10157(m, b+256, b+32, 111736, 5097480)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9886(m, b+240, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
h:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto d
g:
	if d == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	u = Fn10003(m, b+112)
	a = m.M
	if u != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var u, a, v, w, x, i, y, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	var j, K, L, N, O, P, Q, R, S, T, c, U, V, W, X, Y int64
	var Z, k, l, n, o, aa, ab, p, ac, ad, e, q, r, ae, f, af int64
	var ag, d, ah, s, t, g, h float64
	u = m.G0
	a = u - 2368
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(v-(a+304)) < 131073 {
		goto d
	}
	Fn8678(m, a+304)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(l1)
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = j
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	i = x + l1
	K = int64(*(*uint8)(unsafe.Add(b, uint32(i)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = K
	ag = *(*float64)(unsafe.Add(b, uint32(i)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = ag
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = N
	Fn10157(m, a+256, a+192, 183536, 4813656)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = P
	Fn10157(m, a+240, a+176, 111736, 4813728)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	Fn9900(m, a+2352, a+160, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	d = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn10157(m, a+288, a+128, 183536, 4813800)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	Fn10157(m, a+272, a+112, 368, 4813872)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(a)+280))
	if D != 7 {
		goto g
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto b
	}
g:
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	Fn10157(m, a+2352, a+96, 183536, 4814016)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = k
	Fn10157(m, a+2352, a+80, 368, 4814088)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	Fn10157(m, a+224, a+64, 3152, 4814160)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	Fn5854(m, a+2352, a+48)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	if 1 < uint64(p+-1) {
		goto h
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto c
	}
b:
	if c == 0 {
		goto i
	}
	if c != 7 {
		f = c
		h = d
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		f = c
		h = d
		goto e
	}
i:
	f = 195
	h = float64(639568)
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = h
	af = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(l0))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
j:
	m.G0 = a + 2368
	return
a:
	return
c:
	if c == 0 {
		goto k
	}
	if c != 7 {
		e = c
		g = d
		goto f
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		e = c
		g = d
		goto f
	}
k:
	e = 195
	g = float64(639568)
f:
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	q = 4693740853221392384
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	ae = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	Fn5860(m, l0, a+16, a)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
h:
	if p == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	I = Fn10003(m, a+32)
	b = m.M
	if I == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, I, j, c, d, J, e, h, K, k, l, n int32
	var L, N, O, o, f, P, g, i, Q, p, q, r, R, S int32
	var s, t, T, U, u, V, W, X, Y, Z, aa, ab, v, ac, ad, ae int64
	var w, af, ag, ah, ai, aj, ak, x, y, al, am, an, ao, z int64
	var A, B, ap, aq, C, D, ar, as float64
	E = m.G0
	b = E - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	s = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Fn9906(m, b+224, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(u+-1) {
		goto i
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+224))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto d
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
j:
	m.G0 = b + 2304
	return
a:
	return
d:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto k
	}
	d = j
l:
	if d == 0 {
		e = j
		goto m
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = J
m:
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[24])))
	if int32(uint32(h)>>16) != e {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + K
	l = h & 65535
	n = l << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	aq = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aq
n:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn9881(m, b+192, b+96, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+192))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
f:
	o = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto p
	}
	f = o
q:
	if f == 0 {
		g = o
		goto r
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = P
r:
	if g == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[25])))
	if int32(uint32(i)>>16) != g {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + Q
	q = i & 65535
	r = q << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	as = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = as
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
i:
	if u == 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	I = Fn10003(m, b+128)
	a = m.M
	if I == 0 {
		goto b
	}
	goto d
k:
	d = base.I32_trunc_sat_f64_u(ap)
	goto l
e:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	Fn9162(m, b+240, b+112, 267952, 3308064)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	if w == 0 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	O = Fn10003(m, b+64)
	a = m.M
	if O != 0 {
		goto b
	}
	goto f
p:
	f = base.I32_trunc_sat_f64_u(ar)
	goto q
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn9162(m, b+176, b+48, 269176, 3308136)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var x, a, y, z, A, g, B, C, D, h, E, F, G, H, I int32
	var J, i, j, K float64
	var k, L, e, N, O, P, Q, l, R, S, f, T, U, V, W, X int64
	var Y, n, c, o, p, q, r, Z, aa, s, d, t, u, v, w, ab int64
	var ac int64
	x = m.G0
	a = x - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(y-(a+496)) < 131073 {
		goto d
	}
	Fn8678(m, a+496)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	g = A + l1
	J = *(*float64)(unsafe.Add(b, uint32(g)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = J
	k = int64(*(*uint8)(unsafe.Add(b, uint32(g)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	L = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = L
	Fn10157(m, a+464, a+256, 484240, 4341120)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	N = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Q
	Fn9870(m, a+448, a+240, a+224, a+208)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(l+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+448))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = t
	u = 4692083683039903744
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	w = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	Fn9118(m, a+416, a+176, a+160, a+144, a+128)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ac
	Fn10015(m, a+112)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	f = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if f == 0 {
		goto c
	}
	if uint32(base.I32_wrap_i64(f)+-1) < 2 {
		goto c
	}
	if f&4294967167 == 67 {
		goto c
	}
	K = *(*float64)(unsafe.Add(b, uint32(l4)))
	h = 0
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == h) == h {
		goto g
	}
c:
	E = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if E == 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	W = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	Fn10004(m, l0, a+16, a)
	b = m.M
i:
	m.G0 = a + 2544
	return
e:
	if l == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	D = Fn10003(m, a+192)
	b = m.M
	if D != 0 {
		goto f
	}
	goto b
g:
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	p = 4692088768281182208
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	r = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	Fn9118(m, a+336, a+96, a+80, a+64, a+48)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	Fn10015(m, a+32)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = Y
	goto i
}
func Fn6757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, c, l, D, d, E, e, j, F, n, o, p int32
	var G, q, f, H, g, k, I, r, s, t, J, K, L int32
	var h, N, i, u, v, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, w, x, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an int64
	var ao, y, ap, aq, ar, as float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	l = c + l1
	ao = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ao
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if N&4294967167 == 67 {
		goto f
	}
	y = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = y
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	Fn9870(m, b+208, b+192, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q == 7 {
		goto h
	}
	d = 0
i:
	if d == 0 {
		e = C
		goto j
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
j:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[26])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + F
	o = j & 65535
	p = o << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	aq = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aq
k:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	q = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if W == 7 {
		goto l
	}
	f = q
m:
	if f == 0 {
		g = q
		goto n
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = H
n:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[27])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + I
	s = k & 65535
	t = s << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	as = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = as
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn9876(m, b+240, b+112, b+96, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
f:
	y = float64(1)
	goto g
h:
	d = base.I32_trunc_sat_f64_u(ap)
	goto i
c:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn9162(m, b+208, b+144, 470656, 4249464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
l:
	f = base.I32_trunc_sat_f64_u(ar)
	goto m
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn9162(m, b+208, b+128, 470600, 4249536)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, d, e, y, z, A, B, C, D, E int32
	var c, j, F, f, G, H, I, J, k, K, L, N, O, P, l, Q int64
	var R, g, S, T, h, n, o, U, V, W, X, Y, Z, aa int64
	var p, i, q, ab, ac, ad, r, s, ae float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	d = x + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if e == w {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)+56))
	if e != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto b
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l1)
	j = base.I64_extend_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	Fn10157(m, b+160, b+128, 731528, 5504208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	if 1 < uint64(f+-1) {
		goto h
	}
	q = float64(0)
	if base.F64_gt(i, q)|base.F64_lt(i, q) == 1 {
		goto e
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto i
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto c
	}
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn10157(m, b+2288, b+48, 721928, 5504352)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	r = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = r
	if g == 0 {
		goto c
	}
	if g != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto c
	}
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn10157(m, b+192, b+32, 731648, 5504424)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	s = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto f
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
l:
	m.G0 = b + 2304
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	ab = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn10157(m, b+144, b+96, 731528, 5504280)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9164(m, b+2288, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.F64_eq(ac, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto l
h:
	if f == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	z = Fn10003(m, b+112)
	a = m.M
	if z == 0 {
		goto b
	}
	goto e
f:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ae = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn9886(m, b+2288, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	goto k
}
func Fn6858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, i, f, d, z, A, B, C, D, E, F int32
	var c, j, k, e, l, G, H, n, I, J, K, L, N, O, P, o int64
	var p, h, Q, R, q, S, T, U, V, W int64
	var X, Y, g, r, s, t, u float64
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
c:
	c = 0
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
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 3
	f = Fn10114(m, l1, i)
	a = m.M
	d = y + f
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = X
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < uint32(i) {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = Y
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = g
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(l+-1) {
		goto i
	}
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
j:
	t = float64(3128)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	if 1 < uint64(e+-1) {
		goto l
	}
	u = float64(0)
	if base.F64_gt(g, u)|base.F64_lt(g, u) != 1 {
		goto a
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	if e&4294967167 == 67 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn9072(m, b+176, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
n:
	o = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4691646077412048896
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn10143(m, b+224, 5, b+96)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = Fn10113(m, C+3587, f)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn6851(m, l0, E, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2352
		return
	}
d:
	return
b:
	t = float64(3120)
	goto k
i:
	if l == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	z = Fn10003(m, b+80)
	a = m.M
	if z != 0 {
		goto j
	}
	goto b
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	goto n
a:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	goto e
l:
	if e == 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	A = Fn10003(m, b+64)
	a = m.M
	if A != 0 {
		goto m
	}
	goto a
	goto a
}
func Fn7032(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, l, d, f, A, g, j, B, n, o, p, C, D int32
	var E, F, G, h, i, q, H, I, J int32
	var e, r, K, L, N, O, s, t, P, Q, R, S, T, U, V, k int64
	var W, X, Y, Z, aa, ab, ac, c, u, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, v, w float64
	x = m.G0
	b = x - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == r {
		goto f
	}
	f = l
g:
	if f == 0 {
		g = l
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = A
h:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	n = d + B
	o = j & 65535
	p = o << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	al = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = al
i:
	s = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn9870(m, l0, b+176, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn10157(m, b+304, b+128, 3152, 2960520)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	if 1 < uint64(k+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
e:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	h = Fn10049(m, G, 72)
	a = m.M
	i = d + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn10109(m, h, q, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn9185(m, b+272, b+80, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	Fn10017(m, 42, 96824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	f = base.I32_trunc_sat_f64_u(ak)
	goto g
d:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	Fn9162(m, b+288, b+192, 244096, 2960448)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	goto e
j:
	if k == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	F = Fn10003(m, b+112)
	a = m.M
	if F != 0 {
		goto e
	}
	goto b
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9166(m, b+208, b+16, 244216, b, 2960592, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.G0 = b + 2384
	return
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, p, P, Q, R, S, T, U, V, W, X, q, Y, Z, aa int64
	var ab, ac, ad, ae, af, r, s, t, u, ag, i, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as int64
	var at, g, au, v, w float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 2
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4691881647778299904
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 732400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9394(m, b+224, b+184, 2487048, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	f = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto j
	}
	if o != 33 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8721(m, c+32, c+16)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(q+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(au))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+120, 376, 5505864)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	i = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = r<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ag = Fn9997(m, g)
	a = m.M
	i = ag
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn7178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, f, w, g, x, y, z, A, B int32
	var C, D, E, F int32
	var c, G, H, I, J, K, L, h, N, O, P, Q, e, R, d, i int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, j, k, af int64
	var ag, l int64
	var n, o, ah, ai float64
	p = m.G0
	b = p - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+384)) < 131073 {
		goto d
	}
	Fn8678(m, b+384)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	Fn10157(m, b+368, b+224, 101488, 4286544)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9881(m, b+272, b+208, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(h+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto b
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2432
	return
a:
	return
g:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	Fn10157(m, b+256, b+160, 430440, 4286616)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	if e == 0 {
		goto h
	}
	if e != 7 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto e
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	g = f + w
	ai = *(*float64)(unsafe.Add(a, uint32(g)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ai
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn9881(m, b+336, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn10157(m, b+320, b+112, 430880, 4286688)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn10157(m, b+304, b+96, 376, 4286760)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn10157(m, b+288, b+80, 430440, 4286832)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9166(m, b+256, b+64, 430440, b+48, 4286904, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn10157(m, b+256, b+32, 430440, 4286976)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn9881(m, b+256, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
f:
	if h == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	u = Fn10003(m, b+176)
	a = m.M
	if u == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, p, P, Q, R, S, T, U, V, W, X, q, Y, Z, aa int64
	var ab, ac, ad, ae, af, r, s, t, u, ag, i, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as int64
	var at, g, au, v, w float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 2
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694479725035257856
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 732568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9394(m, b+224, b+184, 2487408, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	f = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto j
	}
	if o != 33 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	Fn8721(m, c+32, c+16)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(q+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(au))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+120, 376, 5506224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	i = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = r<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ag = Fn9997(m, g)
	a = m.M
	i = ag
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn7354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, k, d, e, E, f, i, F, l, n, o, G, H int32
	var I, p, q, g, J, h, j, K, r, s, t, L, N, O, P, Q int32
	var u int32
	var c, R, S, T, U, v, w, V, W, x, X, Y, Z, aa, y, z int64
	var ab, ac, A, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an float64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[32])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + F
	n = i & 65535
	o = n << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = S
	aj = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = aj
i:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn10157(m, b+176, b+96, 263112, 3370848)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn10157(m, b+2256, b+80, 263160, 3370920)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if x != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2272
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ai)
	goto g
c:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn9162(m, b+2256, b+112, 245536, 3370776)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = 0
	q = base.B2i32(x != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ak) != p)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	if q != 1 {
		goto d
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto k
	}
	g = 0
l:
	if g == 0 {
		h = p
		goto m
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = J
m:
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[33])))
	if int32(uint32(j)>>16) != h {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + K
	s = j & 65535
	t = s << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Y
	am = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = am
n:
	y = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn10157(m, b+144, b+48, 263112, 3371064)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn10157(m, b+128, b+32, 263160, 3371136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if ad != A {
		goto o
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+128))
	u = base.F64_ge(an, float64(0))
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	goto d
k:
	g = base.I32_trunc_sat_f64_u(al)
	goto l
e:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn9162(m, b+2256, b+64, 245536, 3370992)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	P = Fn10149(m, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = base.B2i32(uint32(P) < 2)
	goto p
}
func Fn7378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, t, u, e, v, w, x, y, z, f, A, B int32
	var c, C, g, D, E, F, G, H, I, h, i, j, J, K, k, l int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, n, d, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, o, p, ak float64
	q = m.G0
	b = q - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	if base.I32_wrap_i64(g) != 0 {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto h
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if t != 7 {
		goto d
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto d
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2384
	return
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l5)))
	v = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aj))))
	if uint32(v) < 2 {
		goto j
	}
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	i = 4680796921302876160
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	Fn8778(m, b+256, b+224)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(j+-1) {
		goto k
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+256))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto e
	}
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn9881(m, b+304, b+128, b+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l4))) = X
j:
	f = e + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ak = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ak
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn9870(m, b+288, b+96, b+80, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto m
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
i:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto b
e:
	k = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	Fn10157(m, b+272, b+192, 96720, 4499304)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn9870(m, b+304, b+176, b+160, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
k:
	if j == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	w = Fn10003(m, b+208)
	a = m.M
	if w == 0 {
		goto f
	}
	goto e
m:
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto b
}
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, g, d, e, w, i, x, y, z, A, B, C, D int32
	var E, F, G, H, I, h, J int32
	var c, j, k, K, L, l, n, N, O, P, Q, R, S, T, U, V int64
	var W, X, f, Y, Z, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj int64
	var ak, al, p, am, q, r, s float64
	t = m.G0
	b = t - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = g + d
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ak
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	al = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = al
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9551(m, b+240, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+240))
	i = g + base.I32_trunc_sat_f64_u(p)
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2368
	return
a:
	return
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = Fn10113(m, A+4297, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C == z {
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	Fn10157(m, b+256, b+176, 129848, 4375320)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn9870(m, b+272, b+160, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if G != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	am = *(*float64)(unsafe.Add(a, uint32(b)+272))
	H = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(am))))
	q = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
	s = q
l:
	h = base.F64_eq(s, float64(0))
d:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(h)
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto m
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Fn8724(m, b+272, b+112, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto j
n:
	if base.I32_wrap_i64(o) != 1 {
		h = 0
		goto d
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(r) == 0)
	goto d
k:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9872(m, b+304, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if o != 1 {
		goto n
	}
	s = r
	goto l
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto b
}
func Fn8095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var q, a, r, s, t, u, d, v, w, x, y, z, A, B, C int32
	var c, h, D, E, i, j, F, G, k, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, e int64
	var ae, af int64
	var ag, ah, ai, l, n, f, o, p, g float64
	q = m.G0
	a = q - 2368
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(r-(a+304)) < 131073 {
		goto c
	}
	Fn8678(m, a+304)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if h == c {
		goto d
	}
	if h != 7 {
		goto j
	}
	ag = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		goto d
	}
j:
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	Fn10157(m, a+288, a+208, 3152, 4457112)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	d = u + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	ah = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = ah
	j = *(*int64)(unsafe.Add(b, uint32(a)+296))
	ai = *(*float64)(unsafe.Add(b, uint32(a)+288))
	if i != 9 {
		goto k
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn8778(m, a+224, a+128)
	b = m.M
	k = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if 1 < uint64(k+-1) {
		goto l
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+224))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
f:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	Fn8800(m, a+2352, a+32, a+16)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	e = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	f = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = e
	if 1 < uint64(e+-1) {
		goto m
	}
	o = float64(0)
	if base.F64_gt(f, o)|base.F64_lt(f, o) == 1 {
		goto b
	}
h:
	g = float64(1)
i:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2368
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	S = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	Fn10157(m, a+240, a+192, 97168, 6252648)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Z
	Fn9870(m, a+2352, a+176, a+160, a+144)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
e:
	J = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	Fn10157(m, a+256, a+96, 97168, 4457184)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = R
	Fn9870(m, a+2352, a+80, a+64, a+48)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
l:
	if k == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	v = Fn10003(m, a+112)
	b = m.M
	if v == 0 {
		goto f
	}
	goto e
b:
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(j)
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = ai
	p = float64(0)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		g = p
		goto i
	}
	Fn10056(m, l1)
	b = m.M
	g = p
	goto i
m:
	if e == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a))) = af
	C = Fn10003(m, a)
	b = m.M
	if C == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn8114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, e, f, u, v, w, g, d int32
	var x, h, y, z, A int32
	var c, i, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var j, Q, R, S, T, U, V, k, W, X, Y, Z, aa, ab, ac, ad int64
	var ae int64
	var af, ag, ah, ai float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i == c {
		goto d
	}
	if i != 7 {
		goto e
	}
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto d
	}
e:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	Fn10157(m, b+304, b+192, 139696, 4909992)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	q = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if q == 0 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
b:
	m.G0 = b + 2368
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693634338032451584
	goto b
f:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	r = Fn10129(m, b+160, 657752, 6)
	a = m.M
	if r != 0 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	s = Fn10129(m, b+144, 627144, 7)
	a = m.M
	if s == 0 {
		goto h
	}
g:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	t = Fn10129(m, b+128, 653768, 6)
	a = m.M
	if t == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	ag = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn10157(m, b+272, b+112, 592584, 4910064)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn10157(m, b+256, b+96, 594416, 4910136)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn10157(m, b+224, b+80, 128032, 4910208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+224))
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	g = 2
	Fn9120(m, b+240, g)
	a = m.M
	ai = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = e + base.I32_trunc_sat_f64_u(ai)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693879872722829312
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if h != 0 {
		goto j
	}
	y = Fn10115(m, 658616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(y)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9394(m, b+224, b+64, 2413824, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9870(m, b+224, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693897052592013312
	goto b
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto k
}
func Fn8126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, i, d, f, z, g, h, A, j, k, l int32
	var B, C, n, D, o, e, p, E, F, G, H int32
	var c, q, I, J, K, L, N, O, P, Q, R, S, T, U, r, V int64
	var s, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, t int64
	var aj, ak, al, am, an, ao, ap float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if q == c {
		goto c
	}
	if q != 7 {
		goto e
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto c
	}
e:
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn10157(m, b+192, b+160, 271072, 3233112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+192))
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn10157(m, b+192, b+144, 271056, 3233184)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto f
	}
	f = i
g:
	if f == 0 {
		g = i
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = z
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	am = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[35])))
	if int32(uint32(h)>>16) != g {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	j = d + A
	k = h & 65535
	l = k << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	an = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = an
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	C = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	n = d + C
	ao = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ao
	r = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	Fn10157(m, b+224, b+112, 274936, 3233328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 2
	Fn9120(m, b+208, o)
	a = m.M
	ap = *(*float64)(unsafe.Add(a, uint32(b)+208))
	e = d + base.I32_trunc_sat_f64_u(ap)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ak
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if p != 0 {
		goto j
	}
	E = Fn10115(m, 281512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(E)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn9394(m, b+192, b+96, 2216472, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9933(m, b+192, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = base.I32_trunc_sat_f64_u(al)
	goto g
d:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn9162(m, b+192, b+128, 245448, 3233256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto k
}
func Fn8194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var z, a, A, B, C, D, E, g, F, G, h, H, I int32
	var c, j, J, K, L, N, d, k, O, P, l, Q, R, n, e, o int64
	var p, S, T, q, U, V, r, W, X, s, Y, Z, t int64
	var u, v, i, w, x, y, f, aa float64
	z = m.G0
	a = z - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(A-(a+304)) < 131073 {
		goto e
	}
	Fn8678(m, a+304)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(j+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(b, uint32(l2)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto c
	}
i:
	L = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	Fn10157(m, a+288, a+144, 368, 4536168)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+288))
	d = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(d+-1) {
		goto j
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+288))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
	f = float64(590976)
	e = 195
b:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = f
k:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	p = 4693323519839174656
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	S = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	Fn9233(m, a+256, a+80, a+64)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if h < 6 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aa) == 0) != 0 {
		goto d
	}
	if h|128 == 195 {
		goto d
	}
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = q
	U = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	r = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	Fn9293(m, a+240, a+48, a+32)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	Y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Z
	t = 4672774884466622464
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn9233(m, l0, a+16, a)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
m:
	m.G0 = a + 2352
	return
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4693323382400221184
	goto m
h:
	if j == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	C = Fn10003(m, a+160)
	b = m.M
	if C != 0 {
		goto i
	}
	goto c
f:
	g = base.I32_wrap_i64(d)
	if g < 6 {
		goto g
	}
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(i) == 0) != 0 {
		goto g
	}
	if g|128 == 195 {
		f = i
		e = d
		goto b
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	Fn9293(m, a+272, a+112, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
j:
	y = float64(590976)
	k = 195
	if d == 0 {
		f = y
		e = k
		goto b
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	E = Fn10003(m, a+128)
	b = m.M
	if E == 0 {
		f = y
		e = k
		goto b
	}
	goto f
g:
	f = i
	e = d
	goto b
d:
	W = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = X
	goto l
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, w, x, y, c, z, A, B, C int32
	var h, D, E, i, d, j, F, G, H, I, k, e, l, J, K, L int64
	var N, n, f, o, O, P, Q, R, S, T, p, g, q, U, V, W int64
	var X, Y, Z, aa, ab int64
	var r, s, ac, ad, ae, af, ag, ah, ai, aj float64
	t = m.G0
	b = t - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(h+-1) {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
e:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	c = y + l1
	ac = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ac
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	Fn9876(m, b+352, b+272, b+256, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ae
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	af = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	Fn9876(m, b+352, b+208, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ag
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	ah = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	O = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn9933(m, b+352, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ai
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	aj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	Fn9933(m, b+352, b+64, b+48, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
		m.G0 = b + 2464
		return
	}
a:
	return
b:
	Fn10017(m, 42, 852704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	w = Fn10003(m, b+288)
	a = m.M
	if w != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn8575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, p, c, K, q, r, s, t, u, L int32
	var i, N, v, w, x, y, O, j, z, A, P, k, B, C, Q, l int64
	var D, E, R, n, F, G, S, o, T, U, V, W, X, Y int64
	var Z, d, e, f, g, h float64
	H = m.G0
	b = H - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p + K
	N = int64(*(*uint8)(unsafe.Add(a, uint32(q)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Z = *(*float64)(unsafe.Add(a, uint32(q)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Z
	d = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = *(*float64)(unsafe.Add(a, uint32(c)+24))
	f = *(*float64)(unsafe.Add(a, uint32(c)+40))
	g = *(*float64)(unsafe.Add(a, uint32(c)+56))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = v + -1
	if 3 < uint64(w) {
		goto a
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto i
	}
	x = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(x) {
		goto j
	}
	y = x
k:
	j = y
c:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	switch r + -1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
n:
	k = base.I64_extend_i32_u(r)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
d:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	switch s + -1 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	}
q:
	l = base.I64_extend_i32_u(s)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
e:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	switch t + -1 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
t:
	n = base.I64_extend_i32_u(t)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
f:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	switch u + -1 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
w:
	o = base.I64_extend_i32_u(u)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
g:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn9895(m, l0, b+40, b+24, b+8, 5, b+56)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2192
		return
	}
h:
	return
a:
	j = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto c
i:
	if base.F64_ge(h, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto a
	}
x:
	O = Fn9997(m, h)
	a = m.M
	j = O
	goto c
j:
	y = 9221120237041090560
	goto k
m:
	if base.F64_ge(d, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto n
	}
y:
	P = Fn9997(m, d)
	a = m.M
	k = P
	goto d
l:
	z = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(z) {
		goto z
	}
	A = z
A:
	k = A
	goto d
z:
	A = 9221120237041090560
	goto A
p:
	if base.F64_ge(e, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto q
	}
B:
	Q = Fn9997(m, e)
	a = m.M
	l = Q
	goto e
o:
	B = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(B) {
		goto C
	}
	C = B
D:
	l = C
	goto e
C:
	C = 9221120237041090560
	goto D
s:
	if base.F64_ge(f, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto t
	}
E:
	R = Fn9997(m, f)
	a = m.M
	n = R
	goto f
r:
	D = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(D) {
		goto F
	}
	E = D
G:
	n = E
	goto f
F:
	E = 9221120237041090560
	goto G
v:
	if base.F64_ge(g, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto w
	}
H:
	S = Fn9997(m, g)
	a = m.M
	o = S
	goto g
u:
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto I
	}
	G = F
J:
	o = G
	goto g
I:
	G = 9221120237041090560
	goto J
}
func Fn8915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, b, D, E, F, ag, j, o, ah, ai, aj, y, ak, G, z, s int32
	var al, am, H, an, ao, ap, aq, I, J, A, t, ar, as, at, K, au int32
	var k, p, av, aw, ax, B, ay, L, C, u, az, aA, N, aB, aC, aD int32
	var aE, l, aF, v, w, e, n, aG, aH, aI, O, P, q, r, aJ, aK int32
	var aL, Q, R, c, g, aM, aN, f, d, S, T, U, V, W, X, aO int32
	var Y, Z, aP, aQ, aR int32
	var aS, aT, aa, aU, aV, aW, aX, ab, aY, aZ, ac, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9 int64
	var x, ba, ad, bb, h, ae, bc, i float64
	_, _, _, _, _, _ = ai, an, aq, aw, aB, aE
	af = m.G0
	b = af - 112
	m.G0 = b
	D = (l5 - l2) << 1
	E = D + 6
	if uint32(E) < 8193 {
		goto o
	}
	F = 67
	ag = m.G0
	j = ag - 32
	m.G0 = j
	o = E
g:
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
	if ah != 0 {
		goto p
	}
	Fn10023(m)
	a = m.M
	goto g
c:
	if l4 <= l2 {
		goto h
	}
	x = base.F64_convert_i32_u(l)
	aF = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = v + base.I32_trunc_sat_f64_u(ba)
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	e = l2
	n = aF
q:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	ad = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ad
	if e < 0 {
		goto d
	}
	if ac != 195 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(ad, base.F64_convert_i32_s(aG)) == 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w+e)+4)))
	h = base.F64_convert_i32_u(aH)
r:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto i
	}
	q = base.I32_trunc_sat_f64_s(h)
s:
	r = e + 1
	if q == 34 {
		goto t
	}
	if q <= 31 {
		goto u
	}
	if q != 92 {
		f = q
		d = r
		goto a
	}
	if l4 <= r {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	ae = base.F64_convert_i32_s(r)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ae
	if e < -1 {
		goto e
	}
	if ac != 195 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(ae, base.F64_convert_i32_s(aJ)) == 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w+r)+4)))
	i = base.F64_convert_i32_u(aK)
w:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_s(i)
x:
	g = e + 2
	if 109 < c {
		goto y
	}
	if 97 < c {
		goto z
	}
	if c == 34 {
		goto f
	}
	if c == 47 {
		goto f
	}
	if c == 92 {
		goto f
	}
k:
	Fn10017(m, 44, 53872)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+13)>>3))+uint32(_consts[42]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[43]))))
	A = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	if uint32(ar) <= uint32(t) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44]))) = t + J
	as = *(*int32)(unsafe.Add(a, _consts[46]))
	at = 67
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(t)>>4)))) = uint8(at)
	l = t
	goto c
B:
	l = H
	goto c
C:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	aV = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(aV) >> 20)
	ap = *(*int32)(unsafe.Add(a, _consts[49]))
	aq = Fn9991(m, ap, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = j + 32
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44]))) = s + G
	am = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(s)>>4)))) = uint8(F)
	H = s
	goto l
p:
	ai = 0
	aS = *(*int64)(unsafe.Add(a, _consts[50]))
	aT = *(*int64)(unsafe.Add(a, _consts[51]))
	aa = aS + aT
	aU = Fn10050(m)
	a = m.M
	if aa < aU {
		goto E
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn10051(m, aa)
	a = m.M
E:
	if !(uint32(o) < 8193) {
		aj = Fn10052(m, o, F)
		a = m.M
		H = aj
		goto l
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[42]))))
	ak = Fn10048(m, y)
	a = m.M
	if ak == 0 {
		goto C
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[43]))))
	z = y * 12
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	al = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	if uint32(al) <= uint32(s) {
		o = G
		goto g
	}
	goto D
A:
	K = 67
	au = m.G0
	k = au - 32
	m.G0 = k
	p = J
m:
	av = *(*int32)(unsafe.Add(a, _consts[41]))
	if av != 0 {
		goto F
	}
	Fn10023(m)
	a = m.M
	goto m
G:
	l = N
	goto c
H:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	aZ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(aZ) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	aE = Fn9991(m, aD, 33555012, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = k + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44]))) = u + L
	aA = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(u)>>4)))) = uint8(K)
	N = u
	goto n
F:
	aw = 0
	aW = *(*int64)(unsafe.Add(a, _consts[50]))
	aX = *(*int64)(unsafe.Add(a, _consts[51]))
	ab = aW + aX
	aY = Fn10050(m)
	a = m.M
	if ab < aY {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	Fn10051(m, ab)
	a = m.M
J:
	if !(uint32(p) < 8193) {
		ax = Fn10052(m, p, K)
		a = m.M
		N = ax
		goto n
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[42]))))
	ay = Fn10048(m, B)
	a = m.M
	if ay == 0 {
		goto H
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[43]))))
	C = B * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	if uint32(az) <= uint32(u) {
		p = L
		goto m
	}
	goto I
v:
	Fn10017(m, 44, 53848)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 44, 53816)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Y = 0
	if Y < n {
		goto K
	}
	Z = Y
L:
	*(*int32)(unsafe.Add(a, uint32(v+l))) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(v+l3))) = r
	m.G0 = b + 112
	return
h:
	Fn10017(m, 44, 53848)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto h
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	Fn8876(m, b+80, b+64, b+48)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		bb = *(*float64)(unsafe.Add(a, uint32(b)+80))
		h = bb
		goto r
	}
b:
	return
i:
	if base.F64_lt(h, float64(0)) != 0 {
		goto N
	}
	O = 2147483647
O:
	if base.F64_ne(h, h) != 0 {
		goto P
	}
	P = O
Q:
	q = P
	goto s
N:
	O = -2147483648
	goto O
P:
	P = 0
	goto Q
a:
	if -1 < l {
		U = l
		goto R
	}
	if base.F64_lt(x, float64(0)) != 0 {
		goto S
	}
	S = 2147483647
T:
	if base.F64_ne(x, x) != 0 {
		goto U
	}
	T = S
V:
	U = T
R:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(v+U+n<<(uint(V)%32))+4)) = uint16(f)
	W = n + V
	if W < n {
		goto W
	}
	X = W
X:
	if d < l4 {
		e = d
		n = X
		goto q
	}
	goto M
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	Fn8876(m, b+80, b+32, b+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+80))
	i = bc
	goto w
j:
	if base.F64_lt(i, float64(0)) != 0 {
		goto Y
	}
	Q = 2147483647
Z:
	if base.F64_ne(i, i) != 0 {
		goto aa
	}
	R = Q
ab:
	c = R
	goto x
Y:
	Q = -2147483648
	goto Z
aa:
	R = 0
	goto ab
f:
	f = c
	d = g
	goto a
ac:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	aM = Fn8913(m, b, g, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	f = aM
	d = e + 6
	goto a
ad:
	f = 9
	d = g
	goto a
ae:
	f = 13
	d = g
	goto a
af:
	f = 10
	d = g
	goto a
ag:
	f = 12
	d = g
	goto a
y:
	switch c + -110 {
	case 0:
		goto af
	default:
		goto k
	case 4:
		goto ae
	case 6:
		goto ad
	case 7:
		goto ac
	}
z:
	switch c + -98 {
	case 0:
		f = 8
		d = g
		goto a
	default:
		goto k
	case 4:
		goto ag
	}
S:
	S = -2147483648
	goto T
U:
	T = 0
	goto V
W:
	X = 2147483647
	goto X
K:
	Z = n
	goto L
}
func Fn8916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn10157(m, l0, b+32, base.I32_trunc_sat_f64_u(aZ), l4)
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
	as = Fn10130(m, b+64, b+48)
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
	aE = Fn10130(m, b+96, b+80)
	a = m.M
	if aE != 0 {
		e = B
		goto b
	}
E:
	ac = j + 1
	goto B
f:
	av = Fn10005(m, n)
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
	Fn9303(m, l0, b+16, b, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto c
	}
n:
	return
}
func Fn9070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, n, d, e, o, p, q, r, f, g, s, t, u, v, h, w int64
	var x, y, z, A, B, C, D, E, F, G, H, I, i, J, K, L int64
	var N, O, P, Q, R, S, T, U, j, V, W, X, Y, k, Z, aa int64
	var ab, ac, ad, l int64
	var ae, b, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar float64
	c = 0
	ae = m.G0
	b = ae - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	if l1 == 0 {
		goto d
	}
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	j = n
e:
	if base.I32_wrap_i64(j) == 4 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn9067(m, b+256, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Y
f:
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if k == 4 {
		l = k
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn9067(m, b+256, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ac
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	l = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an != 4 {
		goto h
	}
	if l == 4 {
		goto i
	}
h:
	Fn10017(m, 42, 6552)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 272
	return
d:
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	e = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	Fn9293(m, b+192, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = r
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	g = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn9293(m, b+192, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h&4294967167 == 67 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if w&4294967167 == 67 {
		goto c
	}
	j = h & 4294967295
	goto e
a:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x&4294967167 != 67 {
		goto j
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if E&4294967167 != 67 {
		goto l
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
m:
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	aj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aj == 4 {
		goto n
	}
	if i&4294967295 != 4 {
		goto o
	}
n:
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9070(m, b+208, 0, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
p:
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
j:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn9072(m, b+256, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto k
l:
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn9072(m, b+256, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto m
o:
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn10147(m, b+208, b+48, b+32)
	a = m.M
	goto p
i:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	Fn9010(m, l0, l1, aq, ar)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, x, y, z, A, B, g, h, i, j, C, e, k, l, D, E int64
	var F, G, n, o, H, I, p, q, J, K, L, N, r, O, P, Q int64
	var R, S, T int64
	var U, b, V, s, W, X, Y, f, t, Z, aa, ab, ac, ad, ae int32
	var u, af, c, ag, ah, v, w, ai float64
	d = 0
	U = m.G0
	b = U - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	V = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	s = Fn10049(m, V, 40)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 40
	u = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 0 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(Y+s))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != t) == t {
		goto b
	}
	k = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn8774(m, b+240, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9295(m, l0, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn9303(m, b+272, b+112, b+96, 1689480292)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn9338(m, b+240, b+80, b+64, b+48, 10)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 40
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(r+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
c:
	m.G0 = b + 304
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x&4294967167 != 67 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = g + -1
	if 3 < uint64(h) {
		goto f
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	i = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(i) {
		goto l
	}
	j = i
m:
	e = j
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	Fn9072(m, b+256, b+176)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto j
	}
a:
	return
f:
	e = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	C = Fn9997(m, c)
	a = m.M
	e = C
	goto d
l:
	j = 9221120237041090560
	goto m
e:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 87784 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9117(m, b+240, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
h:
	if r == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	ad = Fn10003(m, b+32)
	a = m.M
	if ad == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn9122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, x, y, z, A, B, g, h, i, j, C, e, k, l, D, E int64
	var F, G, n, o, H, I, p, q, J, K, L, N, r, O, P, Q int64
	var R, S, T int64
	var U, b, V, s, W, X, Y, f, t, Z, aa, ab, ac, ad, ae int32
	var u, af, c, ag, ah, v, w, ai float64
	d = 0
	U = m.G0
	b = U - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	V = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	s = Fn10049(m, V, 45)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 45
	u = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 0 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(Y+s))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != t) == t {
		goto b
	}
	k = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn8774(m, b+240, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9295(m, l0, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn9303(m, b+272, b+112, b+96, 1689480292)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn9338(m, b+240, b+80, b+64, b+48, 10)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 45
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(r+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
c:
	m.G0 = b + 304
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x&4294967167 != 67 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = g + -1
	if 3 < uint64(h) {
		goto f
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	i = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(i) {
		goto l
	}
	j = i
m:
	e = j
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	Fn9072(m, b+256, b+176)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto j
	}
a:
	return
f:
	e = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	C = Fn9997(m, c)
	a = m.M
	e = C
	goto d
l:
	j = 9221120237041090560
	goto m
e:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 87848 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9117(m, b+240, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
h:
	if r == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	ad = Fn10003(m, b+32)
	a = m.M
	if ad == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn9123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, x, y, z, A, B, g, h, i, j, C, e, k, l, D, E int64
	var F, G, n, o, H, I, p, q, J, K, L, N, r, O, P, Q int64
	var R, S, T int64
	var U, b, V, s, W, X, Y, f, t, Z, aa, ab, ac, ad, ae int32
	var u, af, c, ag, ah, v, w, ai float64
	d = 0
	U = m.G0
	b = U - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	V = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	s = Fn10049(m, V, 43)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 43
	u = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 0 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(Y+s))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != t) == t {
		goto b
	}
	k = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn8774(m, b+240, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9295(m, l0, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn9303(m, b+272, b+112, b+96, 1689480292)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn9338(m, b+240, b+80, b+64, b+48, 10)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 43
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(r+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
c:
	m.G0 = b + 304
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x&4294967167 != 67 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = g + -1
	if 3 < uint64(h) {
		goto f
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	i = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(i) {
		goto l
	}
	j = i
m:
	e = j
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	Fn9072(m, b+256, b+176)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto j
	}
a:
	return
f:
	e = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	C = Fn9997(m, c)
	a = m.M
	e = C
	goto d
l:
	j = 9221120237041090560
	goto m
e:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 87856 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9117(m, b+240, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
h:
	if r == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	ad = Fn10003(m, b+32)
	a = m.M
	if ad == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, x, y, z, A, B, g, h, i, j, C, e, k, l, D, E int64
	var F, G, n, o, H, I, p, q, J, K, L, N, r, O, P, Q int64
	var R, S, T int64
	var U, b, V, s, W, X, Y, f, t, Z, aa, ab, ac, ad, ae int32
	var u, af, c, ag, ah, v, w, ai float64
	d = 0
	U = m.G0
	b = U - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	V = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	s = Fn10049(m, V, 44)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 44
	u = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 0 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(Y+s))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != t) == t {
		goto b
	}
	k = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn8774(m, b+240, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9295(m, l0, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn9303(m, b+272, b+112, b+96, 1689480292)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn9338(m, b+240, b+80, b+64, b+48, 10)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 44
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(r+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
c:
	m.G0 = b + 304
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x&4294967167 != 67 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = g + -1
	if 3 < uint64(h) {
		goto f
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	i = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(i) {
		goto l
	}
	j = i
m:
	e = j
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	Fn9072(m, b+256, b+176)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto j
	}
a:
	return
f:
	e = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	C = Fn9997(m, c)
	a = m.M
	e = C
	goto d
l:
	j = 9221120237041090560
	goto m
e:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 87896 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9117(m, b+240, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
h:
	if r == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	ad = Fn10003(m, b+32)
	a = m.M
	if ad == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn9125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, x, y, z, A, B, g, h, i, j, C, e, k, l, D, E int64
	var F, G, n, o, H, I, p, q, J, K, L, N, r, O, P, Q int64
	var R, S, T int64
	var U, b, V, s, W, X, Y, f, t, Z, aa, ab, ac, ad, ae int32
	var u, af, c, ag, ah, v, w, ai float64
	d = 0
	U = m.G0
	b = U - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	V = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	s = Fn10049(m, V, 42)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 42
	u = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 0 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(Y+s))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != t) == t {
		goto b
	}
	k = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn8774(m, b+240, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9295(m, l0, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn9303(m, b+272, b+112, b+96, 1689480292)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn9338(m, b+240, b+80, b+64, b+48, 10)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 42
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(r+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
c:
	m.G0 = b + 304
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x&4294967167 != 67 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = g + -1
	if 3 < uint64(h) {
		goto f
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	i = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(i) {
		goto l
	}
	j = i
m:
	e = j
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	Fn9072(m, b+256, b+176)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto j
	}
a:
	return
f:
	e = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	C = Fn9997(m, c)
	a = m.M
	e = C
	goto d
l:
	j = 9221120237041090560
	goto m
e:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 87904 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9117(m, b+240, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
h:
	if r == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	ad = Fn10003(m, b+32)
	a = m.M
	if ad == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, x, y, z, A, B, g, h, i, j, C, e, k, l, D, E int64
	var F, G, n, o, H, I, p, q, J, K, L, N, r, O, P, Q int64
	var R, S, T int64
	var U, b, V, s, W, X, Y, f, t, Z, aa, ab, ac, ad, ae int32
	var u, af, c, ag, ah, v, w, ai float64
	d = 0
	U = m.G0
	b = U - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	V = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	s = Fn10049(m, V, 47)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 47
	u = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 0 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(Y+s))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != t) == t {
		goto b
	}
	k = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn8774(m, b+240, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9295(m, l0, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn9303(m, b+272, b+112, b+96, 1689480292)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn9338(m, b+240, b+80, b+64, b+48, 10)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 47
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(r+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
c:
	m.G0 = b + 304
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x&4294967167 != 67 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = g + -1
	if 3 < uint64(h) {
		goto f
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto k
	}
	i = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(i) {
		goto l
	}
	j = i
m:
	e = j
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	Fn9072(m, b+256, b+176)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto j
	}
a:
	return
f:
	e = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
n:
	C = Fn9997(m, c)
	a = m.M
	e = C
	goto d
l:
	j = 9221120237041090560
	goto m
e:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 87920 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9117(m, b+240, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
h:
	if r == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	ad = Fn10003(m, b+32)
	a = m.M
	if ad == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn9347(m *base.Module) int32 {
	b := m.M
	var D, a, g, E, F, G, c, f, h, i, j, H, I, J, K, L int32
	var N, O, P, Q, k int32
	var l, n, o, p, q, d, R, r, s, t, u, e, S, T, v, w int64
	var x, y, U, V, z, A, W, X, Y, Z, B, C, aa, ab, ac, ad int64
	_ = L
	D = m.G0
	a = D - 480
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[53]))
	if g != 0 {
		k = g
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(b, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(b, _consts[54])))
	c = Fn10049(m, G, 7)
	b = m.M
	f = F + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977759232
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[53])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(c)
	l = 4679420332744900608
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = l
	n = 4680780978384273408
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	R = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	Fn9341(m, a+400, a+256, a+240, a+224, a+208, 3)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 4678645177047318528
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = s
	t = 4680781528140087296
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	S = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = T
	Fn9341(m, a+400, a+192, a+176, a+160, a+144, 3)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 4679350513756536832
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = w
	x = 4680782077895901184
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	U = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn9338(m, a+400, a+128, a+112, a+96, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4635329916471083008
	K = *(*int32)(unsafe.Add(b, _consts[55]))
	if K != 0 {
		goto e
	}
	L = Fn9346(m)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = z
	A = 4680766684733112320
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = A
	W = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	Fn9338(m, a+400, a+80, a+64, a+48, 10)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	B = 4676880460884738048
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = C
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	aa = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	Fn9338(m, a+400, a+32, a+16, a, 2)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, _consts[53]))
	k = Q
b:
	m.G0 = a + 480
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	if 66 < l1 {
		goto e
	}
	switch l1 + -35 {
	case 0:
		goto c
	case 1:
		goto b
	default:
	}
	if l1 == 1 {
		goto c
	}
f:
	if l1&-33 != 2 {
		goto g
	}
	d = Fn9351(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	return
c:
	an = Fn9362(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(an)
	return
b:
	b = Fn9377(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(b)
	return
e:
	if l1 == 195 {
		goto b
	}
	if l1 != 67 {
		goto f
	}
	goto b
a:
	return
g:
	switch l1 + -4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3, 4, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 29, 30, 31, 32, 33, 35, 42, 44, 45, 46:
		goto d
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 26:
		goto q
	case 27:
		goto r
	case 28:
		goto s
	case 34:
		goto t
	case 36:
		goto u
	case 37:
		goto v
	case 38:
		goto w
	case 39:
		goto x
	case 40:
		goto y
	case 41:
		goto z
	case 43:
		goto A
	case 47:
		goto B
	case 48:
		goto C
	case 49:
		goto D
	case 50:
		goto E
	case 51:
		goto F
	case 52:
		goto G
	default:
	}
	if l1 == 72 {
		goto H
	}
	if l1 != 81 {
		goto d
	}
	f = Fn9389(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
d:
	al = Fn9364(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(al)
	return
G:
	aj = Fn9401(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aj)
	return
F:
	ah = Fn9400(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ah)
	return
E:
	af = Fn9399(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(af)
	return
D:
	ad = Fn9395(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	return
C:
	ab = Fn9402(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ab)
	return
B:
	Z = Fn9398(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	return
A:
	X = Fn9387(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	return
z:
	V = Fn9369(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	return
y:
	T = Fn9381(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	return
x:
	R = Fn9371(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	return
w:
	P = Fn9383(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	return
v:
	N = Fn9336(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	return
u:
	K = Fn9339(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	return
t:
	I = Fn9397(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I)
	return
s:
	G = Fn9366(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
	return
r:
	E = Fn9391(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	return
q:
	C = Fn9393(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	return
p:
	A = Fn9403(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	return
o:
	y = Fn9347(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	return
n:
	w = Fn9359(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	return
m:
	u = Fn9375(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	return
l:
	s = Fn9353(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	return
k:
	q = Fn9373(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	return
H:
	o = Fn9342(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	return
j:
	l = Fn9355(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
i:
	j = Fn9379(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	return
h:
	h = Fn9349(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	return
}
func Fn9661(m *base.Module, l0 int32) {
	a := m.M
	var F, b, G, H, k, q, c, I, e, r, g, J, K, L, N, O int32
	var P, h, Q, s, R, S, T, U, V, W, t, u, l, n, v, X int32
	var o, i, f, p, Y, Z, aa, w, x, ab, ac, ad, ae, af, ag, ah int32
	var y int32
	var j, ai, aj, z, ak, al, am, an, d, A, B, ao, ap, aq, ar, as int64
	var at, C, au, av, aw, ax, ay, az int64
	var aA, aB, D, E float64
	_, _ = L, T
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto g
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	k = 0
	q = Fn10106(m, k, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q+c))) = k
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	ai = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn9881(m, b+208, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+216)))
	if z != 7 {
		h = 0
		goto d
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+208))
	e = base.I32_trunc_sat_f64_u(aA)
	r = c + e
	g = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if g == 0 {
		h = e
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	J = Fn9094(m, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		h = e
		goto d
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N+O+g*24)+22)))
	if P == 0 {
		goto h
	}
	h = e
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn8826(m, b+192, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = base.I32_trunc_sat_f64_u(aB)
	R = *(*int32)(unsafe.Add(a, uint32(c+s)))
	t = k
	u = h
	l = R
	n = 65536
	v = s
i:
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	if l == 0 {
		goto j
	}
	o = c + v
	i = 0
	f = t + c + 4
	p = c
k:
	if n != 65536 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(Y) <= uint32(i) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(Z) <= uint32(i) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(p+aa)))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
n:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	if n == ad {
		goto b
	}
	if z != 7 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, _consts[61]))
	if ae == X {
		goto b
	}
o:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn9434(m, b+144, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(C+-1) {
		goto p
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+144))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto b
	}
c:
	y = i + 1
	if l != y {
		i = y
		f = f + 12
		p = p + 8
		goto k
	}
j:
	m.G0 = b + 2272
	return
a:
	return
h:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, _consts[60]))
	W = *(*int32)(unsafe.Add(a, uint32(U+V+g*24)+8))
	t = W + 8
	u = e
	l = S
	n = g
	v = 0
	goto i
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	goto f
l:
	x = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	if ab&x == 0 {
		goto c
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if A == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ac)
	goto n
m:
	if d&4398046511104 != 0 {
		w = b + 160
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
b:
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn9643(m, b+160, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
p:
	if C == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	ag = Fn10003(m, b+32)
	a = m.M
	if ag == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn9690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, i, C, D, E, j, k, F, G, l, H, I, n int32
	var J, o, K, L, N, O, P, Q int32
	var f, R, S, e, p, T, U, V, W, q, r, X, s, Y, Z, aa int64
	var ab, ac, ad, ae, c, af, ag, ah, ai int64
	var aj, g, h, t, u, v, w, ak, al, d, x, y float64
	z = m.G0
	b = z - 2256
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+176)) < 131073 {
		goto e
	}
	Fn8678(m, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 72 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aj))))
	h = base.F64_convert_i32_u(D)
k:
	if base.F64_ge(h, float64(5)) == 0 {
		goto f
	}
	j = base.F64_le(h, float64(8))
	if j == 0 {
		goto f
	}
	if j != 0 {
		goto l
	}
	t = float64(0)
m:
	d = t
	c = 2
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	if 1 < uint64(c+-1) {
		goto n
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto c
	}
d:
	m.G0 = b + 2256
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	if i != 195 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = J + base.I32_trunc_sat_f64_u(ak)
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if K < 1 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(L)
o:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn9681(m, l0, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = al
	c = ae
	goto b
p:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	F = Fn10149(m, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 2 <= uint32(F) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	q = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = q
	X = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	l = Fn10149(m, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = base.B2i32(l < 1)
	if I == 0 {
		goto i
	}
	if l < 1 {
		goto q
	}
	v = float64(0)
r:
	d = v
	c = 2
	goto b
j:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn9872(m, b+2240, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4617315517961601024
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = p
	if e != p {
		goto p
	}
	h = g
	goto k
f:
	k = base.F64_eq(h, float64(4))
	if k != 0 {
		goto g
	}
	if k != 0 {
		goto s
	}
	u = float64(0)
t:
	d = u
	c = 2
	goto b
l:
	t = float64(1)
	goto m
s:
	u = float64(1)
	goto t
i:
	if base.I32_wrap_i64(e) == 1 {
		goto u
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	d = float64(0)
	c = s
	goto b
q:
	v = float64(1)
	goto r
u:
	n = base.I32_trunc_sat_f64_u(g)
	if n == 4 {
		goto g
	}
	if n == 4 {
		goto v
	}
	w = float64(0)
w:
	d = w
	c = 2
	goto b
v:
	w = float64(1)
	goto w
h:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn9869(m, b+160, b+64, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto o
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn9682(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
n:
	if c == 0 {
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	P = Fn10003(m, b+16)
	a = m.M
	if P == 0 {
		goto d
	}
	goto c
	goto c
}
