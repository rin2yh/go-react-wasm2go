package p295

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p294"
	"unsafe"
)

func Fn200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, P, p, Q, R, S, T, U, V, W, X, Y, q, Z, aa int64
	var ab, ac, ad, ae, af, ag, r, s, t, u, ah, i, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at int64
	var au, av, g, aw, v, w float64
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
	au = *(*float64)(unsafe.Add(a, uint32(l5)))
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 3
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(P)
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694449900782354432
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = av
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = au
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 732632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn9394(m, b+224, b+184, 2487552, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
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
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = W
	Fn8721(m, c+32, c+16)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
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
	aw = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(aw))))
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
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn10157(m, b+272, b+120, 376, 5506368)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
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
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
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
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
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
	ah = Fn9997(m, g)
	a = m.M
	i = ah
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto q
}
func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int64
	var ae, af, ag, ah, ai, aj, s, t, u, v, ak, j, w, x, al, am int64
	var an, ao, ap, aq, ar, as int64
	var at, au, g, av, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2512)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	at = *(*float64)(unsafe.Add(a, uint32(k)+2504))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694479725035257856
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9394(m, b+224, b+184, 2482152, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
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
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(av))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+272, b+120, 376, 5493984)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, q, c, f, N, g, k, O, r, s, t, P, Q int32
	var u, e, R, h, l, S, v, w, x, y, T, z, i, U, j, n int32
	var V, A, B, C, W, X, Y int32
	var D, Z, aa, ab, ac, o, ad, d, E, p, F, ae, af, ag, ah, ai int64
	var aj, ak, al, G, H, am, an, ao, ap int64
	var aq, ar, as, I, at, au, av float64
	J = m.G0
	b = J - 2288
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(K-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto h
	}
	f = q
i:
	if f == 0 {
		g = q
		goto j
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = N
j:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[5])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + O
	s = k & 65535
	t = s << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aa
	ar = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = ar
k:
	o = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	if o == 0 {
		goto l
	}
	if o != 7 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto b
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	Fn9311(m, b+176, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if base.I32_wrap_i64(p) == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = I
	u = 0
	if p == 7 {
		goto n
	}
	e = u
o:
	if e == 0 {
		h = u
		goto p
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = R
p:
	if h == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(l)>>16) != h {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	S = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + S
	w = l & 65535
	x = 3
	y = w << (uint(x) % 32)
	at = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(v+y+l&65528)+8)) = at
	*(*uint8)(unsafe.Add(a, uint32(v+w+y&524224))) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < uint32(x) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
b:
	z = 0
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto q
	}
	i = z
r:
	if i == 0 {
		j = z
		goto s
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = U
s:
	if j == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(n)>>16) != j {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + V
	B = n & 65535
	C = B << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aj
	av = *(*float64)(unsafe.Add(a, uint32(A+C+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = av
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9873(m, l0, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(aq)
	goto i
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9162(m, b+2272, b+128, 433376, 4170696)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
n:
	e = base.I32_trunc_sat_f64_u(I)
	goto o
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn9166(m, b+2272, b+80, 433376, b+64, 4170768, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
q:
	i = base.I32_trunc_sat_f64_u(au)
	goto r
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9162(m, b+2272, b+48, 433376, 4170840)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, A, h, e, c, j, B, k, C, l, g, D, n, E int32
	var F, G, i, H, I, J int32
	var d, o, p, q, r, s, K, L, N, O, P, Q, t, u, R, S int64
	var T, U, V, W, v, f, w, X, Y, Z, x int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai float64
	y = m.G0
	b = y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	d = 0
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 5)
	a = m.M
	c = h + e
	aa = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aa
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	ab = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ab
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	B = Fn10113(m, j+4112, e)
	a = m.M
	k = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(B)
	Fn10056(m, e)
	a = m.M
	C = Fn10113(m, j+4111, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(C)
	Fn10056(m, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l)
	g = h + l
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	n = h + D
	q = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	ac = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	if q != 6 {
		goto e
	}
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ad = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	ae = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ae
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	Fn8974(m, b+208, b+80, b+64, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	ah = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ah
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ai
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Fn9870(m, b+208, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2368
	return
a:
	return
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn10157(m, b+272, b+160, 26152, 6244368)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + G
	af = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ag
	t = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9876(m, b+208, b+144, b+128, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
h:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto i
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int64
	var ae, af, ag, ah, ai, aj, s, t, u, v, ak, j, w, x, al, am int64
	var an, ao, ap, aq, ar, as int64
	var at, au, g, av, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	at = *(*float64)(unsafe.Add(a, uint32(k)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4692091654499205120
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9394(m, b+224, b+184, 2482656, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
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
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(av))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+272, b+120, 376, 5496000)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, e, c, f, g, v, w, x, h, y, i, z, A int32
	var B int32
	var d, j, k, C, D, E, F, G, H, I, l, J, K, L, N, O int64
	var P, Q, n, R, S, T, U, o, V, W, X, Y, p, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, q, r, al, am float64
	s = m.G0
	b = s - 2400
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
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	ai = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ai
	if j != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	g = e + f
	aj = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aj
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn8974(m, b+2384, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	q = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = r
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(i) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	if n != 1 {
		goto c
	}
	if i&255 != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_add(q, r)
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9072(m, b+256, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4691462596409163776
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4693256587068833792
	Fn10143(m, b+2384, 3, b+208)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2400
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+288, b+192, 26152, 6257184)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = e + x
	ak = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ak
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn9876(m, b+2384, b+176, b+160, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn9558(m, b+2384, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = al
	if o&4294967167 != 67 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	goto g
h:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto i
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, E, k, e, h, F, c, l, G, H, I, J, K int32
	var L, N, O, P, Q int32
	var d, n, R, S, T, U, V, o, W, X, Y, Z, aa, ab, ac, ad int64
	var p, q, r, s, ae, i, t, u, v, w, af, j, x, y, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, z, A, f, g float64
	B = m.G0
	b = B - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	k = E + l1
	aq = *(*float64)(unsafe.Add(a, uint32(k)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	n = int64(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	e = b + 208
	h = b + 160
	F = m.G0
	c = F - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 6 {
		goto j
	}
	if l != 33 {
		goto k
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
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(o+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+208))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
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
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(ar))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+272, 8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn10157(m, b+256, b+128, 376, 4215624)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9306(m, b+192, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	q = p + -1
	if 3 < uint64(q) {
		goto b
	}
	switch base.I32_wrap_i64(q) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	r = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(r) {
		goto n
	}
	s = r
o:
	i = s
h:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	u = t + -1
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
	j = w
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn9895(m, b+240, b+80, b+64, b+48, 2, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn10157(m, b+224, b+32, 466424, 4215696)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto s
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
t:
	m.G0 = b + 2352
	return
l:
	if o == 0 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	J = Fn10003(m, b+144)
	a = m.M
	if J == 0 {
		goto g
	}
	goto f
b:
	i = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
u:
	ae = Fn9997(m, f)
	a = m.M
	i = ae
	goto h
n:
	s = 9221120237041090560
	goto o
c:
	j = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
v:
	af = Fn9997(m, g)
	a = m.M
	j = af
	goto i
q:
	w = 9221120237041090560
	goto r
s:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto t
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, K, l, L, N, n, O, d, o, e, P, f, i int32
	var Q, p, q, r, R, S, c, s, g, T, h, j, U, t, u, v int32
	var V, W int32
	var k, w, x, X, Y, y, Z, aa, ab, ac, ad, ae, z, A, B, C int64
	var af, ag, ah, ai, aj, ak, D, E, al, am, an, ao, ap, aq int64
	var F, G, ar, as, at, au float64
	H = m.G0
	b = H - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 7
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	w = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn9906(m, b+240, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(y+-1) {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(b)+240))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		d = l
		goto d
	}
	c = l
b:
	s = 0
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto i
	}
	g = s
j:
	if g == 0 {
		h = s
		goto k
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = T
k:
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[10])))
	if int32(uint32(j)>>16) != h {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + U
	u = j & 65535
	v = u << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	au = *(*float64)(unsafe.Add(a, uint32(t+v+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = au
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 2336
		return
	}
a:
	return
d:
	o = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto l
	}
	e = o
m:
	if e == 0 {
		f = o
		goto n
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = P
n:
	if f == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[11])))
	if int32(uint32(i)>>16) != f {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + Q
	q = i & 65535
	r = q << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	as = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = as
o:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn9870(m, b+272, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
	goto b
h:
	if y == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[0]))
		c = L
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	N = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	O = Fn10003(m, b+144)
	a = m.M
	if O == N {
		c = n
		goto b
	}
	d = n
	goto d
l:
	e = base.I32_trunc_sat_f64_u(ar)
	goto m
g:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn9162(m, b+208, b+128, 291112, 3384168)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto o
i:
	g = base.I32_trunc_sat_f64_u(at)
	goto j
e:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9162(m, b+208, b+64, 293848, 3384240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, q, c, e, P, f, l, Q, r, s, t, R, S int32
	var u, v, g, T, h, n, U, w, x, y, V, W, z, d, X, i int32
	var o, Y, A, B, C, D, Z, aa, ab int32
	var j, ac, ad, ae, af, p, ag, ah, ai, k, aj, ak, al, E, F, G int64
	var am, an, ao, ap, aq, ar, H int64
	var as, at, I, J, K, au, av float64
	L = m.G0
	b = L - 2224
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(N-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto h
	}
	e = q
i:
	if e == 0 {
		f = q
		goto j
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = P
j:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(l)>>16) != f {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + Q
	s = l & 65535
	t = s << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ad
	at = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = at
k:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	if 1 < uint64(p+-1) {
		goto l
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+128))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto e
	}
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto m
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
n:
	m.G0 = b + 2224
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(as)
	goto i
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn9162(m, b+2208, b+80, 428544, 4190568)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
o:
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
	u = 0
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = base.I32_trunc_sat_f64_u(K)
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k == 7 {
		goto p
	}
	g = u
q:
	if g == 0 {
		h = u
		goto r
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = T
r:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[13])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + U
	x = n & 65535
	y = x << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aj
	au = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = au
s:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn10157(m, b+96, b+32, 214592, 4190712)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if base.I32_wrap_i64(k) == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = K
	z = 0
	if k == 7 {
		goto t
	}
	d = z
u:
	if d == 0 {
		i = z
		goto v
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = X
v:
	if i == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[14])))
	if int32(uint32(o)>>16) != i {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	A = c + Y
	B = o & 65535
	C = 3
	D = B << (uint(C) % 32)
	av = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(A+D+o&65528)+8)) = av
	*(*uint8)(unsafe.Add(a, uint32(A+B+D&524224))) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < uint32(C) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
	goto b
l:
	if p == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	S = Fn10003(m, b+64)
	a = m.M
	if S == 0 {
		goto b
	}
	goto e
p:
	g = v
	goto q
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9162(m, b+2208, b+48, 428544, 4190640)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto s
t:
	d = v
	goto u
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9166(m, b+2208, b+16, 317016, b, 4190784, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto n
}
func Fn2476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5672616)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5672688)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5672760)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn2576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int64
	var ae, af, ag, ah, ai, aj, s, t, u, v, ak, j, w, x, al, am int64
	var an, ao, ap, aq, ar, as int64
	var at, au, g, av, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2784)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	at = *(*float64)(unsafe.Add(a, uint32(k)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4692730608193896448
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9394(m, b+224, b+184, 2482584, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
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
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(av))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+272, b+120, 376, 5494776)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn2671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5697240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5697312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5697384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn2919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(803016)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5723016)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5723088)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5723160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn3036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, E, k, e, h, F, c, l, G, H, I, J, K int32
	var L, N, O, P, Q int32
	var d, n, R, S, T, U, V, o, W, X, Y, Z, aa, ab, ac, ad int64
	var p, q, r, s, ae, i, t, u, v, w, af, j, x, y, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, z, A, f, g float64
	B = m.G0
	b = B - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	k = E + l1
	aq = *(*float64)(unsafe.Add(a, uint32(k)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	n = int64(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	e = b + 208
	h = b + 160
	F = m.G0
	c = F - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 6 {
		goto j
	}
	if l != 33 {
		goto k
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
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(o+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+208))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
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
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(ar))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+272, 8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn10157(m, b+256, b+128, 376, 4215840)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9306(m, b+192, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	q = p + -1
	if 3 < uint64(q) {
		goto b
	}
	switch base.I32_wrap_i64(q) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	r = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(r) {
		goto n
	}
	s = r
o:
	i = s
h:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	u = t + -1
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
	j = w
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn9895(m, b+240, b+80, b+64, b+48, 2, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn10157(m, b+224, b+32, 466440, 4215912)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto s
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
t:
	m.G0 = b + 2352
	return
l:
	if o == 0 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	J = Fn10003(m, b+144)
	a = m.M
	if J == 0 {
		goto g
	}
	goto f
b:
	i = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
u:
	ae = Fn9997(m, f)
	a = m.M
	i = ae
	goto h
n:
	s = 9221120237041090560
	goto o
c:
	j = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
v:
	af = Fn9997(m, g)
	a = m.M
	j = af
	goto i
q:
	w = 9221120237041090560
	goto r
s:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto t
}
func Fn3077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, E, k, e, h, F, c, l, G, H, I, J, K int32
	var L, N, O, P, Q int32
	var d, n, R, S, T, U, V, o, W, X, Y, Z, aa, ab, ac, ad int64
	var p, q, r, s, ae, i, t, u, v, w, af, j, x, y, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, z, A, f, g float64
	B = m.G0
	b = B - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	k = E + l1
	aq = *(*float64)(unsafe.Add(a, uint32(k)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	n = int64(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	e = b + 208
	h = b + 160
	F = m.G0
	c = F - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 6 {
		goto j
	}
	if l != 33 {
		goto k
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
	Fn8779(m, e, c)
	a = m.M
e:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(o+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+208))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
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
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(ar))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	Fn9120(m, b+272, 8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn10157(m, b+256, b+128, 376, 4216056)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9306(m, b+192, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	q = p + -1
	if 3 < uint64(q) {
		goto b
	}
	switch base.I32_wrap_i64(q) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	r = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(r) {
		goto n
	}
	s = r
o:
	i = s
h:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	u = t + -1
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
	j = w
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn9895(m, b+240, b+80, b+64, b+48, 2, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn10157(m, b+224, b+32, 466456, 4216128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto s
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
t:
	m.G0 = b + 2352
	return
l:
	if o == 0 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	J = Fn10003(m, b+144)
	a = m.M
	if J == 0 {
		goto g
	}
	goto f
b:
	i = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
u:
	ae = Fn9997(m, f)
	a = m.M
	i = ae
	goto h
n:
	s = 9221120237041090560
	goto o
c:
	j = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
p:
	if base.F64_ge(g, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
v:
	af = Fn9997(m, g)
	a = m.M
	j = af
	goto i
q:
	w = 9221120237041090560
	goto r
s:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto t
}
func Fn3124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, a, t, u, v, e, w, x, y, z, A, B, f, C, D, g int32
	var c, E, h, i, F, G, j, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k int64
	var ag, ah, l, n, ai, aj, o int64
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
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if E&4294967167 == 67 {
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
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	e = v + l1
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
	B = m.ExcPending
	if B != 0 {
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
	l = 4691408720339402752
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
	o = 4691408720339402752
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = o
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	C = Fn9093(m, a+16, a)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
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
	Fn10157(m, a+304, a+240, 96720, 6222552)
	b = m.M
	z = m.ExcPending
	if z != 0 {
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
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto k
b:
	J = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	Fn10157(m, a+320, a+144, 96720, 3901704)
	b = m.M
	x = m.ExcPending
	if x != 0 {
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
	y = m.ExcPending
	if y != 0 {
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
	w = Fn10003(m, a+160)
	b = m.M
	if w == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn3196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(775504)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4694910183837532160
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5739504)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5739576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5739648)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn3245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694988661479964672
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(784800)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5694504)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5694576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5694648)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn3295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695282024926150656
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(818944)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 67
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695282162365104128
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5751456)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5751528)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5751600)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(818912)
	goto B
}
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, j, k, l, d, A, n, B, C, f, h, D, c int32
	var o, E, F, G, H, I, J, K, L, N int32
	var e, O, P, p, Q, R, S, T, U, V, W, X, Y, q, Z, aa int64
	var ab, ac, ad, ae, af, ag, r, s, t, u, ah, i, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at int64
	var au, av, g, aw, v, w float64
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
	au = *(*float64)(unsafe.Add(a, uint32(l5)))
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = 3
	Fn9120(m, b+304, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(g)
	d = k + l
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(P)
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694466187298340864
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = av
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = au
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if n != 0 {
		goto h
	}
	B = Fn10115(m, 732112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn9394(m, b+224, b+184, 2486688, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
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
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = W
	Fn8721(m, c+32, c+16)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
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
	aw = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(aw))))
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
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn10157(m, b+272, b+120, 376, 5505504)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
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
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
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
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if q == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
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
	ah = Fn9997(m, g)
	a = m.M
	i = ah
	goto g
n:
	u = 9221120237041090560
	goto o
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto q
}
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, t, f, d, u, g, v, w, x, y, h, z, i, A int32
	var B, C, D, E int32
	var e, j, F, G, H, k, I, J, K, L, N, l, O, P, Q, R int64
	var S, T, n, o, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, p int64
	var q, am, an, ao float64
	_ = B
	r = m.G0
	b = r - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if j == 6 {
		goto d
	}
	q = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = q
	if j != 6 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	Fn9120(m, b+320, 2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = f + base.I32_trunc_sat_f64_u(am)
	an = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if g != 0 {
		goto g
	}
	v = Fn10115(m, 214560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(v)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn9394(m, b+304, b+176, 2191272, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l5))) = N
f:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto c
	}
i:
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Fn10157(m, b+352, b+144, 214544, 2935752)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn10157(m, b+336, b+128, 214584, 2935824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	h = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn10106(m, h, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+i))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(i)
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = Fn10113(m, A+1170, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn3523(m, b+192, b+112, l1, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto j
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
k:
	m.G0 = b + 2416
	return
a:
	return
d:
	q = float64(1)
	goto e
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto h
c:
	Fn10017(m, 42, 96968)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto k
}
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, F, l, G, n, H, I int32
	var J int32
	var c, e, K, L, N, O, g, o, p, P, Q, R, S, T, U, V int64
	var f, W, X, Y, Z, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj int64
	var ak, al, am int64
	var d, q, i, j, r, s, t, an, k, u, v, ao float64
	w = m.G0
	b = w - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+288)) < 131073 {
		goto e
	}
	Fn8678(m, b+288)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = d
	if 1 < uint64(e+-1) {
		goto i
	}
	q = float64(0)
	if base.F64_gt(d, q)|base.F64_lt(d, q) == 0 {
		j = d
		o = e
		goto j
	}
k:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Fn10157(m, b+2336, b+176, 80, 4518312)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = i
	if 1 < uint64(g+-1) {
		goto l
	}
	j = i
	o = g
j:
	r = float64(0)
	if base.F64_gt(j, r)|base.F64_lt(j, r) == 1 {
		goto f
	}
	k = j
	f = o
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	if 1 < uint64(f+-1) {
		goto m
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto c
	}
d:
	m.G0 = b + 2352
	return
a:
	return
f:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn10157(m, l0, b+144, 80, 4518384)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn10157(m, b+2336, b+128, 368, 4518456)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	an = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	k = an
	f = V
	goto b
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	B = Fn10003(m, b+160)
	a = m.M
	if B == 0 {
		k = t
		f = p
		goto b
	}
	goto f
h:
	k = s
	f = 0
	goto b
l:
	if g != 0 {
		t = i
		p = g
		goto g
	}
	s = i
	goto h
i:
	if e == 0 {
		s = d
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	z = Fn10003(m, b+192)
	a = m.M
	if z != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = d
	t = d
	p = e
	goto g
c:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	l = F + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(l)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	ao = *(*float64)(unsafe.Add(a, uint32(l)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn10157(m, b+256, b+96, 587552, 4518528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	n = 80
	Fn10157(m, b+240, b+n, n, 4518600)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn10157(m, b+224, b+64, 368, 4518672)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9876(m, b+2336, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto d
m:
	if f == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	E = Fn10003(m, b+112)
	a = m.M
	if E == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn3555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5688888)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5688960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5689032)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var w, a, x, y, z, A, i, h, B, e, C, D, E, F, G int32
	var d, H, I, j, J, K, f, k, L, l, N, O, P, Q, g, R int64
	var S, T, U, V, W, X, Y, Z, n, o, p, c, q, r, s, aa int64
	var ab, ac, ad, t int64
	var u, v, ae, af, ag float64
	w = m.G0
	a = w - 2560
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(x-(a+496)) < 131073 {
		goto c
	}
	Fn8678(m, a+496)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = I
	Fn3733(m, a+2544, a+224)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if 1 < uint64(j+-1) {
		goto e
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
f:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(l0))) = t
	m.G0 = a + 2560
	return
a:
	return
b:
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	h = i + l1
	B = *(*int32)(unsafe.Add(b, uint32(h)))
	e = i + B
	ae = *(*float64)(unsafe.Add(b, uint32(e)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = ae
	af = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = af
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	k = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = k
	L = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = L
	ag = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = ag
	l = int64(*(*uint8)(unsafe.Add(b, uint32(e)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	N = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	O = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	Fn9876(m, a+448, a+192, a+176, a+160, a+144)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	R = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = U
	Fn9870(m, a+432, a+128, a+112, a+96)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if V&4294967167 != 67 {
		goto g
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = X
d:
	n = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = p
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4692467412597997568
	Fn10143(m, a+400, 3, a+304)
	b = m.M
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	s = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
	Fn9118(m, a+288, a+64, a+48, a+32, a+16)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = ad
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
	J = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = K
	A = Fn10003(m, a+208)
	b = m.M
	if A != 0 {
		goto f
	}
	goto b
g:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	Fn9072(m, a+352, a+80)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var w, a, x, y, z, A, i, h, B, e, C, D, E, F, G int32
	var d, H, I, j, J, K, f, k, L, l, N, O, P, Q, g, R int64
	var S, T, U, V, W, X, Y, Z, n, o, p, c, q, r, s, aa int64
	var ab, ac, ad, t int64
	var u, v, ae, af, ag float64
	w = m.G0
	a = w - 2560
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(x-(a+496)) < 131073 {
		goto c
	}
	Fn8678(m, a+496)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = I
	Fn3733(m, a+2544, a+224)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if 1 < uint64(j+-1) {
		goto e
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
f:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(l0))) = t
	m.G0 = a + 2560
	return
a:
	return
b:
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	h = i + l1
	B = *(*int32)(unsafe.Add(b, uint32(h)))
	e = i + B
	ae = *(*float64)(unsafe.Add(b, uint32(e)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = ae
	af = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = af
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	k = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = k
	L = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = L
	ag = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = ag
	l = int64(*(*uint8)(unsafe.Add(b, uint32(e)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	N = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	O = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	Fn9876(m, a+448, a+192, a+176, a+160, a+144)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	R = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = U
	Fn9870(m, a+432, a+128, a+112, a+96)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if V&4294967167 != 67 {
		goto g
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = X
d:
	n = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = p
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4692467412597997568
	Fn10143(m, a+400, 3, a+304)
	b = m.M
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	s = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
	Fn9118(m, a+288, a+64, a+48, a+32, a+16)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = ad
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
	J = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = K
	A = Fn10003(m, a+208)
	b = m.M
	if A != 0 {
		goto f
	}
	goto b
g:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	Fn9072(m, a+352, a+80)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695299479673241600
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(820976)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 67
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695299823270625280
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5754192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5754264)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5754336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(820936)
	goto B
}
func Fn3994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(804208)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5725824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5725896)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5725968)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn4188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, l, c, d, e, K, f, i, L, n, o, p, N int32
	var q, O, P, Q, R, S, T, r, g, U, h, j, V, s, t, u int32
	var W, X int32
	var v, w, Y, Z, aa, ab, k, ac, ad, ae, af, ag, ah, ai, x, y int64
	var aj, ak, al, am, z, an, ao, ap, A, B, aq, ar, as, at, C int64
	var D, au, av, E, F, G, aw float64
	H = m.G0
	b = H - 2304
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = D
	if w == 7 {
		goto h
	}
	e = l
i:
	if e == 0 {
		f = l
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = K
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[18])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + L
	o = i & 65535
	p = o << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	q = n + p + i&65528 + 8
	k = Y
k:
	au = *(*float64)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if P != 72 {
		goto l
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+208))
	Q = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(av))))
	F = base.F64_convert_i32_u(Q)
m:
	if base.F64_gt(F, float64(0)) != 0 {
		goto d
	}
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2304
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(D)
	goto i
c:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn9162(m, b+2288, b+160, 450136, 3986880)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	q = b + 2288
	k = ab
	goto k
d:
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = G
	r = 0
	if z == 7 {
		goto n
	}
	g = r
o:
	if g == 0 {
		h = r
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = U
p:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + V
	t = j & 65535
	u = t << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = an
	aw = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = aw
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn9901(m, b+2288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	S = Fn10149(m, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 1 {
		goto e
	}
	goto d
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn9872(m, b+2288, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = y
	if x != y {
		goto q
	}
	F = E
	goto m
n:
	g = base.I32_trunc_sat_f64_u(G)
	goto o
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn9162(m, b+2272, b+48, 450064, 3986952)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694862698679107584
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(805448)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5728560)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5728632)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5728704)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int64
	var ae, af, ag, ah, ai, aj, s, t, u, v, ak, j, w, x, al, am int64
	var an, ao, ap, aq, ar, as int64
	var at, au, g, av, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	at = *(*float64)(unsafe.Add(a, uint32(k)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4684526189866385408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9394(m, b+224, b+184, 2482800, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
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
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(av))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+272, b+120, 376, 5496144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn4446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695024533046820864
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(788968)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5702712)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5702784)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5702856)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn4703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, l, j, C, g, D, E, e, h, F, c, n, G int32
	var H, I, J, K, L, N, O int32
	var d, P, o, p, Q, R, S, T, i, U, V, W, X, Y, Z, q int64
	var aa, ab, ac, ad, r, ae, af, ag, ah, ai, aj, ak, al, s, t, u int64
	var am, k, v, w, an, ao int64
	var ap, aq, ar, f, as, x, y float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	j = l + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	ap = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ap
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	g = l + C
	aq = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aq
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1552)))
	ar = *(*float64)(unsafe.Add(a, uint32(g)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn9876(m, b+352, b+232, b+216, b+200, b+184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn9870(m, b+288, b+168, b+152, b+136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = b + 256
	h = b + 120
	F = m.G0
	c = F - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n == 6 {
		goto h
	}
	if n != 33 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	Fn8721(m, c+32, c+16)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(r+-1) {
		goto j
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(as))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+336, 2)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn10157(m, b+320, b+88, 376, 5465400)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn9306(m, b+288, b+72, b+56)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = q + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	t = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(t) {
		goto l
	}
	u = t
m:
	k = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+248)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = b + 2464
	return
j:
	if r == 0 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	J = Fn10003(m, b+104)
	a = m.M
	if J == 0 {
		goto f
	}
	goto e
b:
	k = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
n:
	am = Fn9997(m, f)
	a = m.M
	k = am
	goto g
l:
	u = 9221120237041090560
	goto m
}
func Fn4745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, l, j, C, g, D, E, e, h, F, c, n, G int32
	var H, I, J, K, L, N, O int32
	var d, P, o, p, Q, R, S, T, i, U, V, W, X, Y, Z, q int64
	var aa, ab, ac, ad, r, ae, af, ag, ah, ai, aj, ak, al, s, t, u int64
	var am, k, v, w, an, ao int64
	var ap, aq, ar, f, as, x, y float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	j = l + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	ap = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ap
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	g = l + C
	aq = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aq
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1584)))
	ar = *(*float64)(unsafe.Add(a, uint32(g)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn9876(m, b+352, b+232, b+216, b+200, b+184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn9870(m, b+288, b+168, b+152, b+136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = b + 256
	h = b + 120
	F = m.G0
	c = F - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n == 6 {
		goto h
	}
	if n != 33 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	Fn8721(m, c+32, c+16)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(r+-1) {
		goto j
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(as))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+336, 2)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn10157(m, b+320, b+88, 376, 5465544)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn9306(m, b+288, b+72, b+56)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = q + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	t = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(t) {
		goto l
	}
	u = t
m:
	k = u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+248)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = b + 2464
	return
j:
	if r == 0 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	J = Fn10003(m, b+104)
	a = m.M
	if J == 0 {
		goto f
	}
	goto e
b:
	k = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
n:
	am = Fn9997(m, f)
	a = m.M
	k = am
	goto g
l:
	u = 9221120237041090560
	goto m
}
func Fn4802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695176128212500480
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(806616)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695176196931977216
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5731296)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5731368)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5731440)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn4900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695387234445033472
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(831200)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 67
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695387303164510208
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5768016)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5768088)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5768160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(831176)
	goto B
}
func Fn4953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676845276512649216
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(771632)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5669880)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5669952)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5670024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn5203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695204646795345920
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(809936)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5736768)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5736840)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5736912)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn5253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int64
	var ae, af, ag, ah, ai, aj, s, t, u, v, ak, j, w, x, al, am int64
	var an, ao, ap, aq, ar, as int64
	var at, au, g, av, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	at = *(*float64)(unsafe.Add(a, uint32(k)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694348058517831680
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 726328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9394(m, b+224, b+184, 2483592, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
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
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(av))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+272, b+120, 376, 5496864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn5591(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, o, c, e, H, f, k, I, p, q, r, J, s int32
	var g, K, h, l, L, t, u, v, N, O, w, i, P, j, n, Q int32
	var x, y, z, R, S, T int32
	var d, U, V, W, X, Y, Z, aa, ab, ac, ad, A, B, ae, af, ag int64
	var ah, C, D, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av float64
	E = m.G0
	b = E - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = H
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[22])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + I
	q = k & 65535
	r = q << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	ar = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ar
j:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	s = 0
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto k
	}
	g = s
l:
	if g == 0 {
		h = s
		goto m
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = K
m:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[23])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + L
	u = l & 65535
	v = u << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	at = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = at
n:
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn10157(m, b+192, b+96, 128040, 3081624)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto o
	}
	i = w
p:
	if i == 0 {
		j = w
		goto q
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = P
q:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[24])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + Q
	y = n & 65535
	z = y << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	av = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = av
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn9881(m, b+160, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn5585(m, l0, b, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aq)
	goto h
c:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Fn9162(m, b+144, b+128, 45304, 3081480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(as)
	goto l
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	Fn9162(m, b+144, b+112, 245536, 3081552)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto n
o:
	i = base.I32_trunc_sat_f64_u(au)
	goto p
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn9162(m, b+144, b+80, 264744, 3081696)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, d, r, s, t, u, v, w, x, y, z, A int32
	var B, C int32
	var c, f, D, e, g, E, F, G, h, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, i int64
	var ah, j, ai, k, l, aj float64
	n = m.G0
	a = n - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(o-(a+384)) < 131073 {
		goto d
	}
	Fn8678(m, a+384)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	d = q + l1
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	ah = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	D = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = D
	Fn10157(m, a+256, a+224, 261408, 5170920)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	j = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = j
	if e == 0 {
		goto b
	}
	if e != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(l1)
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	ai = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	E = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	Fn9886(m, a+240, a+208, a+192)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if 1 < uint64(h+-1) {
		goto g
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+240))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto c
	}
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 2432
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	Fn10157(m, a+352, a+160, 3152, 5170992)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	Fn10157(m, a+336, a+144, 139696, 5171064)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	w = Fn10129(m, a+128, 594400, 9)
	b = m.M
	if w != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = R
	x = Fn10129(m, a+112, 595872, 11)
	b = m.M
	if x != 0 {
		goto e
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = T
	y = Fn10129(m, a+96, 598792, 12)
	b = m.M
	if y == 0 {
		goto b
	}
e:
	U = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = U
	aj = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = aj
	V = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	Fn10157(m, a+304, a+80, 594632, 5171136)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Fn10157(m, a+288, a+64, 183536, 5171208)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	Fn10157(m, a+272, a+48, 593888, 5171280)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ag
	Fn9901(m, a+256, a+32, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	if h == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	t = Fn10003(m, a+176)
	b = m.M
	if t != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, j, i, k, l, d, C, D, n, E, F, G int32
	var o, p, g, c, H, I, q, J, K, r, e, L, s, N, O, f int32
	var h, P, Q, R, S, t, T, U, V, W, X, Y, u, Z, aa, ab int64
	var ac, v, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, w, x, am float64
	y = m.G0
	b = y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	B = Fn10129(m, b+112, 630424, 7)
	a = m.M
	if B == 0 {
		goto d
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = 4
	Fn9120(m, b+208, l)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, uint32(b)+208))
	d = i + base.I32_trunc_sat_f64_u(ak)
	C = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(C)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681533044337672192
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aj
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if n != 0 {
		goto e
	}
	E = Fn10115(m, 632888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(E)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn9394(m, b+160, b+96, 2384448, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = b + 208
b:
	ag = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	m.G0 = b + 2272
	return
a:
	return
d:
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn10157(m, b+160, b+64, 183536, 4738632)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	p = 5
	Fn9120(m, b+208, p)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = g + base.I32_trunc_sat_f64_u(x)
	H = 707
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(H)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = w
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if q != 0 {
		goto f
	}
	J = Fn10115(m, 632936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(J)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9394(m, b+160, b+48, 2384520, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	r = 3
	Fn9120(m, b+192, r)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+192))
	e = g + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ac)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693353069214171136
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = x
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = w
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if s != 0 {
		goto h
	}
	N = Fn10115(m, 632992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(N)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9394(m, b+160, b+16, 2384592, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = b + 192
	goto b
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	f = b + 208
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	f = b + 192
	goto b
}
func Fn5971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, f, c, B, e, d, g, C, D, h, i, E, F int32
	var G, j, H, I, J, K, L, N, O, k, P, Q, R int32
	var S, T, U, V float64
	var l, W, n, X, Y, o, p, Z, aa, q, r, ab, s, t, ac, ad int64
	var u, v, ae, af, w, ag, ah, x int64
	y = m.G0
	b = y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	S = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = S
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	Fn10157(m, b+288, b+160, 97528, 4490736)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if e|128 != 195 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = f + base.I32_trunc_sat_f64_u(T)
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	switch g + -6 {
	case 0:
		goto e
	case 1, 2, 3:
		goto a
	case 4:
		goto f
	default:
	}
	if g != 3 {
		goto a
	}
	if e != 195 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	k = N
h:
	if k != 101 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	w = 4687814554267156480
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	P = Fn10130(m, b+144, b+128)
	a = m.M
	if P == 0 {
		goto a
	}
	Fn5938(m, b+176, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn10015(m, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2368
	return
i:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	u = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	K = Fn10130(m, b+64, b+48)
	a = m.M
	if K == 0 {
		goto a
	}
	Fn5937(m, b+272, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
d:
	U = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = U
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn10157(m, b+192, b, 3152, 4490808)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+632)) = V
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
j:
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693150209318846464
	Fn10056(m, l1)
	a = m.M
	goto a
e:
	if e != 195 {
		goto k
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = F
l:
	if j != 115 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	q = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	H = Fn10130(m, b+96, b+80)
	a = m.M
	if H == 0 {
		goto a
	}
	goto d
f:
	if e != 195 {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = C
n:
	i = h & 65535
	if i == 112 {
		goto i
	}
	if i != 105 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	o = 4685546261779054592
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	E = Fn10130(m, b+32, b+16)
	a = m.M
	if E != 0 {
		goto d
	}
	goto a
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = D
	goto n
k:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = G
	goto l
g:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	k = O
	goto h
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, f, d, s, t, u, v, w, g, h, x, y, z int32
	var c, i, A, B, C, j, D, E, F, e, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, k, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, l, n, al, am, o float64
	p = m.G0
	b = p - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	ak = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ak
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	Fn9870(m, b+320, b+256, b+240, b+224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(j+-1) {
		goto f
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
e:
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn8719(m, b+368, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(am, float64(0)) != 0 {
		goto g
	}
	g = 0
	h = Fn10106(m, g, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+h))) = g
	o = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = o
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn9212(m, b+368, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = o
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2464
	return
a:
	return
d:
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	al = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = al
	Fn9120(m, b+352, 2)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn9876(m, b+336, b+192, b+176, b+160, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto b
f:
	if j == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	t = Fn10003(m, b+208)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
i:
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto b
}
func Fn6895(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var c, E, F, G, H, I, J, K, L, N, O, f, P, Q, R, S int64
	var T, U, e, V, W, X, g, d, h, i, j, k, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var l, n, o, p float64
	q = m.G0
	a = q - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(r-(a+448)) < 131073 {
		goto c
	}
	Fn8678(m, a+448)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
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
	E = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = F
d:
	G = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = H
	Fn10157(m, a+384, a+240, 430584, 3735816)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = J
	Fn10157(m, a+368, a+224, 106584, 3735888)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = O
	Fn9881(m, a+336, a+208, a+192)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if 1 < uint64(f+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+336))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
f:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	Fn10157(m, a+352, a+32, 433096, 3735960)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	Fn9881(m, l0, a+16, a)
	b = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = a + 2496
		return
	}
a:
	return
h:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = h
	i = 4691214656537100288
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	k = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	Fn9118(m, a+320, a+112, a+96, a+80, a+64)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Z
	Fn10015(m, a+48)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = S
	Fn10157(m, a+416, a+160, 317016, 3735672)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	Fn10157(m, a+400, a+144, 317016, 3735744)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = V
	if 1 < uint64(e+-1) {
		goto i
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+400))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
b:
	goto h
g:
	if f == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Q
	w = Fn10003(m, a+176)
	b = m.M
	if w == 0 {
		goto f
	}
	goto e
i:
	if e == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = X
	z = Fn10003(m, a+128)
	b = m.M
	if z != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5770680)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5770752)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5770824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn7021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int64
	var ae, af, ag, ah, ai, aj, s, t, u, v, ak, j, w, x, al, am int64
	var an, ao, ap, aq, ar, as int64
	var at, au, g, av, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	at = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694479243998920704
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9394(m, b+224, b+184, 2482080, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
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
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(av))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+272, b+120, 376, 5493912)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn7024(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, d, c, u, v, e, w, x, y, z, j, A, f int32
	var B, k, C, D, E, F int32
	var l, n, G, H, I, o, J, K, L, g, N, O, P, Q, R, S int64
	var p, h, T, U, q, V, W, X, i, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq float64
	r = m.G0
	a = r - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(s-(a+560)) < 131073 {
		goto b
	}
	Fn8678(m, a+560)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	ak = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = ak
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	G = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = G
	Fn10157(m, a+528, a+272, 216864, 5831808)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + v
	H = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = H
	al = *(*float64)(unsafe.Add(b, uint32(e)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = al
	I = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = I
	am = *(*float64)(unsafe.Add(b, uint32(e)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = am
	Fn9120(m, a+480, 2)
	b = m.M
	an = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = an
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = o
	J = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	Fn10157(m, a+448, a+256, 721928, 5831880)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	Fn10157(m, a+432, a+240, 722080, 5831952)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	N = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	Fn9876(m, a+416, a+224, a+208, a+192, a+176)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	j = d + z
	ao = *(*float64)(unsafe.Add(b, uint32(j)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = ao
	p = int64(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	T = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	Fn9881(m, a+384, a+160, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+384))
	U = *(*int64)(unsafe.Add(b, uint32(a)+392))
	Fn9120(m, a+384, 2)
	b = m.M
	aq = *(*float64)(unsafe.Add(b, uint32(a)+384))
	f = d + base.I32_trunc_sat_f64_u(aq)
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(U)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = ap
	B = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(B)
	k = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[35])))
	if k != 0 {
		goto c
	}
	C = Fn10115(m, 838992)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(C)
	q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	V = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	Fn9394(m, a+304, a+128, 2535720, a+112)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	Y = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	aa = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	Fn9876(m, a+368, a+96, a+80, a+64, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = a + 2608
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(k)
	goto d
}
func Fn7171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, y, z, h, i, c int32
	var j, A, B int32
	var k, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, d, Y, Z, aa, ab, ac, f, l, ad, ae int64
	var af int64
	var ag, ah, ai, aj, ak, al, am, e, n, an, g, ao float64
	o = m.G0
	b = o - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(p-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn10157(m, b+2240, b+160, 312776, 3757488)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	Fn10157(m, b+2240, b+144, 182856, 3757560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+2240, b+128, 261248, 3757632)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	Fn10157(m, b+2240, b+112, 437960, 3757704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn10157(m, b+2240, b+96, 437744, 3757776)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn10157(m, b+2240, b+80, 437976, 3757848)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	al = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn10157(m, b+2240, b+64, 438000, 3757920)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = e
	if 1 < uint64(d+-1) {
		goto e
	}
	n = float64(0)
	if base.F64_gt(e, n)|base.F64_lt(e, n) != 1 {
		goto b
	}
	g = e
	f = d
d:
	h = 8
	Fn9120(m, l0, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = i + base.I32_trunc_sat_f64_u(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ah
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aj
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ak
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = al
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = am
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	if j != 0 {
		goto f
	}
	A = Fn10115(m, 438056)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(A)
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+2240, b+16, 2258160, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = b + 2256
	return
a:
	return
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn10157(m, b+2240, b+32, 438016, 3757992)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	an = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	g = an
	f = ac
	goto d
e:
	if d == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	y = Fn10003(m, b+48)
	a = m.M
	if y != 0 {
		g = e
		f = d
		goto d
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto g
}
func Fn7321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, e, f, t, u, v, w, g, x, j, y, z, A int32
	var d, h, k, B, C int32
	var c, l, D, E, F, G, n, H, I, J, i, K, L, N, O, P int64
	var o, Q, R, S, T, U, V, W, p, X, Y, Z, aa, ab, ac, ad int64
	var ae, af int64
	var ag, ah, ai, aj, ak float64
	q = m.G0
	b = q - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	ag = *(*float64)(unsafe.Add(a, uint32(f)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	Fn9870(m, b+432, b+240, b+224, b+208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9120(m, b+400, 2)
	a = m.M
	ah = *(*float64)(unsafe.Add(a, uint32(b)+400))
	G = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ai = *(*float64)(unsafe.Add(a, uint32(f)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	Fn10157(m, b+384, b+192, 436208, 3769296)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn10157(m, b+368, b+176, 438040, 3769368)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn9870(m, b+352, b+160, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	Fn9120(m, b+352, 2)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = e + base.I32_trunc_sat_f64_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aj
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(x)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	if j != 0 {
		goto c
	}
	y = Fn10115(m, 440168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(y)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn9394(m, b+272, b+112, 2259816, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	d = Fn10049(m, A, 72)
	a = m.M
	h = e + d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn10109(m, d, k, b+80)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn10109(m, d, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(d)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn9309(m, b+336, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2496
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(j)
	goto d
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto f
}
func Fn7425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695010926590427136
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(787384)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5699976)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5700048)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5700120)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn7700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5713800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5713872)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5713944)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn7706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int64
	var ae, af, ag, ah, ai, aj, s, t, u, v, ak, j, w, x, al, am int64
	var an, ao, ap, aq, ar, as int64
	var at, au, g, av, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	at = *(*float64)(unsafe.Add(a, uint32(k)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4691881647778299904
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 724168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9394(m, b+224, b+184, 2479632, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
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
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(av))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+272, b+120, 376, 5491320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn7756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5652384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5652456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5652528)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn8005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695068032475594752
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(794032)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 67
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695068307353501696
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5711136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5711208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5711280)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(793992)
	goto B
}
func Fn8013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, k, d, g, E, h, i, F, l, n, o, G, H int32
	var I, p, c, J, K, q, L, N, O, P int32
	var r, Q, R, S, T, j, U, s, t, e, u, v, w, f, x, V int64
	var W, y, z, X, Y, Z, aa, ab, ac, ad, ae, af, A int64
	var ag, ah, ai, aj, ak, al float64
	B = m.G0
	b = B - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto e
	}
	g = k
f:
	if g == 0 {
		h = k
		goto g
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = E
g:
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[40])))
	if int32(uint32(i)>>16) != h {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	l = d + F
	n = i & 65535
	o = n << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	ah = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ah
h:
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	if j == 0 {
		goto d
	}
	if j != 7 {
		goto i
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto d
	}
i:
	s = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	Fn8869(m, b+304, b+160, b+144, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	aj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	Fn8869(m, b+304, b+112, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+304))
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	p = 5
	Fn9120(m, b+320, p)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+320))
	c = d + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(W)
	J = 707
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(V)
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(K)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695886206565613568
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if q != 0 {
		goto j
	}
	L = Fn10115(m, 889312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(L)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn9394(m, b+304, b+64, 2603400, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9901(m, b+304, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		*(*int64)(unsafe.Add(a, uint32(l0))) = A
		m.G0 = b + 2400
		return
	}
a:
	return
e:
	g = base.I32_trunc_sat_f64_u(ag)
	goto f
c:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn9162(m, b+304, b+176, 592120, 6066096)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
d:
	Fn10017(m, 42, 97192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto k
}
func Fn8065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5655192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5655264)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5655336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn8106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, q, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad int64
	var ae, af, ag, ah, ai, aj, s, t, u, v, ak, j, w, x, al, am int64
	var an, ao, ap, aq, ar, as int64
	var at, au, g, av, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2576)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	at = *(*float64)(unsafe.Add(a, uint32(k)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683538553546735616
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9394(m, b+224, b+184, 2482224, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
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
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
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
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(av))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+272, b+120, 376, 5494056)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ak = Fn9997(m, g)
	a = m.M
	j = ak
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto q
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, i, h, c, z, j, A, B, C, D, k, E, F int32
	var G, H, I, J, K int32
	var d, l, L, N, O, n, o, P, Q, R, S, p, T, e, U, V int64
	var W, X, q, f, Y, Z, aa, g, r, s, t, u, ab, ac, ad, ae int64
	var v int64
	var af, ag float64
	w = m.G0
	b = w - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	i = 2
	Fn9120(m, b+384, i)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(b)+384))
	c = h + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if j != 0 {
		goto c
	}
	A = Fn10115(m, 111960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(A)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	Fn9394(m, b+400, b+224, 2100264, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn9304(m, b+400, b+192, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	if base.I32_wrap_i64(p) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	Fn9166(m, b+304, b+144, 6328, b+128, 2691960, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	k = h + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(k)+192)))
	ag = *(*float64)(unsafe.Add(a, uint32(k)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ag
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9881(m, b+368, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn10157(m, b+400, b+80, 6328, 2692032)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	r = 4682431895093379072
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn9870(m, b+352, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9166(m, b+304, b+16, 6328, b, 2692104, 1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2464
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto d
f:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
func Fn8542(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, d, c, u, v, e, w, x, y, z, j, A, f int32
	var B, k, C, D, E, F int32
	var l, n, G, H, I, o, J, K, L, g, N, O, P, Q, R, S int64
	var p, h, T, U, q, V, W, X, i, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq float64
	r = m.G0
	a = r - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(s-(a+560)) < 131073 {
		goto b
	}
	Fn8678(m, a+560)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	ak = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = ak
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	G = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = G
	Fn10157(m, a+528, a+272, 216864, 5832096)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + v
	H = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = H
	al = *(*float64)(unsafe.Add(b, uint32(e)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = al
	I = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = I
	am = *(*float64)(unsafe.Add(b, uint32(e)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = am
	Fn9120(m, a+480, 2)
	b = m.M
	an = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = an
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = o
	J = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	Fn10157(m, a+448, a+256, 721928, 5832168)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	Fn10157(m, a+432, a+240, 722080, 5832240)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	N = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	Fn9876(m, a+416, a+224, a+208, a+192, a+176)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	j = d + z
	ao = *(*float64)(unsafe.Add(b, uint32(j)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = ao
	p = int64(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	T = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	Fn9881(m, a+384, a+160, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+384))
	U = *(*int64)(unsafe.Add(b, uint32(a)+392))
	Fn9120(m, a+384, 2)
	b = m.M
	aq = *(*float64)(unsafe.Add(b, uint32(a)+384))
	f = d + base.I32_trunc_sat_f64_u(aq)
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(U)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = ap
	B = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(B)
	k = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[44])))
	if k != 0 {
		goto c
	}
	C = Fn10115(m, 839016)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(C)
	q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	V = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	Fn9394(m, a+304, a+128, 2535792, a+112)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	Y = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	aa = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	Fn9876(m, a+368, a+96, a+80, a+64, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = a + 2608
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(k)
	goto d
}
func Fn8589(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, d, c, u, v, e, w, x, y, z, j, A, f int32
	var B, k, C, D, E, F int32
	var l, n, G, H, I, o, J, K, L, g, N, O, P, Q, R, S int64
	var p, h, T, U, q, V, W, X, i, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq float64
	r = m.G0
	a = r - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(s-(a+560)) < 131073 {
		goto b
	}
	Fn8678(m, a+560)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	ak = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = ak
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	G = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = G
	Fn10157(m, a+528, a+272, 216864, 5832384)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + v
	H = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = H
	al = *(*float64)(unsafe.Add(b, uint32(e)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = al
	I = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = I
	am = *(*float64)(unsafe.Add(b, uint32(e)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = am
	Fn9120(m, a+480, 2)
	b = m.M
	an = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = an
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = o
	J = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	Fn10157(m, a+448, a+256, 721928, 5832456)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	Fn10157(m, a+432, a+240, 722080, 5832528)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	N = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	Fn9876(m, a+416, a+224, a+208, a+192, a+176)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	j = d + z
	ao = *(*float64)(unsafe.Add(b, uint32(j)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = ao
	p = int64(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	T = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	Fn9881(m, a+384, a+160, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+384))
	U = *(*int64)(unsafe.Add(b, uint32(a)+392))
	Fn9120(m, a+384, 2)
	b = m.M
	aq = *(*float64)(unsafe.Add(b, uint32(a)+384))
	f = d + base.I32_trunc_sat_f64_u(aq)
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(U)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = ap
	B = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(B)
	k = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[47])))
	if k != 0 {
		goto c
	}
	C = Fn10115(m, 839040)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(C)
	q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	V = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	Fn9394(m, a+304, a+128, 2535864, a+112)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	Y = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	aa = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	Fn9876(m, a+368, a+96, a+80, a+64, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = a + 2608
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(k)
	goto d
}
func Fn8633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695269724139814912
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(817512)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5748720)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5748792)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5748864)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn8827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, B, C, c, n, D, E, F, o, G, H, p, I, q, J, K int64
	var L, N, O, P, r, s, Q, R, i, S, T, U, V, W int64
	var X, b, Y, t, j, k, u, f, Z, g, v, e, aa, ab, ac, w int32
	var ad, ae, af, ag, ah, x, l, ai int32
	var aj, h, ak, y, z, A float64
	d = 0
	X = m.G0
	b = X - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn8828(m, b+256, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	aj = *(*float64)(unsafe.Add(a, uint32(b)+256))
	t = base.I32_trunc_sat_f64_u(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(t)
	j = 0
	k = Fn10106(m, j, 4)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	f = u + t
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z == j {
		goto g
	}
	g = j
	h = float64(0)
h:
	if -1 < g {
		e = g
		goto i
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto j
	}
	v = 0
k:
	e = v
i:
	if 2147483646 < uint32(e) {
		goto e
	}
	if base.F64_ne(h, base.F64_convert_i32_u(e)) != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aa) <= uint32(e) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ab) <= uint32(e) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(u+ac+e<<3)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
m:
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	q = p & 4294967295
	if l2 != 2 {
		goto n
	}
	if q != 5 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10120(m, b+256, k, b)
	a = m.M
a:
	x = g + 1
	if x < g {
		goto o
	}
	l = x
p:
	A = base.F64_convert_i32_s(l)
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(A, base.F64_convert_i32_u(ai)) != 0 {
		g = l
		h = A
		goto h
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	m.G0 = b + 272
	return
b:
	return
j:
	v = -1
	goto k
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	goto d
e:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	Fn9290(m, b+208, b+128, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto m
l:
	if c&4398046511104 != 0 {
		w = b + 256
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto d
n:
	if q == 5 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn8789(m, b+192, b+96, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if af != 0 {
		goto q
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto a
	}
q:
	r = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9303(m, b+256, b+64, b+48, -2091850227)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	if 1 < uint64(i+-1) {
		goto r
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto a
	}
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn10120(m, b+256, k, b+16)
	a = m.M
	goto a
r:
	if i == 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	ah = Fn10003(m, b+32)
	a = m.M
	if ah == 0 {
		goto a
	}
	goto f
o:
	l = 2147483647
	goto p
}
func Fn9270(m *base.Module) int32 {
	a := m.M
	var br, bs, b, bt, f, T, bu, bv, bw, bx, by, bz, bA, U, V, W int32
	var h, bB, c, X, Y, g, bC, bD, bE, bF, bG, bH, bI, Z, D, bJ int32
	var bK, B, aa, bL, C, bM, bN, ab, ac, E, ad, ae, af, F, G, ag int32
	var bO, bP, bQ, bR, bS, ah, ai, aj, d, bT, bU, i, ak, bV, bW, bX int32
	var bY, bZ, b0, b1, al, am, e, b2, b3, b4, b5, b6, b7, b8, an, ao int32
	var b9, ca, cb, cc, cd, ce, cf, ap, aq, cg, ar, ch, j, ci, as, H int32
	var cj, at, k, ck, cl, au, av, cm, cn, l, aw, co, cp, cq, cr, cs int32
	var ct, cu, ax, ay, n, cv, cw, cx, cy, cz, cA, cB, az, I, J, cC int32
	var aA, cD, cE, o, cF, aB, K, cG, aC, p, cH, cI, aD, aE, cJ, cK int32
	var cL, aF, aG, aH, aI, cM, aJ, aK, cN, q, aL, L, cO, aM, r, cP int32
	var cQ, aN, aO, cR, aP, cS, cT, s, cU, aQ, N, cV, aR, t, cW, cX int32
	var aS, aT, cY, aU, cZ, c0, u, c1, aV, O, c2, aW, v, c3, c4, aX int32
	var aY, c5, c6, c7, c8, aZ, P, Q, c9, da, a0, a1, a2, a3, db, dc int32
	var dd, R, de, S, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv float64
	var dw, dx, dy, w, a4, a5, dz, dA, dB, dC, dD, dE, x, a6, a7, dF float64
	var y, a8, a9, z, ba, bb, A, bc, bd, dG float64
	var dH, dI, dJ, be, dK, bf, dL, bg, dM, bh, dN, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = br, bv, by, bB, bD, bG, bU, bW, bZ, b3, b6, ca, cd, cg, cm, cn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cp, cs, cw, cz, cD, cJ, cK, cM, cR, cS, cY, cZ, c5, c9, db, dd
	br = 0
	bs = m.G0
	b = bs - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bt = *(*int32)(unsafe.Add(a, _consts[48]))
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	if T <= f {
		h = f
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, _consts[50]))
	if bu <= f {
		U = -1
		goto f
	}
	dg = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(dg, float64(0)) != 0 {
		goto z
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*float64)(unsafe.Add(a, _consts[52]))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(dh)+f<<1)+4)))
	V = bx
A:
	if V != 94 {
		h = f
		goto e
	}
	W = f + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4607182418800017408
	h = W
e:
	if T <= h {
		S = h
		goto g
	}
	bB = 0
	c = *(*int32)(unsafe.Add(a, _consts[53]))
	X = bt & 16
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	g = h
B:
	bC = *(*int32)(unsafe.Add(a, _consts[50]))
	if bC <= g {
		Z = -1
		goto h
	}
	dj = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(dj, float64(0)) != 0 {
		goto C
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = *(*float64)(unsafe.Add(a, _consts[52]))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE+base.I32_trunc_sat_f64_u(dk)+g<<1)+4)))
	D = bF
D:
	if D == 93 {
		goto E
	}
	if D != -1 {
		goto F
	}
	S = g
g:
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = 4676385680652238848
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn9243(m, S, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = U
	goto A
z:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	di = *(*float64)(unsafe.Add(a, _consts[52]))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(di)+f)+4)))
	U = bA
	goto f
G:
	S = R
	goto g
F:
	d = Fn9271(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if d != -2 {
		goto H
	}
	bU = 0
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	ak = *(*int32)(unsafe.Add(a, _consts[50]))
	if ak <= i {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, _consts[50]))
	if bV <= i {
		al = -1
		goto i
	}
	dq = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(dq, float64(0)) != 0 {
		goto I
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = *(*float64)(unsafe.Add(a, _consts[52]))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX+base.I32_trunc_sat_f64_u(dr)+i<<1)+4)))
	am = bY
J:
	if am != 45 {
		goto b
	}
	e = i + 1
	if ak <= e {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[50]))
	if b2 <= e {
		an = -1
		goto j
	}
	dt = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(dt, float64(0)) != 0 {
		goto K
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*float64)(unsafe.Add(a, _consts[52]))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(du)+e<<1)+4)))
	ao = b5
L:
	if ao == 93 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[50]))
	if b9 <= e {
		ap = -1
		goto k
	}
	dw = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(dw, float64(0)) != 0 {
		goto M
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, _consts[52]))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb+base.I32_trunc_sat_f64_u(dx)+e<<1)+4)))
	aq = cc
N:
	if aq == -1 {
		goto b
	}
	if X != 0 {
		goto O
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = e
	ar = b + 160
	ch = m.G0
	j = ch - 16
	m.G0 = j
	ci = *(*int32)(unsafe.Add(a, _consts[53]))
	as = (ci + 1) << 3
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	if as <= H {
		goto P
	}
	if H != 0 {
		goto Q
	}
	w = float64(4096)
R:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto l
	}
	at = base.I32_trunc_sat_f64_s(w)
S:
	k = at
T:
	if k < as {
		k = k << 1
		goto T
	}
	Fn8829(m, j, k)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	a4 = *(*float64)(unsafe.Add(a, uint32(j)))
	a5 = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto m
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[53]))
	au = cl << 3
	if au == ck {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, av+base.I32_trunc_sat_f64_u(a4), av+base.I32_trunc_sat_f64_u(a5), au)
m:
	*(*int64)(unsafe.Add(a, _consts[56])) = dJ
	cm = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = a4
	*(*int32)(unsafe.Add(a, _consts[54])) = k
P:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(ar))) = be
	m.G0 = j + 16
U:
	aZ = 45
	P = aZ
	Q = aZ
n:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[53]))
	dG = *(*float64)(unsafe.Add(a, _consts[55]))
	a0 = da<<3 + base.I32_trunc_sat_f64_u(dG)
	a1 = 2147483647
	if uint32(a0) < uint32(a1) {
		goto V
	}
	a2 = a1
W:
	a3 = Y + a2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(a3))) = P
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = dc + 1
b:
	dd = 0
	R = *(*int32)(unsafe.Add(a, _consts[49]))
	de = *(*int32)(unsafe.Add(a, _consts[50]))
	if R < de {
		g = R
		goto B
	}
	goto G
E:
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = g + 1
	dH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dI
	bK = *(*int32)(unsafe.Add(a, _consts[53]))
	B = Fn9248(m, c, bK-c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	if aa&2 == bJ {
		C = B
		goto o
	}
	if B < 1 {
		C = B
		goto o
	}
	bL = Fn9247(m, c, B, base.B2i32(aa&144 == 0))
	a = m.M
	C = bL
o:
	dm = *(*float64)(unsafe.Add(a, uint32(b+64)))
	if base.F64_ne(dm, float64(0)) != 0 {
		goto X
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	F = C
	G = bM
Y:
	if F != 1 {
		goto d
	}
	do = *(*float64)(unsafe.Add(a, _consts[55]))
	ag = G + base.I32_trunc_sat_f64_u(do) + c<<3
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bO != 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bP < 1114111 {
		goto d
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = c
	bR = Fn8843(m, 3, bQ)
	a = m.M
	aj = bR
Z:
	m.G0 = b + 176
	return aj
h:
	D = Z
	goto D
C:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*float64)(unsafe.Add(a, _consts[52]))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(dl)+g)+4)))
	Z = bI
	goto h
X:
	bN = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn9248(m, c, C)
	a = m.M
	E = Fn9250(m, c, ac, 1114111)
	a = m.M
	ad = E << 3
	if ad == bN {
		goto aa
	}
	dn = *(*float64)(unsafe.Add(a, _consts[55]))
	ae = ab + base.I32_trunc_sat_f64_u(dn)
	af = 3
	base.MemoryCopy(m, ae+c<<(uint(af)%32), ae+(ac+c)<<(uint(af)%32), ad)
aa:
	*(*int32)(unsafe.Add(a, _consts[53])) = E + c
	F = E
	G = ab
	goto Y
d:
	bS = 0
	ah = Fn8843(m, 2, bS)
	a = m.M
	dp = *(*float64)(unsafe.Add(a, _consts[57]))
	ai = G + ah*24 + base.I32_trunc_sat_f64_u(dp)
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = c
	aj = ah
	goto Z
ab:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = 4676402173326655488
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn9243(m, d, b+48)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = 4676396675768516608
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	Fn9243(m, d, b+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = 4676396675768516608
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	Fn9243(m, e, b+16)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if d < 0 {
		goto b
	}
	cn = 0
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	aw = *(*int32)(unsafe.Add(a, _consts[50]))
	if aw <= l {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, _consts[50]))
	if co <= l {
		ax = -1
		goto p
	}
	dz = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(dz, float64(0)) != 0 {
		goto ad
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = *(*float64)(unsafe.Add(a, _consts[52]))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cq+base.I32_trunc_sat_f64_u(dA)+l<<1)+4)))
	ay = cr
ae:
	if ay != 45 {
		goto c
	}
	n = l + 1
	if aw <= n {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, _consts[50]))
	if cv <= n {
		az = -1
		goto q
	}
	dC = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(dC, float64(0)) != 0 {
		goto af
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*float64)(unsafe.Add(a, _consts[52]))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx+base.I32_trunc_sat_f64_u(dD)+n<<1)+4)))
	I = cy
ag:
	if I == -1 {
		goto c
	}
	if I == 93 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = n
	J = Fn9271(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if J != -2 {
		goto ah
	}
	if X != 0 {
		goto ac
	}
	aA = b + 160
	cD = 0
	cE = m.G0
	o = cE - 16
	m.G0 = o
	cF = *(*int32)(unsafe.Add(a, _consts[53]))
	aB = (cF + 1) << 3
	K = *(*int32)(unsafe.Add(a, _consts[54]))
	if aB <= K {
		goto ai
	}
	if K != 0 {
		goto aj
	}
	x = float64(4096)
ak:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aC = base.I32_trunc_sat_f64_s(x)
al:
	p = aC
am:
	if p < aB {
		p = p << 1
		goto am
	}
	Fn8829(m, o, p)
	a = m.M
	dK = *(*int64)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)))
	a7 = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(a7, float64(0)) != 0 {
		goto s
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[53]))
	aD = cI << 3
	if aD == cH {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aE+base.I32_trunc_sat_f64_u(a6), aE+base.I32_trunc_sat_f64_u(a7), aD)
s:
	*(*int64)(unsafe.Add(a, _consts[56])) = dK
	cJ = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = a6
	*(*int32)(unsafe.Add(a, _consts[54])) = p
ai:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(aA))) = bf
	m.G0 = o + 16
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[53]))
	dF = *(*float64)(unsafe.Add(a, _consts[55]))
	aF = cL<<3 + base.I32_trunc_sat_f64_u(dF)
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto an
	}
	aH = aG
ao:
	aI = Y + aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aI))) = d
	cM = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aJ + 1
	aK = b + 160
	cN = m.G0
	q = cN - 16
	m.G0 = q
	aL = (aJ + 2) << 3
	L = *(*int32)(unsafe.Add(a, _consts[54]))
	if aL <= L {
		goto ap
	}
	if L != 0 {
		goto aq
	}
	y = float64(4096)
ar:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aM = base.I32_trunc_sat_f64_s(y)
as:
	r = aM
at:
	if r < aL {
		r = r << 1
		goto at
	}
	Fn8829(m, q, r)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(q)+8))
	a8 = *(*float64)(unsafe.Add(a, uint32(q)))
	a9 = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(a9, float64(0)) != 0 {
		goto u
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[53]))
	aN = cQ << 3
	if aN == cP {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aO+base.I32_trunc_sat_f64_u(a8), aO+base.I32_trunc_sat_f64_u(a9), aN)
u:
	*(*int64)(unsafe.Add(a, _consts[56])) = dL
	cR = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = a8
	*(*int32)(unsafe.Add(a, _consts[54])) = r
ap:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(aK))) = bg
	m.G0 = q + 16
	goto U
a:
	return 0
i:
	am = al
	goto J
I:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = *(*float64)(unsafe.Add(a, _consts[52]))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+base.I32_trunc_sat_f64_u(ds)+i)+4)))
	al = b1
	goto i
j:
	ao = an
	goto L
K:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = *(*float64)(unsafe.Add(a, _consts[52]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+base.I32_trunc_sat_f64_u(dv)+e)+4)))
	an = b8
	goto j
k:
	aq = ap
	goto N
M:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, _consts[52]))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+base.I32_trunc_sat_f64_u(dy)+e)+4)))
	ap = cf
	goto k
l:
	cj = Fn10005(m, w)
	a = m.M
	at = cj
	goto S
Q:
	w = base.F64_convert_i32_s(H)
	goto R
c:
	aU = b + 160
	cZ = 0
	c0 = m.G0
	u = c0 - 16
	m.G0 = u
	c1 = *(*int32)(unsafe.Add(a, _consts[53]))
	aV = (c1 + 1) << 3
	O = *(*int32)(unsafe.Add(a, _consts[54]))
	if aV <= O {
		goto au
	}
	if O != 0 {
		goto av
	}
	A = float64(4096)
aw:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aW = base.I32_trunc_sat_f64_s(A)
ax:
	v = aW
ay:
	if v < aV {
		v = v << 1
		goto ay
	}
	Fn8829(m, u, v)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(u)))
	bd = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(bd, float64(0)) != 0 {
		goto w
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[53]))
	aX = c4 << 3
	if aX == c3 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aY+base.I32_trunc_sat_f64_u(bc), aY+base.I32_trunc_sat_f64_u(bd), aX)
w:
	*(*int64)(unsafe.Add(a, _consts[56])) = dN
	c5 = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = bc
	*(*int32)(unsafe.Add(a, _consts[54])) = v
au:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(aU))) = bi
	m.G0 = u + 16
	P = d
	Q = d
	goto n
p:
	ay = ax
	goto ae
ad:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = *(*float64)(unsafe.Add(a, _consts[52]))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+base.I32_trunc_sat_f64_u(dB)+l)+4)))
	ax = cu
	goto p
q:
	I = az
	goto ag
af:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*float64)(unsafe.Add(a, _consts[52]))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+base.I32_trunc_sat_f64_u(dE)+n)+4)))
	az = cB
	goto q
ah:
	if J < d {
		goto ab
	}
	aP = b + 160
	cS = 0
	cT = m.G0
	s = cT - 16
	m.G0 = s
	cU = *(*int32)(unsafe.Add(a, _consts[53]))
	aQ = (cU + 1) << 3
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	if aQ <= N {
		goto az
	}
	if N != 0 {
		goto aA
	}
	z = float64(4096)
aB:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto x
	}
	aR = base.I32_trunc_sat_f64_s(z)
aC:
	t = aR
aD:
	if t < aQ {
		t = t << 1
		goto aD
	}
	Fn8829(m, s, t)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ba = *(*float64)(unsafe.Add(a, uint32(s)))
	bb = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(bb, float64(0)) != 0 {
		goto y
	}
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[53]))
	aS = cX << 3
	if aS == cW {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aT+base.I32_trunc_sat_f64_u(ba), aT+base.I32_trunc_sat_f64_u(bb), aS)
y:
	*(*int64)(unsafe.Add(a, _consts[56])) = dM
	cY = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = ba
	*(*int32)(unsafe.Add(a, _consts[54])) = t
az:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(aP))) = bh
	m.G0 = s + 16
	P = d
	Q = J
	goto n
r:
	cG = Fn10005(m, x)
	a = m.M
	aC = cG
	goto al
aj:
	x = base.F64_convert_i32_s(K)
	goto ak
an:
	aH = aF
	goto ao
t:
	cO = Fn10005(m, y)
	a = m.M
	aM = cO
	goto as
aq:
	y = base.F64_convert_i32_s(L)
	goto ar
x:
	cV = Fn10005(m, z)
	a = m.M
	aR = cV
	goto aC
aA:
	z = base.F64_convert_i32_s(N)
	goto aB
v:
	c2 = Fn10005(m, A)
	a = m.M
	aW = c2
	goto ax
av:
	A = base.F64_convert_i32_s(O)
	goto aw
V:
	a2 = a0
	goto W
}
