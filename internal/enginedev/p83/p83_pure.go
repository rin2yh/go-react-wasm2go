package p83

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p82"
	"math"
	"unsafe"
)

func Fn93(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, g, c, n, q, r, o, h, E, F, G, H, d int32
	var I, s, i, t, J, K, L, N, u, v, w, p, j, O, P, Q int32
	var f, k, x, R, S, T int32
	var e, U, y, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, z int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, A int64
	var as, l float64
	B = m.G0
	b = B - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(C-(b+288)) < 131073 {
		goto c
	}
	Fn1427(m, b+288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	as = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = as
	l = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	y = base.I64_extend_i32_u(n)
	if n != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = l
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn3806(m, b+224, b+64, 88560, 1689056)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	Fn2464(m, b+208, b+48, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2336
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = l
	if n != 72 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(l))+12))
	if K == 0 {
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn3806(m, b+240, b+176, 88560, 1394072)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn2464(m, b+208, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	o = q * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	E = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if uint32(E) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = h + r
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = 72
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(h)>>4)))) = uint8(G)
	d = h
i:
	I = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	i = s + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	t = d + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, s+t, int32(0), int32(32))
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn3768(m, d, 0, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+d))) = 1
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = base.F64_convert_i32_u(d)
	J = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(J)
	Fn3723(m, l1)
	a = m.M
	goto b
h:
	H = Fn3696(m, r, 72)
	a = m.M
	d = H
	goto i
g:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	v = 72
	w = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	p = u * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	O = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	if uint32(O) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))) = j + w
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(j)>>4)))) = uint8(v)
	f = j
k:
	k = g + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	Fn3768(m, f, x, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(f)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn1774(m, b+208, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
j:
	Q = Fn3696(m, w, v)
	a = m.M
	f = Q
	goto k
}
func Fn95(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, v, d, w, f, x, g, y, z, A, B, C int32
	var D, E int32
	var e, F, h, c, G, H, I, i, J, K, L, j, N, O, k, P int64
	var Q, R, S, T, U, V, l, n, W, X, Y, Z, aa, ab, o int64
	var ac, ad, p, q, ae float64
	r = m.G0
	a = r - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, _consts[5]))
	if uint32(s-(a+416)) < 131073 {
		goto c
	}
	Fn1427(m, a+416)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	u = 0
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	d = v + l1
	F = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = F
	ac = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = ac
	w = *(*int32)(unsafe.Add(b, _consts[14]))
	f = Fn3674(m, u, 6)
	b = m.M
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	g = f + x
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(g))) = w + 233
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(f)
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	G = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = I
	Fn36(m, a+400, a+224, l1, a+208, a+192, a+176)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = ad
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	J = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	Fn2483(m, a+352, a+160, a+144)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(j+-1) {
		goto e
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+352))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
d:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	m.G0 = a + 2464
	return
a:
	return
b:
	ae = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ae
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = k
	P = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = R
	Fn2492(m, a+256, a+112, a+96)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	Fn3806(m, a+320, a+80, 84560, 1401488)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = V
	Fn3806(m, a+304, a+64, 84576, 1401560)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	n = 4685740600459264000
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	W = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ab
	Fn2469(m, a+256, a+48, a+32, a+16, a)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	A = Fn3680(m, a+128)
	b = m.M
	if A != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, g, h, f int32
	var d, F, G, H, I, c, i, J, e, j, K, L, N int32
	var k, O, P, Q, R, S, T, U, V, l, n, W, X, Y, Z, aa int64
	var ab, ac, ad, o, ae, af, p, ag, ah, q, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at int64
	var au, av, r, s float64
	t = m.G0
	b = t - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(u-(b+320)) < 131073 {
		goto c
	}
	Fn1427(m, b+320)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	Fn914(m, b+304, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 0 {
		goto d
	}
	au = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn3806(m, b+288, b+176, 149152, 1411496)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z != 7 {
		goto g
	}
	av = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto b
	}
g:
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	Fn2471(m, b+256, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn1291(m, b+224, l1, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(o+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+224))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
b:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	E = 2
	g = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[7]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if uint32(F) <= uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = d + h
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = 72
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(H)
	c = d
j:
	i = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	e = J + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	j = 0
	Fn3768(m, c, j, b+48)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn3768(m, c, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(c)
	K = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if K == j {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn1559(m, b+192, b+16, 149152, b, 1411856, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
l:
	m.G0 = b + 2368
	return
a:
	return
d:
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	goto f
k:
	Fn3694(m, 42, 85048)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn2471(m, l0, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
h:
	if o == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	C = Fn3680(m, b+96)
	a = m.M
	if C == 0 {
		goto b
	}
	goto e
i:
	I = Fn3696(m, h, 72)
	a = m.M
	c = I
	goto j
}
func Fn230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, k, l, J, K, L, n, o, N, O, p, f, g, d, q int32
	var P, Q, r, R, s, S, t, u, v, T, U, w, V, x, W, h int32
	var X, Y, Z, y, z, i, A, B, aa, j, ab, ac, ad, ae, af int32
	var e, C, c, D, ag, ah, ai, E, F, aj, ak, al, am, G, H, an int64
	var ao, ap int64
	var aq float64
	_, _, _, _, _ = L, O, P, ac, ae
	I = m.G0
	b = I - 2336
	m.G0 = b
	k = -1
	l = 0
h:
	if k == 1 {
		v = l
		goto c
	}
	if 33030144 <= uint32(b+288) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(J-(b+288)) < 131073 {
		goto d
	}
	Fn1427(m, b+288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	if n < N {
		s = o
		goto e
	}
	O = 0
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	if p <= f {
		q = f
		goto i
	}
	g = f
j:
	if g != 0 {
		goto k
	}
	d = 8
l:
	if d < p {
		g = d
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	q = d
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	r = Fn1423(m, Q, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = r
	if r != 0 {
		goto m
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 2336
	return
n:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = af + -1
	goto f
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ad + -1
	goto f
a:
	Z = int32(m.ExcTag)
	ap = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if v != 0 {
		goto o
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	w = Fn3674(m, T, 6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + V
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 345
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	Fn580(m, b+256, b+136, l1, b+120, b+104, b+88, b+72)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if h < 6 {
		goto b
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aq) == 0) != 0 {
		goto b
	}
	if h|128 == 195 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn1765(m, b+240, b+56, b+40)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
r:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = 4684399471151284224
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	Fn1710(m, l0, b+24, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto n
e:
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	t = S + s*164 + -164
	u = b + 156
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto c
m:
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	s = R
	goto e
k:
	d = g << 1
	goto l
s:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	goto r
p:
	y = int32(ap)
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	A = b + 156
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if B == 0 {
		goto g
	}
	if A == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa == A {
		goto t
	}
	j = 0
u:
	if j != 0 {
		goto v
	}
	Fn21(m, i, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k = j
	l = z
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = B
	goto u
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, k, G, H, i, l, I, J, K, L, o, N, p int32
	var q, r, s, O, P, Q, R, t, n, S, T, u, U, V, W, X int64
	var c, Y, Z, aa, ab, ac, e, ad, ae, af, ag, v, f int64
	var ah, w, g, x, ai, aj, d, y, ak, j, z, A, B, C, h float64
	D = m.G0
	b = D - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(E-(b+192)) < 131073 {
		goto d
	}
	Fn1427(m, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if s != r {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto e
	}
	f = r
	h = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2256
	return
c:
	return
e:
	k = base.I32_wrap_i64(s)
	if k != 33 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn1896(m, b+160, b+128)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	G = Fn3786(m, b+112, 26712, 6)
	a = m.M
	if G == 0 {
		f = 7
		h = float64(0)
		goto a
	}
j:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	i = H + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	g = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = g
	n = base.I64_extend_i32_u(l) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = n
	if 1 < uint32((l+-1)&255) {
		goto k
	}
	x = float64(0)
	if base.F64_gt(g, x)|base.F64_lt(g, x) == 1 {
		goto f
	}
	c = n
	d = g
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	if 1 < uint64(c+-1) {
		goto l
	}
	y = float64(0)
	if base.F64_gt(d, y)|base.F64_lt(d, y) != 1 {
		goto b
	}
	e = c
	j = d
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = j
	o = base.I32_wrap_i64(e)
	if o != 33 {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	Fn1896(m, b+144, b+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	N = Fn3786(m, b, 26696, 8)
	a = m.M
	A = base.F64_convert_i32_s(N)
n:
	B = float64(0)
	p = base.F64_ne(A, B)
	if p != 0 {
		goto o
	}
	C = B
p:
	if p != 0 {
		goto q
	}
	v = 7
r:
	f = v
	h = C
	goto a
i:
	t = 7
	w = float64(0)
	if uint32(k&-5) < 3 {
		f = t
		h = w
		goto a
	}
	if k&-129 == 67 {
		f = t
		h = w
		goto a
	}
	goto j
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn3806(m, b+176, b+32, 88568, 1096208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = ac
	j = ak
	goto h
f:
	u = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	ai = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ai
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn2471(m, b+2240, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	c = X
	d = aj
	goto g
k:
	if l&255 == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	I = Fn3680(m, b+96)
	a = m.M
	if I == 0 {
		c = n
		d = g
		goto g
	}
	goto f
l:
	if c == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	K = Fn3680(m, b+48)
	a = m.M
	if K != 0 {
		e = c
		j = d
		goto h
	}
	goto b
m:
	if o == 6 {
		goto s
	}
	z = float64(0)
t:
	A = z
	goto n
s:
	z = float64(1)
	goto t
o:
	C = j
	goto p
q:
	v = e
	goto r
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, I, g, h, i, J, j, k, l, K, L int32
	var N, O, P int32
	var n, o, p, Q, R, S, T, U, q, V, W, r, X, Y, Z, s int64
	var t, aa, ab, ac, ad, u, v, ae, af, w, x, ag, ah, y int64
	var c, z, e, A, d, B, f, C, ai float64
	D = m.G0
	b = D - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(E-(b+336)) < 131073 {
		goto b
	}
	Fn1427(m, b+336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto c
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	p = 4684105626668761088
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Fn1777(m, b+320, b+176, b+160, 639743193)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if S == 1 {
		g = b + 320
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	Fn1523(m, b+256, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = b + 256
d:
	c = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q == 1 {
		j = l2
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn1523(m, b+240, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = b + 240
g:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(l | i)
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Fn1559(m, b+288, b+112, 141608, b+96, 1167704, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q != 1 {
		goto j
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(ai, float64(2.68435456e+08)) != 0 {
		goto k
	}
j:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1559(m, b+288, b+80, 148288, b+64, 1167776, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn1559(m, b+288, b+48, 148312, b+32, 1167848, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	Fn1559(m, b+288, b+16, 148328, b, 1167920, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2384
	return
a:
	return
c:
	Fn3694(m, 42, 85048)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		h = 0
		goto l
	}
	z = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), z)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto m
	}
	A = e
n:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
l:
	i = h
	goto f
m:
	A = base.F64_add(e, z)
	goto n
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto o
	}
	B = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto p
	}
	C = f
q:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
o:
	l = k
	goto i
p:
	C = base.F64_add(f, B)
	goto q
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, Z, q, r, s, aa, t, u, v, w, x, ab, ac int32
	var ad, y, z, A, ae, B, C, D, af, E, F, G int32
	var i, ag, H, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az int64
	var c, I, j, J, K, h, L, k, N, d, O, l, P, e, Q, n float64
	var R, f, S, o, T, g, U, p, V float64
	W = m.G0
	b = W - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(X-(b+208)) < 131073 {
		goto b
	}
	Fn1427(m, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	if H == 1 {
		q = b + 176
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn1523(m, b+144, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = b + 144
c:
	c = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	Fn1523(m, b+128, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = base.F64_neg(K)
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	v = u & s
	d = base.F64_convert_i32_s(v)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) != 0 {
		x = v
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		w = 0
		goto i
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), O)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto j
	}
	P = l
k:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
i:
	x = w
h:
	if x&42 == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
m:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn3806(m, b+160, b+48, 148288, 1593512)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if ap == 1 {
		y = b + 176
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn1523(m, b+144, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = b + 144
n:
	e = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if as == 1 {
		B = b + 160
		goto q
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn1523(m, b+128, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = b + 128
q:
	f = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
s:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av == 1 {
		E = l3
		goto t
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn1523(m, b+112, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = b + 112
t:
	g = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
v:
	if (G|D)&A == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
x:
	m.G0 = b + 2256
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		r = 0
		goto y
	}
	I = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), I)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto z
	}
	J = j
A:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
y:
	s = r
	goto e
z:
	J = base.F64_add(j, I)
	goto A
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		t = 0
		goto B
	}
	L = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), L)), h)
	if base.F64_lt(k, float64(0)) != 0 {
		goto C
	}
	N = k
D:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
B:
	u = t
	goto g
C:
	N = base.F64_add(k, L)
	goto D
j:
	P = base.F64_add(l, O)
	goto k
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn287(m, b+176, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		z = 0
		goto E
	}
	Q = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), Q)), e)
	if base.F64_lt(n, float64(0)) != 0 {
		goto F
	}
	R = n
G:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
E:
	A = z
	goto p
F:
	R = base.F64_add(n, Q)
	goto G
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		C = 0
		goto H
	}
	S = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), S)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto I
	}
	T = o
J:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
H:
	D = C
	goto s
I:
	T = base.F64_add(o, S)
	goto J
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		F = 0
		goto K
	}
	U = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto L
	}
	V = p
M:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
K:
	G = F
	goto v
L:
	V = base.F64_add(p, U)
	goto M
w:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto x
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, l, n, o, j, h, D, E, F, G, d, H, p int32
	var I, q, J, e, K, L, N, O, r, P, Q, R, S, T, s, U int32
	var t, V, W int32
	var i, u, f, X, Y, v, Z, aa, w, c, ab, ac, ad, x int64
	var ae, g, y, af, ag, k, z float64
	A = m.G0
	b = A - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(B-(b+272)) < 131073 {
		goto d
	}
	Fn1427(m, b+272)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	j = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(D) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = h + o
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = 37
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(h)>>4)))) = uint8(F)
	d = h
g:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H+d))) = l1
	p = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	q = I + d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(p)
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+d)+4)) = 1
	e = l + d
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ae
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto h
	}
	Fn3723(m, d)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn311(m, b+2320, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	if 1 < uint64(f+-1) {
		goto i
	}
	y = float64(0)
	if base.F64_gt(g, y)|base.F64_lt(g, y) == 1 {
		goto b
	}
	k = g
j:
	z = float64(0)
	if base.F64_gt(k, z)|base.F64_lt(k, z) == 1 {
		goto e
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2336
	return
a:
	return
f:
	G = Fn3696(m, o, 37)
	a = m.M
	d = G
	goto g
e:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	s = Fn3674(m, S, 6)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + U
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 903
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(s)
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn488(m, b+2320, V, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	R = Fn3680(m, b+128)
	a = m.M
	if R == 0 {
		goto c
	}
	goto e
b:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	r = l + O
	af = *(*float64)(unsafe.Add(a, uint32(r)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = af
	v = int64(*(*uint8)(unsafe.Add(a, uint32(r)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	Fn3806(m, b+240, b+112, 85768, 1227536)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+240))
	k = base.F64_convert_i32_u(base.B2i32(Q == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto j
i:
	if f == 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	N = Fn3680(m, b+144)
	a = m.M
	if N == 0 {
		goto k
	}
	goto b
	goto b
}
func Fn335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q, r, s, t, u, d int32
	var c, v, w, x, y, z, A, B, C, D, E, F, G, H, I, f int64
	var J, K, L, N, O, P, Q, R, g, S, T, U, V, W, X int64
	var h, i, Y, Z, aa, ab float64
	j = m.G0
	b = j - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(k-(b+240)) < 131073 {
		goto c
	}
	Fn1427(m, b+240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn3806(m, b+224, b+144, 172240, 1281896)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if e != 33 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn1896(m, b+176, b+128)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	o = Fn3786(m, b+112, 26696, 8)
	a = m.M
	i = base.F64_convert_i32_s(o)
e:
	if base.F64_eq(i, float64(0)) != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn3806(m, b+192, b+96, 172240, 1281968)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn2475(m, b+208, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn3806(m, b+160, b+48, 96928, 1282040)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	if f != 1 {
		goto f
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_eq(Y, float64(9)) != 0 {
		goto g
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn3806(m, b+160, b+32, 96928, 1282112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if N != 1 {
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ne(Z, float64(11)) != 0 {
		goto b
	}
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
h:
	m.G0 = b + 2288
	return
a:
	return
d:
	if e == 6 {
		goto i
	}
	h = float64(0)
j:
	i = h
	goto e
i:
	h = float64(1)
	goto j
b:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	Fn3806(m, b+160, b+16, 96928, 1282184)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	if g != 1 {
		goto k
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(aa, float64(9)) != 0 {
		d = l1
		goto l
	}
k:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn3806(m, b+160, b, 156784, 1282256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	d = b + 192
l:
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ab
	goto h
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z int32
	var c, A, B, d, C, D, E, F, G, H, I, J, e, K, L, N int64
	var O, P, Q, R, S, T, U, f, V, W, X, Y, Z, aa, ab, ac int64
	var g int64
	var ad, ae, af float64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(i-(b+224)) < 131073 {
		goto b
	}
	Fn1427(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn3806(m, b+192, b+176, 97600, 1275200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		goto f
	}
	if d != 7 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto c
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn3806(m, b+208, b+160, 97600, 1275272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn1559(m, b+192, b+144, 97600, b+128, 1275344, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn3806(m, b+192, b+112, 100488, 1275416)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if e == 0 {
		goto h
	}
	if e != 7 {
		goto d
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto d
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn3806(m, b+192, b+96, 100488, 1275488)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	if q == 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1559(m, b+192, b+80, 100488, b+64, 1275560, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn3806(m, b+192, b+48, 121968, 1275632)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if f == 0 {
		goto j
	}
	if f != 7 {
		goto e
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto e
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn3806(m, b+192, b+32, 121968, 1275704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	if u == 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1559(m, b+192, b+16, 121968, b, 1275776, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2272
	return
a:
	return
k:
	Fn3694(m, 42, 85048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3694(m, 42, 85048)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3694(m, 42, 85048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z int32
	var c, A, B, d, C, D, E, F, G, H, I, J, e, K, L, N int64
	var O, P, Q, R, S, T, U, f, V, W, X, Y, Z, aa, ab, ac int64
	var g int64
	var ad, ae, af float64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(i-(b+224)) < 131073 {
		goto b
	}
	Fn1427(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn3806(m, b+192, b+176, 97600, 1276712)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		goto f
	}
	if d != 7 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto c
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn3806(m, b+208, b+160, 97600, 1276784)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn1559(m, b+192, b+144, 97600, b+128, 1276856, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn3806(m, b+192, b+112, 100488, 1276928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if e == 0 {
		goto h
	}
	if e != 7 {
		goto d
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto d
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn3806(m, b+192, b+96, 100488, 1277000)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	if q == 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1559(m, b+192, b+80, 100488, b+64, 1277072, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn3806(m, b+192, b+48, 99432, 1277144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if f == 0 {
		goto j
	}
	if f != 7 {
		goto e
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto e
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn3806(m, b+192, b+32, 99432, 1277216)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	if u == 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1559(m, b+192, b+16, 99432, b, 1277288, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2272
	return
a:
	return
k:
	Fn3694(m, 42, 85048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3694(m, 42, 85048)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3694(m, 42, 85048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, k, G, H, i, l, I, J, K, L, o, N, p int32
	var q, r, s, O, P, Q, R, t, n, S, T, u, U, V, W, X int64
	var c, Y, Z, aa, ab, ac, e, ad, ae, af, ag, v, f int64
	var ah, w, g, x, ai, aj, d, y, ak, j, z, A, B, C, h float64
	D = m.G0
	b = D - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(E-(b+192)) < 131073 {
		goto d
	}
	Fn1427(m, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if s != r {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto e
	}
	f = r
	h = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2256
	return
c:
	return
e:
	k = base.I32_wrap_i64(s)
	if k != 33 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn1896(m, b+160, b+128)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	G = Fn3786(m, b+112, 26712, 6)
	a = m.M
	if G == 0 {
		f = 7
		h = float64(0)
		goto a
	}
j:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	i = H + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i)+240)))
	g = *(*float64)(unsafe.Add(a, uint32(i)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = g
	n = base.I64_extend_i32_u(l) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = n
	if 1 < uint32((l+-1)&255) {
		goto k
	}
	x = float64(0)
	if base.F64_gt(g, x)|base.F64_lt(g, x) == 1 {
		goto f
	}
	c = n
	d = g
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	if 1 < uint64(c+-1) {
		goto l
	}
	y = float64(0)
	if base.F64_gt(d, y)|base.F64_lt(d, y) != 1 {
		goto b
	}
	e = c
	j = d
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = j
	o = base.I32_wrap_i64(e)
	if o != 33 {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	Fn1896(m, b+144, b+16)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	N = Fn3786(m, b, 26696, 8)
	a = m.M
	A = base.F64_convert_i32_s(N)
n:
	B = float64(0)
	p = base.F64_ne(A, B)
	if p != 0 {
		goto o
	}
	C = B
p:
	if p != 0 {
		goto q
	}
	v = 7
r:
	f = v
	h = C
	goto a
i:
	t = 7
	w = float64(0)
	if uint32(k&-5) < 3 {
		f = t
		h = w
		goto a
	}
	if k&-129 == 67 {
		f = t
		h = w
		goto a
	}
	goto j
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn3806(m, b+176, b+32, 88568, 1380392)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = ac
	j = ak
	goto h
f:
	u = int64(*(*uint8)(unsafe.Add(a, uint32(i)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	ai = *(*float64)(unsafe.Add(a, uint32(i)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ai
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn2471(m, b+2240, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	c = X
	d = aj
	goto g
k:
	if l&255 == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	I = Fn3680(m, b+96)
	a = m.M
	if I == 0 {
		c = n
		d = g
		goto g
	}
	goto f
l:
	if c == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	K = Fn3680(m, b+48)
	a = m.M
	if K != 0 {
		e = c
		j = d
		goto h
	}
	goto b
m:
	if o == 6 {
		goto s
	}
	z = float64(0)
t:
	A = z
	goto n
s:
	z = float64(1)
	goto t
o:
	C = j
	goto p
q:
	v = e
	goto r
}
func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, z, A, d, B, C int32
	var c, D, E, e, F, G, H, I, J, K, L, N, f, g, O, P int64
	var Q, R, S, T, U, h, i, j, V, W, X, Y, k, l, Z, aa int64
	var n int64
	var o, p, ab float64
	q = m.G0
	a = q - 4416
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[5]))
	if uint32(r-(a+272)) < 131073 {
		goto c
	}
	Fn1427(m, a+272)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = E
	Fn448(m, a+2368, a, a+192)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if 1 < uint64(e+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
h:
	m.G0 = a + 4416
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	I = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	Fn3806(m, a+256, a+160, 84560, 1196072)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	Fn3806(m, a+240, a+144, 84576, 1196144)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = N
	Fn447(m, a+224, a+128)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = 4684593534953586688
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	O = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	Fn2469(m, a+2368, a+112, a+96, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ab = *(*float64)(unsafe.Add(b, uint32(l2)))
	if 33030144 <= uint32(a+2368) {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, _consts[5]))
	if uint32(z-(a+2368)) < 131073 {
		goto f
	}
	Fn1427(m, a+2368)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = h
	d = base.I32_wrap_i64(U)
	if d < 6 {
		goto b
	}
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = i
	j = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = j
	V = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	Fn1765(m, a+2352, a+48, a+32)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn1710(m, l0, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
g:
	if e == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	u = Fn3680(m, a+176)
	b = m.M
	if u == 0 {
		goto e
	}
	goto d
b:
	X = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = Y
	goto i
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, i, j, B, C, D, k, l, E, F, n, e, f, d, o int32
	var G, H, p, I, q, J, r, s, t, K, u, L, N, O, P, Q int32
	var R, S, T, U, V, v, w, g, x, y, W, h, X int32
	var c, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, z int64
	var aC float64
	_, _, _, _, _ = D, F, G, P, R
	A = m.G0
	b = A - 2384
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		t = j
		goto b
	}
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn1427(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	if k < E {
		q = l
		goto d
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if n <= e {
		o = e
		goto h
	}
	f = e
i:
	if f != 0 {
		goto j
	}
	d = 8
k:
	if d < n {
		f = d
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	o = d
h:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	p = Fn1423(m, H, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = p
	if p != 0 {
		goto l
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2384
	return
e:
	goto m
a:
	V = int32(m.ExcTag)
	aB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if V == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	if t != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	aC = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aC
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn3806(m, b+288, b+136, 147208, 1280168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn3806(m, b+272, b+120, 86568, 1280240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn488(m, b+240, l1, b+104, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = Q + -1
	goto e
d:
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	r = J + q*164 + -164
	s = b + 220
	if s == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
l:
	I = *(*int32)(unsafe.Add(a, _consts[19]))
	q = I
	goto d
j:
	d = f << 1
	goto k
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = S + -1
	ar = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn3806(m, b+320, b+200, 5712, 1280312)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Fn1376(m, b+224, l1, b+184, b+168, b+152)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
n:
	v = int32(aB)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 220
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto f
	}
	if x == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W == x {
		goto r
	}
	h = 0
s:
	if h != 0 {
		goto t
	}
	Fn21(m, g, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = h
	j = w
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = y
	goto s
}
func Fn542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, r, s, t, u, v, w, x, h, i, e, j int32
	var y, z, d int32
	var c, f, A, B, C, D, E, F, G, H, I, J, K, L, k, N int64
	var O, P, l, Q, n, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab float64
	o = m.G0
	b = o - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(p-(b+224)) < 131073 {
		goto c
	}
	Fn1427(m, b+224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f == c {
		d = l1
		goto b
	}
	if base.I32_wrap_i64(f) == 2 {
		d = l1
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != g) == g {
		d = l1
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3806(m, l0, b+128, 149256, 1174472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 2 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(X) == 1 {
		goto e
	}
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn3806(m, b+208, b+112, 141392, 1174544)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn3806(m, b+192, b+96, 149264, 1174616)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn1556(m, b+160, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(Y, float64(0)) != 0 {
		d = l1
		goto b
	}
e:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn3806(m, b+160, b+48, 120400, 1174688)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Z = *(*float64)(unsafe.Add(a, uint32(b)+208))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn3806(m, b+160, b+32, 135264, 1174760)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	aa = *(*float64)(unsafe.Add(a, uint32(b)+192))
	h = 2
	Fn1511(m, b+176, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = i + base.I32_trunc_sat_f64_u(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aa
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j != 0 {
		goto f
	}
	y = Fn3774(m, 149280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(y)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn2020(m, b+160, b+16, 1064960, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = b + 176
b:
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2272
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	d = b + 176
	goto b
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, e, u, v, w, x, y, z, A int32
	var d, B, C, D, E, F, G, f, H, I, J, K, L, N, O, c int64
	var g, h, i, P, Q, R, S, j, k, T, U, V, W, l int64
	var n, o float64
	p = m.G0
	b = p - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(q-(b+336)) < 131073 {
		goto b
	}
	Fn1427(m, b+336)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn3806(m, b+320, b+176, 99032, 1288088)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l3))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn3806(m, b+272, b+160, 151440, 1288160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	e = base.I32_wrap_i64(f)
	if e != 33 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn1896(m, b+256, b+144)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	u = Fn3786(m, b+128, 26696, 8)
	a = m.M
	o = base.F64_convert_i32_s(u)
d:
	if base.F64_eq(o, float64(0)) != 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn3806(m, b+288, b+80, 151440, 1288232)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	g = 4683157572767711232
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	h = 4685169679046541312
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	i = 4685169953924448256
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn3633(m, b+272, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
h:
	m.G0 = b + 2384
	return
a:
	return
c:
	if e == 6 {
		goto i
	}
	n = float64(0)
j:
	o = n
	goto d
i:
	n = float64(1)
	goto j
k:
	Fn3694(m, 42, 85048)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x == 0 {
		goto k
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 4685169679046541312
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn1559(m, b+304, b+112, 122544, b+96, 1288304, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto h
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, D, d, e, f int32
	var c, j, k, E, F, G, H, I, l, n, J, K, L, N, O, P int64
	var o, p, Q, R, S, T, U, V, q, g, W, X, Y, Z, aa, ab int64
	var ac, ad int64
	var ae, af, ag, ah, r, ai, aj, h, i, ak float64
	s = m.G0
	b = s - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(t-(b+320)) < 131073 {
		goto b
	}
	Fn1427(m, b+320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
	j = 4684005021354819584
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn1878(m, b+256, b+192, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ae, float64(0)) != 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn3806(m, b+256, b+32, 138680, 1146248)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	af = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = I
	i = af
c:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0) != 0 {
		f = d
		goto g
	}
d:
	f = b
g:
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
h:
	m.G0 = b + 2368
	return
a:
	return
e:
	l = 4684005571110633472
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	Fn1878(m, b+256, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ag, float64(0)) != 0 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn3806(m, b+288, b+64, 138696, 1146320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn1523(m, b+256, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = 1
	i = base.F64_neg(ah)
	goto c
i:
	o = 4684006120866447360
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn1878(m, b+256, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = float64(0)
	ai = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ai, r) != 0 {
		h = r
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn3806(m, b+272, b+96, 138712, 1146392)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn1523(m, b+256, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = base.F64_neg(aj)
j:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	g = q
	i = h
	goto c
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto h
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, k, c, e, C, D, l, E, F, n, G, o, H int32
	var I, J, p, K, f, g, h int32
	var d, L, N, q, O, P, Q, R, S, T, U, V, W, X, r, s int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var i, t, ak, u, al, am, v, w, x, y, j, an float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(A-(b+272)) < 131073 {
		goto c
	}
	Fn1427(m, b+272)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto f
	}
	t = float64(0)
	if base.F64_gt(i, t)|base.F64_lt(i, t) != 1 {
		goto b
	}
	j = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = j
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	an = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(an) != 0) != 0 {
		h = f
		goto h
	}
e:
	h = b
h:
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
i:
	m.G0 = b + 2352
	return
a:
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + D
	ak = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	Fn3806(m, b+224, b+128, 95312, 1125512)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn2475(m, b+208, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(n) & 255
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if T == 1 {
		o = b + 208
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn1523(m, b+176, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = b + 176
j:
	al = *(*float64)(unsafe.Add(a, uint32(o)))
	if n&255 == 1 {
		v = u
		goto k
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn1523(m, b+160, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+160))
	v = am
k:
	w = *(*float64)(unsafe.Add(a, uint32(c)+248))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	x = base.F64_sub(al, v)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = w
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = s
	if r != s {
		goto l
	}
	p = base.F64_lt(x, w)
m:
	if p != 0 {
		goto n
	}
	y = float64(1)
o:
	j = y
	goto d
f:
	if e&255 == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	C = Fn3680(m, b+144)
	a = m.M
	if C == 0 {
		goto b
	}
	j = float64(1)
	goto d
l:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	I = Fn3800(m, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = base.B2i32(I == -1)
	goto m
n:
	y = float64(0)
	goto o
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto i
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var U, b, V, W, v, w, x, l, g, X, Y, Z, aa, d, ab, h int32
	var y, z, ac, A, ad, B, n, ae, af, C, ag, e, ah, o, p, q int32
	var D, E, r, i, ai, aj, ak, al, f, am, F, j, G, H, an, I int32
	var J, ao, K, ap, L, aq, N, ar, as, at, s, t, u int32
	var O, P, Q, R, S, au, av, aw, ax, ay, az, aA, aB, T, c, k int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV float64
	U = m.G0
	b = U - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(V-(b+320)) < 131073 {
		goto b
	}
	Fn1427(m, b+320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	l = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if uint32(X) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = g + x
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = 37
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(g)>>4)))) = uint8(Z)
	d = g
h:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab+d))) = l1
	h = d + 32
	y = 0
i:
	z = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ac + h
	*(*uint8)(unsafe.Add(a, uint32(A+-16))) = uint8(z)
	P = 0
	*(*int64)(unsafe.Add(a, uint32(A+-24))) = P
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ad + h
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(B+-8))) = P
	n = y + 2
	if 2 != n {
		h = h + 32
		y = n
		goto i
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	C = af + d + n<<4
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(ae)
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag+d)+4)) = 3
	e = v + d
	aR = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aR
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto j
	}
	Fn3723(m, d)
	a = m.M
j:
	aS = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aS
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto k
	}
	Fn3723(m, d)
	a = m.M
k:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if S == 0 {
		goto l
	}
	if S != 7 {
		goto d
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aT) != 0 {
		goto d
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto e
	}
	if p&2147483519 == 67 {
		goto e
	}
	aU = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aU) != 0) != 0 {
		q = o
		goto n
	}
e:
	q = b
n:
	ay = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
a:
	m.G0 = b + 2368
	return
c:
	return
g:
	aa = Fn3696(m, x, 37)
	a = m.M
	d = aa
	goto h
d:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[7]))))
	r = D * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(ai) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = i + E
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = 72
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(i)>>4)))) = uint8(ak)
	f = i
p:
	am = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	j = F + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	G = f + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, F+G, int32(0), int32(32))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(v+f))) = H
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn3674(m, H, 6)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + ao
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(K))) = I + 40
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(J)
	ap = 0
	L = Fn3674(m, ap, 6)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + aq
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = I + 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(L)
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	aH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn280(m, b+192, b+176, ar, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto q
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	s = b + 48
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto f
	}
	if t&2147483519 == 67 {
		goto f
	}
	aV = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aV) != 0) != 0 {
		u = s
		goto r
	}
f:
	u = b + 32
r:
	aN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto a
m:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto a
o:
	al = Fn3696(m, E, 72)
	a = m.M
	f = al
	goto p
q:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto a
}
func Fn804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, g, h, p int32
	var c, q, r, s, t, u, d, i, v, w, j, x, y, z, e int64
	var k, A, f float64
	l = m.G0
	b = l - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(n-(b+176)) < 131073 {
		goto c
	}
	Fn1427(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(q)
	switch g {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	h = 0
	p = Fn3786(m, b+80, h, h)
	a = m.M
	if p == h {
		goto i
	}
	f = float64(97528)
	e = 195
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2224
	return
f:
	return
g:
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto d
	}
	f = float64(97512)
	e = 195
	goto b
h:
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto d
	}
	f = float64(97496)
	e = 195
	goto b
i:
	switch g {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 33:
		goto p
	case 67:
		goto e
	default:
	}
	if g == 195 {
		goto e
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4673071752606121984
a:
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	i = 4681440685360939008
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1709(m, b+144, b+48, b+32)
	a = m.M
	j = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn1709(m, b+112, b+16, b)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	A = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = A
	e = z
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4658498825491578880
	goto a
p:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn1896(m, b+160, b+64)
	a = m.M
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4680518744861048832
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4673067354559610880
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4647925921678884864
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4680517645349421056
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4641803840935428096
	goto a
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, w int32
	var c, x, y, d, z, A, B, C, D, E, F, G, H, e, f, I int64
	var J, K, L, g, h, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, i int64
	var j, k float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(n-(b+320)) < 131073 {
		goto c
	}
	Fn1427(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	Fn3806(m, b+304, b+192, 156784, 1272680)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	if 1 < uint64(d+-1) {
		goto e
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn3806(m, b+224, b+160, 148928, 1272752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn3806(m, b+272, b+144, 162664, 1272824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	t = Fn3786(m, b+128, 121968, 5)
	a = m.M
	if t == 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn3806(m, b+240, b+112, 170760, 1272896)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = 4685108106395385856
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn2464(m, b+256, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn2469(m, b+224, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2368
		return
	}
a:
	return
b:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	goto d
e:
	if d == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	q = Fn3680(m, b+176)
	a = m.M
	if q != 0 {
		goto d
	}
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	goto g
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, D, d, j, k, h, e, E, F, G, H, c, I, l int32
	var J, n, K, i, L, N, o, O, p, f, P, q, Q, R, S, T int32
	var U, r, V, W int32
	var g, s, t, X, Y, u, Z, aa, ab, v, w, ac, ad, ae, af, x int64
	var ag, ah, y, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, z, A, au float64
	B = m.G0
	b = B - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(C-(b+256)) < 131073 {
		goto c
	}
	Fn1427(m, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[7]))))
	h = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(E) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = e + k
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = 37
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(G)
	c = e
f:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I+c))) = l1
	l = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	n = J + c + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(l)
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(K+c)+4)) = 1
	i = d + c
	ar = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = ar
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto g
	}
	Fn3723(m, c)
	a = m.M
g:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	o = Fn3674(m, L, 6)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + O
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1396
	t = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(o)
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn1511(m, b+224, 2)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = d + base.I32_trunc_sat_f64_u(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = as
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(P)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if q != 0 {
		goto h
	}
	Q = Fn3774(m, 205808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(Q)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn2020(m, b+176, b+144, 1080152, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn1778(m, b+176, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(x+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto b
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
k:
	m.G0 = b + 2304
	return
a:
	return
e:
	H = Fn3696(m, k, 37)
	a = m.M
	c = H
	goto f
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto i
b:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	r = d + U
	y = int64(*(*uint8)(unsafe.Add(a, uint32(r)+256)))
	au = *(*float64)(unsafe.Add(a, uint32(r)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn3806(m, b+208, b+48, 92976, 1471328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn2464(m, l0, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto k
j:
	if x == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	T = Fn3680(m, b+64)
	a = m.M
	if T == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, o, c, d, J, g, j, K, p, q, r, s, L int32
	var t, u, e, N, h, k, O, v, w, x, P, Q, y, f, R, i int32
	var l, S, z, A, B, T, U, V, W int32
	var n, X, C, Y, Z, aa, ab, D, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, E int64
	var an, ao, F float64
	G = m.G0
	b = G - 2192
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(H-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(n) == 0 {
		goto g
	}
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X == 7 {
		goto h
	}
	d = o
i:
	if d == 0 {
		g = o
		goto j
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = J
j:
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[30])))
	if int32(uint32(j)>>16) != g {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + K
	q = j & 65535
	r = 3
	s = q << (uint(r) % 32)
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(p+s+j&65528)+8)) = ao
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(r) {
		goto d
	}
	Fn3723(m, d)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = D
	t = 0
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = base.I32_trunc_sat_f64_u(F)
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == D {
		goto k
	}
	e = t
l:
	if e == 0 {
		h = t
		goto m
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = N
m:
	if h == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[31])))
	if int32(uint32(k)>>16) != h {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + O
	w = k & 65535
	x = w << 3
	*(*int64)(unsafe.Add(a, uint32(v+x+k&65528)+8)) = 0
	P = 7
	*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))) = uint8(P)
	Fn3723(m, e)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = F
	y = 0
	if n == 7 {
		goto o
	}
	f = y
p:
	if f == 0 {
		i = y
		goto q
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	i = R
q:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[32])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + S
	A = l & 65535
	B = A << 3
	*(*int64)(unsafe.Add(a, uint32(z+B+l&65528)+8)) = 0
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))) = uint8(T)
	Fn3723(m, f)
	a = m.M
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto s
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
t:
	m.G0 = b + 2192
	return
a:
	return
g:
	Fn3694(m, 42, 85048)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = base.I32_trunc_sat_f64_u(an)
	goto i
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn1559(m, b+2176, b+80, 172672, b+64, 1306520, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
k:
	e = u
	goto l
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn1559(m, b+2176, b+48, 149208, b+32, 1306592, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
o:
	f = u
	goto p
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn1559(m, b+2176, b+16, 149336, b, 1306664, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto r
s:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto t
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, p, c, d, F, e, j, G, q, r, s, H int32
	var t, f, I, g, k, J, u, v, w, K, L, N, l, n, o int32
	var h, x, y, O, P, Q, R, S, T, U, V, W, X, z, A, i int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao float64
	B = m.G0
	b = B - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(C-(b+256)) < 131073 {
		goto b
	}
	Fn1427(m, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	x = 4686003108860395520
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	Fn1978(m, b+240, b+128, -1907177079)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto f
	}
	d = p
g:
	if d == 0 {
		e = p
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + G
	r = j & 65535
	s = r << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	al = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
i:
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	t = 0
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto j
	}
	f = t
k:
	if f == 0 {
		g = t
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + J
	v = k & 65535
	w = v << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	an = *(*float64)(unsafe.Add(a, uint32(u+w+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = an
m:
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn2469(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto n
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	l = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto e
	}
	if n&2147483519 == 67 {
		goto e
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0) != 0 {
		o = l
		goto o
	}
e:
	o = b
o:
	ag = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
p:
	m.G0 = b + 2304
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ak)
	goto g
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn1554(m, b+160, b+112, 174504, 1427984)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(am)
	goto k
d:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn1554(m, b+160, b+96, 174520, 1428056)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
n:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto p
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, c, g, w, x, y, z, A, B, C, f, e int32
	var D int32
	var h, i, j, k, l float64
	var E, F, G, H, n, I, J, o, p, q, K, L, N, O, r, d int64
	s = m.G0
	b = s - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(t-(b+128)) < 131073 {
		goto d
	}
	Fn1427(m, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	c = v + l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	h = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto f
	}
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto e
	}
b:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(f)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = d
	e = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = -4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = d
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = d
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2192
	return
a:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn3806(m, b+2176, b+64, 149152, 1518776)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l2))) = j
	if base.I32_wrap_i64(n) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto g
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn3806(m, b+112, b+48, 158256, 1518848)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = o
	k = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = k
	switch base.I32_wrap_i64(o) {
	case 0:
		goto h
	default:
	case 7:
		goto i
	}
j:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn1559(m, b+112, b+32, 88760, b+16, 1518920, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
k:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn3806(m, b+112, b, 5336, 1518992)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l2))) = l
	if base.I32_wrap_i64(r) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto c
	}
g:
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = 0
	goto b
f:
	if g&255 == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	w = Fn3680(m, b+80)
	a = m.M
	if w == 0 {
		goto b
	}
	goto e
i:
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto k
	}
	goto j
h:
	Fn3694(m, 42, 85048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, k, l, H, I, J, K, L, n, o, N, O, p, f, g int32
	var c, q, P, Q, r, R, s, S, t, u, v, T, U, w, V, W int32
	var X, x, y, h, z, A, Y, i, Z, aa, ab, j, ac, ad int32
	var B, ae, af, ag, ah, ai, aj, d, ak, al, e, C, am, an, ao, ap int64
	var aq, D, ar, as, at int64
	var au, av, aw, E, F float64
	_, _, _, _, _ = L, O, P, aa, ac
	G = m.G0
	b = G - 2336
	m.G0 = b
	k = -1
	l = 0
h:
	if k == 1 {
		v = l
		goto c
	}
	if 33030144 <= uint32(b+288) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(H-(b+288)) < 131073 {
		goto d
	}
	Fn1427(m, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn3806(m, b+224, b+136, 189040, 1400840)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	au = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = au
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn3806(m, b+208, b+120, 3152, 1400912)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l2))) = av
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = o
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	if n < N {
		s = o
		goto e
	}
	O = 0
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	if p <= f {
		q = f
		goto i
	}
	g = f
j:
	if g != 0 {
		goto k
	}
	c = 8
l:
	if c < p {
		g = c
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = c
	q = c
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	r = Fn1423(m, Q, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = r
	if r != 0 {
		goto m
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 2336
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ad + -1
	goto f
n:
	j = base.B2i32(W == 0)
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ab + -1
	goto f
a:
	X = int32(m.ExcTag)
	at = int64(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if v != 0 {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn2475(m, b+256, b+104, b+88)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	w = U + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	aw = *(*float64)(unsafe.Add(a, uint32(w)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn2469(m, b+176, b+72, b+56, b+40, b+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(D+-1) {
		goto r
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+176))
	F = float64(0)
	j = base.F64_gt(E, F) | base.F64_lt(E, F) ^ 1
	goto b
e:
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	t = S + s*164 + -164
	u = b + 156
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto c
m:
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	s = R
	goto e
k:
	c = g << 1
	goto l
s:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.B2i32(D == 0) != 0 {
		j = 1
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	W = Fn3680(m, b+8)
	a = m.M
	goto n
p:
	x = int32(at)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 156
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A == 0 {
		goto g
	}
	if z == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == z {
		goto t
	}
	i = 0
u:
	if i != 0 {
		goto v
	}
	Fn21(m, h, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k = i
	l = y
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = A
	goto u
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, j, c, d, E, e, h, F, k, l, n, G, H int32
	var o, f, I, g, i, J, p, q, r, K, L, N int32
	var O, P, Q, R float64
	var S, T, U, V, s, t, u, v, W, X, Y, Z, aa, ab, ac, ad int64
	var w, x, y, z, ae, af, ag, ah, ai, aj, A int64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(C-(b+224)) < 131073 {
		goto b
	}
	Fn1427(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[53])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + F
	l = h & 65535
	n = l << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	P = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = P
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = 4685000079377956864
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn2469(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[54])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + J
	q = i & 65535
	r = q << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	R = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	y = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn2469(m, b+192, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
n:
	m.G0 = b + 2272
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(O)
	goto f
c:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	Fn1554(m, b+192, b+144, 135304, 1494584)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(Q)
	goto j
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn1554(m, b+192, b+64, 135304, 1494656)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
m:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto n
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, H, i, j, k, I, l, n, o, J, K int32
	var L, N, O int32
	var e, p, q, P, Q, R, S, T, U, V, W, r, X, Y, Z, aa int64
	var ab, f, ac, s, t, ad, ae, af, ag, u int64
	var c, v, g, w, d, x, h, y, z, A, B, ah float64
	C = m.G0
	b = C - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(D-(b+288)) < 131073 {
		goto c
	}
	Fn1427(m, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto d
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = 4685293099226759168
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn1777(m, b+272, b+144, b+128, 1191326280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if R == 1 {
		i = b + 272
		goto e
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn1523(m, b+192, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = b + 192
e:
	c = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U == 1 {
		l = l3
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn1523(m, b+176, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = b + 176
h:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(o & k)
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn1559(m, b+224, b+80, 176168, b+64, 1320776, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	z = float64(0)
	A = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(A, z) != 0 {
		goto k
	}
	B = z
l:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = B
	if base.F64_ne(A, float64(0)) != 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn3806(m, b+256, b+48, 176192, 1320848)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ac
	if f == 0 {
		goto b
	}
	if f != 7 {
		goto m
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto b
	}
m:
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1559(m, b+224, b+32, 176192, b+16, 1320920, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1002(m, b+224, l1, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2336
	return
a:
	return
d:
	Fn3694(m, 42, 85048)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		j = 0
		goto n
	}
	v = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto o
	}
	w = g
p:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
n:
	k = j
	goto g
o:
	w = base.F64_add(g, v)
	goto p
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto q
	}
	x = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	y = h
s:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
q:
	o = n
	goto j
r:
	y = base.F64_add(h, x)
	goto s
k:
	B = float64(1)
	goto l
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, e, f, w, x, y, z, A, B int32
	var C int32
	var g, h, D, E, F, G, c, H, I, J, K, i, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, j int64
	var k, l, d, n, o, ab float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(q-(b+208)) < 131073 {
		goto c
	}
	Fn1427(m, b+208)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(h+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto d
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1559(m, b+2256, b+16, 149608, b, 1181456, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2272
	return
b:
	return
g:
	Fn3694(m, 42, 85048)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	Fn3806(m, b+2256, b+144, 150808, 1181168)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	if 1 < uint64(c+-1) {
		goto i
	}
	n = float64(0)
	if base.F64_gt(d, n)|base.F64_lt(d, n) != 1 {
		goto a
	}
j:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn3806(m, b+176, b+112, 150824, 1181240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	o = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if c != 1 {
		goto k
	}
	if i != 1 {
		goto a
	}
	if base.F64_ne(d, o) != 0 {
		goto a
	}
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn3806(m, b+2256, b+64, 96928, 1181312)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if S != 1 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.F64_ne(ab, float64(3)) != 0 {
		goto a
	}
	if base.I32_wrap_i64(c) == 0 {
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1559(m, b+2256, b+48, 150840, b+32, 1181384, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto h
f:
	if h == 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	s = Fn3680(m, b+160)
	a = m.M
	if s == 0 {
		goto a
	}
	goto d
i:
	if c == 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	u = Fn3680(m, b+128)
	a = m.M
	if u == 0 {
		goto a
	}
	goto j
k:
	e = base.I32_wrap_i64(i)
	f = base.I32_wrap_i64(c)
	if f&-129 != 67 {
		goto m
	}
	if e&-129 == 67 {
		goto n
	}
m:
	if f != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(o) {
		goto a
	}
	goto e
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	w = Fn3787(m, b+96, b+80)
	a = m.M
	if w == 0 {
		goto a
	}
	goto e
l:
	Fn3694(m, 42, 85048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, i, f, e, u, j, v, w, d, g, k, x, y int32
	var z, A int32
	var c, l, B, C, D, E, F, n, o, G, H, I, J, K, L, N int64
	var O, p, P int64
	var Q, q, h, R, S, T, U float64
	r = m.G0
	b = r - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(s-(b+192)) < 131073 {
		goto c
	}
	Fn1427(m, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	i = 5
	Fn1511(m, b+160, i)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = f + base.I32_trunc_sat_f64_u(Q)
	u = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = 117901063
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = c
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	if j != 0 {
		goto d
	}
	v = Fn3774(m, 187608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(v)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn2020(m, b+96, b+80, 1072016, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	d = f + l1
	h = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))))
	n = base.I64_extend_i32_u(g)
	if g != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1559(m, b+96, b+48, 5336, b+32, 1394360, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+96))
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = T
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto b
	}
	Fn3723(m, l1)
	a = m.M
b:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	U = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2240
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto e
i:
	Fn3694(m, 42, 85048)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3694(m, 42, 85048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	if g == 0 {
		goto i
	}
	goto h
g:
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = R
	o = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = uint8(o)
	S = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = S
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(k) & 255
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto k
	}
	Fn3723(m, l1)
	a = m.M
k:
	if k&255 == 0 {
		goto j
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1559(m, b+96, b+16, 149152, b, 1394288, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1410(m *base.Module, l0 float64) float64 {
	B := m.M
	var A, i, e, p, j, c int32
	var q, r, g, h, s, a, k, t, d, u, v, w, f, x, l, y float64
	var n, z, b float64
	var o int64
	A = m.G0
	i = A - 16
	m.G0 = i
	if base.F64_eq(l0, l0) != 0 {
		goto d
	}
	b = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = i + 16
	return b
d:
	q = float64(-1)
	if base.F64_eq(l0, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		b = q
		goto a
	}
	o = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(o)>>32)) & 2147483647
	if 1078159481 < uint32(e) {
		goto e
	}
	if uint32(e) <= 1071001154 {
		goto f
	}
	if 1072734898 <= uint32(e) {
		goto b
	}
	if o <= -1 {
		goto g
	}
	g = base.F64_add(l0, float64(-0.6931471803691238))
	j = 1
	h = float64(1.9082149292705877e-10)
c:
	s = base.F64_sub(g, h)
	a = s
	c = j
	k = base.F64_sub(base.F64_sub(g, s), h)
h:
	t = base.F64_mul(a, float64(0.5))
	d = base.F64_mul(a, t)
	u = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	v = base.F64_sub(float64(3), base.F64_mul(t, u))
	w = base.F64_mul(d, base.F64_div(base.F64_sub(u, v), base.F64_sub(float64(6), base.F64_mul(a, v))))
	if c != 0 {
		goto i
	}
	b = base.F64_sub(a, base.F64_sub(base.F64_mul(a, w), d))
	goto a
j:
	if uint32(e) <= 1048575 {
		goto k
	}
	b = l0
	goto a
g:
	g = base.F64_add(l0, float64(0.6931471803691238))
	j = -1
	h = float64(-1.9082149292705877e-10)
	goto c
b:
	p = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	r = base.F64_convert_i32_s(p)
	g = base.F64_add(l0, base.F64_mul(r, float64(-0.6931471803691238)))
	j = p
	h = base.F64_mul(r, float64(1.9082149292705877e-10))
	goto c
f:
	if uint32(e) < 1016070144 {
		goto j
	}
	a = l0
	c = 0
	k = float64(0)
	goto h
e:
	if !(uint32(e) <= 2146435072) {
		b = l0
		goto a
	}
	if o < 0 {
		b = q
		goto a
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto b
	}
	b = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
k:
	*(*float32)(unsafe.Add(B, uint32(i)+12)) = base.F32_demote_f64(l0)
	b = l0
	goto a
i:
	f = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(w, k)), k), d)
	switch c + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	l = base.F64_reinterpret_i64(base.I64_extend_i32_u(c+1023) << 52)
	if 56 < uint32(c) {
		goto n
	}
	y = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-c) << 52)
	if 19 < uint32(c) {
		goto o
	}
	b = base.F64_mul(base.F64_add(base.F64_sub(float64(1), y), base.F64_sub(a, f)), l)
	goto a
p:
	b = base.F64_mul(base.F64_sub(f, base.F64_add(a, float64(0.5))), float64(-2))
	goto a
m:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto p
	}
	x = base.F64_sub(a, f)
	b = base.F64_add(base.F64_add(x, x), float64(1))
	goto a
l:
	b = base.F64_add(base.F64_mul(base.F64_sub(a, f), float64(0.5)), float64(-0.5))
	goto a
n:
	n = base.F64_add(base.F64_sub(a, f), float64(1))
	if c == 1024 {
		goto q
	}
	z = base.F64_mul(n, l)
r:
	b = base.F64_add(z, float64(-1))
	goto a
o:
	b = base.F64_mul(base.F64_add(base.F64_sub(a, base.F64_add(f, y)), float64(1)), l)
	goto a
q:
	z = base.F64_mul(base.F64_add(n, n), float64(8.98846567431158e+307))
	goto r
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, c, u, d, e, v, w, x, y, z, A, f, B int32
	var g, C, D, E, F, h, i, G, H, I, J, K, L, N, O, j int64
	var P, Q, R, S, T, U, V, W, k int64
	var X, l, n, o, p, q, Y, Z float64
	r = m.G0
	b = r - 4288
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(s-(b+192)) < 131073 {
		goto e
	}
	Fn1427(m, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if g != 7 {
		goto g
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto a
	}
g:
	c = base.I32_wrap_i64(g)
	if c != 33 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	Fn1896(m, b+176, b+144)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	u = Fn3786(m, b+128, 26712, 6)
	a = m.M
	l = base.F64_convert_i32_s(u)
i:
	if base.F64_eq(l, float64(0)) != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, _consts[56]))
	o = *(*float64)(unsafe.Add(a, _consts[57]))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i != 1 {
		goto j
	}
	if h != 1 {
		goto c
	}
	if base.F64_eq(n, o) != 0 {
		goto a
	}
c:
	K = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn2483(m, b+160, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(j+-1) {
		goto k
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+160))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto a
	}
d:
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn3806(m, b+2240, b+32, 81216, 1050768)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if 33030144 <= uint32(b+2240) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(z-(b+2240)) < 131073 {
		goto f
	}
	Fn1427(m, b+2240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
f:
	f = base.I32_trunc_sat_f64_u(Y) << 4
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))) = 6
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = Z
l:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 4288
	return
b:
	return
a:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn1429(m, b+2240, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto l
h:
	l = base.F64_convert_i32_u(base.B2i32(2 < uint32(c&-5)) & base.B2i32(c&-129 != 67))
	goto i
j:
	d = base.I32_wrap_i64(h)
	e = base.I32_wrap_i64(i)
	if e&-129 != 67 {
		goto m
	}
	if d&-129 == 67 {
		goto n
	}
m:
	if e != d {
		goto c
	}
	if base.I32_trunc_sat_f64_u(n) != base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	goto a
n:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	v = Fn3787(m, b+112, b+96)
	a = m.M
	if v != 0 {
		goto a
	}
	goto c
k:
	if j == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	x = Fn3680(m, b+48)
	a = m.M
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, g, h, c, w, x, i, y, z int32
	var A, B int32
	var d, C, D, E, F, j, G, H, I, J, K, L, N, e, O, P int64
	var Q, f, k, R, S, T, U, V, W, X, Y, Z, aa, ab, l int64
	var n, o, ac, ad, ae float64
	p = m.G0
	b = p - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(q-(b+256)) < 131073 {
		goto c
	}
	Fn1427(m, b+256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	Fn1779(m, b+240, b+144, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(j+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+240))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	e = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	if e == 0 {
		goto g
	}
	if e != 7 {
		goto e
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto e
	}
g:
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g = 4
	Fn1511(m, b+192, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = h + base.I32_trunc_sat_f64_u(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(w)
	x = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(x)
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	if i != 0 {
		goto h
	}
	y = Fn3774(m, 81888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(y)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn2020(m, b+160, b+64, 1050408, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
e:
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1778(m, b+160, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2304
		return
	}
a:
	return
j:
	Fn3694(m, 42, 81080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if u == 0 {
		goto j
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn1559(m, b+224, b+96, 3152, b+80, 1051128, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	if j == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	t = Fn3680(m, b+112)
	a = m.M
	if t == 0 {
		goto b
	}
	goto d
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto i
}
func Fn1479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, I, J, K, n, o, j, g, L, N, O, P, e int32
	var Q, p, h, q, R, f, k, S, c, r, T, s, l, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae int32
	var i, af, ag, t, ah, ai, aj, ak, al, u, d, v, w, x, y, am int64
	var an, ao, ap, aq, ar, as, at, z, A, B, au, av, aw int64
	var C, ax, ay, D, E float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(G-(b+304)) < 131073 {
		goto d
	}
	Fn1427(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	af = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	Fn3806(m, b+288, b+176, 82192, 1051920)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(L) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = g + o
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = 72
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(g)>>4)))) = uint8(O)
	e = g
g:
	Q = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	h = p + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	q = e + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(K+e))) = 0
	C = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = C
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn1678(m, b+224, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	f = b + 208
	k = b + 128
	S = m.G0
	c = S - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if r == 6 {
		goto h
	}
	if r != 33 {
		goto i
	}
	T = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(k)))
	l = s + base.I32_trunc_sat_f64_u(ax)
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U == T {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if V != 0 {
		goto k
	}
j:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
b:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	Fn1891(m, f, c)
	a = m.M
e:
	m.G0 = c + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(y+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+208))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto c
	}
m:
	Fn1511(m, b+272, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn3806(m, b+256, b+96, 376, 1051992)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn1786(m, b+224, b+80, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn3639(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
f:
	P = Fn3696(m, o, 72)
	a = m.M
	e = P
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(ay))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[65]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Z)>>4) & 1)
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
k:
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(s+W)))
	if d == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn3675(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	Fn3694(m, 42, 82208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if y == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	aa = Fn3680(m, b+112)
	a = m.M
	if aa != 0 {
		goto m
	}
	goto c
	goto c
}
func Fn1507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ad, w, ae, af, ag, ah, ai, aj, ak, al, x, n, y, z, am int64
	var an, A, ao, ap, aq, ar, as, B, at, au, av, aw, C, o, D, ax int64
	var ay, az, j, E, aA, aB, aC, aD, aE, aF, F, p, G, aG int64
	var aH, b, k, H, aI, aJ, aK, e, aL, I, J, q, K, L, aM, c int32
	var h, aN, aO, N, aP, O, r, P, l, s, aQ, d, i, aR, aS, aT int32
	var aU int32
	var aV, t, Q, R, S, T, U, V, f, W, aW, aX, u, X, Y, Z float64
	var aa, ab, ac, g, aY float64
	_ = aS
	v = 0
	aH = m.G0
	b = aH - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	k = base.I32_wrap_i64(w)
	if 4294967283 < uint32(k+-92) {
		goto a
	}
	H = k + -11
	if 27 < uint32(H) {
		goto i
	}
	if int32(1)<<(uint(H)%32)&134217731 != 0 {
		goto a
	}
i:
	switch k + -67 {
	case 0, 5:
		goto a
	case 1, 2, 3, 4:
		goto j
	default:
	}
	if k == 195 {
		goto a
	}
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn1759(m, b+224, b+160, b+144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aJ != 6 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	Fn2475(m, b+208, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	e = base.I32_wrap_i64(n)
	if e&-129 == 67 {
		goto c
	}
	if e < 6 {
		goto c
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aV) == 0) != 0 {
		goto c
	}
	y = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn1777(m, b+208, b+96, b+80, 1083501751)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	if base.B2i32(uint32(e+-92) < 4294967284)&(base.B2i32(e != 72)&base.B2i32(e != 38)&base.B2i32(uint32(e+-13) < 4294967294)) != 0 {
		goto l
	}
	if A&4294967295 != 6 {
		goto a
	}
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	I = b + 208
	J = 16
	q = b + J
	K = 1
	L = 0
	B = 0
	aM = m.G0
	c = aM - 96
	m.G0 = c
	h = Fn3765(m, L, 6)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = au
	Fn3771(m, h, L, c+48)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	Fn3771(m, h, K, c+32)
	a = m.M
	C = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	Fn3771(m, h, 2, c+J)
	a = m.M
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch aN + -53 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		f = float64(0)
	}
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	N = base.I32_trunc_sat_f64_s(f)
p:
	if N&1 != 0 {
		goto q
	}
	W = base.F64_convert_i32_s(K)
r:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = W
	D = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	Fn3771(m, h, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(h)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aW = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
g:
	m.G0 = b + 256
	return
c:
	Fn3694(m, 42, 5304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3694(m, 42, 5200)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint32(aP+-11) {
		goto s
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn1914(m, b+208, b+32, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aX = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aX))
	goto g
b:
	return
m:
	if base.I32_trunc_sat_f64_u(t) == 75264 {
		goto t
	}
	U = float64(0)
u:
	if o == 6 {
		goto v
	}
	V = float64(0)
w:
	f = V
	goto d
o:
	if base.I32_trunc_sat_f64_u(t) == 75368 {
		goto x
	}
	S = float64(0)
y:
	if o == 6 {
		goto z
	}
	T = float64(0)
A:
	f = T
	goto d
n:
	if base.I32_trunc_sat_f64_u(t) == 75352 {
		goto B
	}
	Q = float64(0)
C:
	if o == 6 {
		goto D
	}
	R = float64(0)
E:
	f = R
	goto d
B:
	Q = float64(1)
	goto C
D:
	R = Q
	goto E
x:
	S = float64(1)
	goto y
z:
	T = S
	goto A
t:
	U = float64(1)
	goto u
v:
	V = U
	goto w
f:
	aO = Fn3683(m, f)
	a = m.M
	N = aO
	goto p
q:
	W = float64(4)
	goto r
s:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	O = b + 208
	r = b + 64
	P = 48
	l = b + P
	s = 0
	aQ = m.G0
	d = aQ - 96
	m.G0 = d
	i = Fn3765(m, s, 6)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aD
	Fn3771(m, i, s, d+P)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	Fn3771(m, i, 1, d+32)
	a = m.M
	F = 2
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F
	Fn3771(m, i, 2, d+16)
	a = m.M
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l)+8)))
	u = *(*float64)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	switch aR + -53 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		g = float64(0)
	}
e:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto h
	}
I:
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = base.F64_convert_i32_s(s)
	G = 1
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	Fn3771(m, i, 3, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(i)
	m.G0 = d + 96
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aY = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aY))
	goto g
F:
	if base.I32_trunc_sat_f64_u(u) == 75264 {
		goto J
	}
	ab = float64(0)
K:
	if p == 6 {
		goto L
	}
	ac = float64(0)
M:
	g = ac
	goto e
H:
	if base.I32_trunc_sat_f64_u(u) == 75368 {
		goto N
	}
	Z = float64(0)
O:
	if p == 6 {
		goto P
	}
	aa = float64(0)
Q:
	g = aa
	goto e
G:
	if base.I32_trunc_sat_f64_u(u) == 75352 {
		goto R
	}
	X = float64(0)
S:
	if p == 6 {
		goto T
	}
	Y = float64(0)
U:
	g = Y
	goto e
R:
	X = float64(1)
	goto S
T:
	Y = X
	goto U
N:
	Z = float64(1)
	goto O
P:
	aa = Z
	goto Q
J:
	ab = float64(1)
	goto K
L:
	ac = ab
	goto M
h:
	aS = Fn3683(m, g)
	a = m.M
	goto I
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Y + 1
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
	*(*int32)(unsafe.Add(a, _consts[69])) = 1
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
	ah = Fn1552(m, b, B+C)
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
	O = *(*int32)(unsafe.Add(a, _consts[70]))
	if O == ao {
		f = e
		goto a
	}
	P = int32(uint32(d) >> 4)
	if uint32(d) < uint32(O) {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, _consts[71]))
	Q = int32(uint32(d) >> 5)
	R = ap + Q&134217472 + Q&224
	aN = *(*int64)(unsafe.Add(a, uint32(R)))
	aO = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aN&(int64(1)<<(uint(base.I64_extend_i32_u(P))%64))&(aO^-1) == 0 {
		goto s
	}
r:
	aq = *(*int32)(unsafe.Add(a, _consts[72]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(d)>>9)))) = uint8(ar)
s:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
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
	au = *(*int32)(unsafe.Add(a, _consts[73]))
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
	z = Fn1789(m, y, b+48, l2, q)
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
		af = Fn1552(m, b+32, A)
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
	Fn1533(m, b+64, b+16)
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
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>4)))) = uint8(at)
	goto c
u:
	if d&8191 != 0 {
		goto c
	}
	goto g
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[74]))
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
func Fn1544(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, n, f, E, g, o, c, p, q, r, F, G, s, t, u int64
	var H, I, v, J, K, w, L int64
	var N, b, h, x, i, e, O, P, Q, y, R, S, T, z, U, j int32
	var V, W, k, X, Y int32
	var Z, aa, A, B, C, D float64
	d = 0
	N = m.G0
	b = N - 208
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
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	h = base.I32_trunc_sat_f64_u(Z)
	x = 2
	Fn3771(m, h, x, b+96)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = i + h
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < uint32(x) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(P) < 2 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+Q)+8))
	if uint64(f) < 18444492273895866368 {
		goto a
	}
	if f&4398046511104 == 0 {
		goto f
	}
	y = b + 128
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+128))
	A = aa
	g = E
g:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	if base.I32_wrap_i64(g) != 6 {
		goto a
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
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn2475(m, b+128, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	j = base.I32_wrap_i64(s)
	if j&-129 == 67 {
		goto d
	}
	if j < 6 {
		goto d
	}
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(B) == 0) != 0 {
		goto d
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1777(m, b+176, b+48, b+32, 931225541)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(v+-1) {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+176))
	D = float64(0)
	k = base.F64_gt(C, D) | base.F64_lt(C, D)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(k)
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn3771(m, h, 2, b)
	a = m.M
	m.G0 = b + 208
	return
d:
	Fn3694(m, 42, 5472)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn3694(m, 42, 5400)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	g = int64(uint64(f)>>43) & 255
	goto g
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+T)))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		z = b + 128
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
j:
	if base.B2i32(v == 0) != 0 {
		k = 0
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	W = Fn3680(m, b+16)
	a = m.M
	k = W
	goto e
}
func Fn1570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, b, p, e, g, P, Q, t, R, h, S, T, u, v, w int32
	var q, i, U, V, W, X, j, Y, x, k, y, Z, r, z, aa, A int32
	var B, s, l, ab, ac, ad, ae, f, af, C, n, D, ag int32
	var o, E, c, F, ah, ai, G, d, H, aj, ak, I, J, al, am, an int64
	var ao, ap, aq, ar, as, at, K, L, au, av, aw, ax int64
	var ay, az float64
	N = 0
	o = 0
	O = m.G0
	b = O - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = p + base.I32_trunc_sat_f64_u(ay)
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == N {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P != 0 {
		goto f
	}
e:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	h = g
a:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	if uint32(h) < 4 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(S) {
		goto h
	}
g:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
b:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	v = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	q = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	U = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(U) <= uint32(i) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = i + w
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
	j = i
j:
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	k = x + j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	y = j + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(j)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	Fn3639(m, b+224, b+112, b+96, b+80, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if r&-129 == 67 {
		goto d
	}
	if r < 6 {
		goto d
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+224))
	z = 0
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(az) == z) == z {
		goto k
	}
d:
	Fn3694(m, 42, 58448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(p+Q)))
	if c == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
		h = g
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
		h = g
		goto a
	}
	if c&4398046511104 != 0 {
		t = b + 176
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		R = *(*int32)(unsafe.Add(a, uint32(e)))
		h = R
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = g
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(p+T)+24))
	if d == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		u = b + 176
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
i:
	X = Fn3696(m, w, 72)
	a = m.M
	j = X
	goto j
c:
	return
k:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[7]))))
	s = A * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(ab) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = l + B
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = 72
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(l)>>4)))) = uint8(ad)
	f = l
m:
	af = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	n = C + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	D = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, C+D, int32(0), int32(32))
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn3771(m, f, 0, b+48)
	a = m.M
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	au = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn1777(m, b+192, b+32, b+16, 1083501751)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn3771(m, f, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = b + 240
	return
l:
	ae = Fn3696(m, B, 72)
	a = m.M
	f = ae
	goto m
}
func Fn1649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, O, P, f, Q, R, aQ, g, k, aR, aS, aT, w, aU int32
	var S, x, p, aV, aW, T, aX, aY, aZ, a0, U, V, y, q, a1, a2 int32
	var a3, W, a4, h, l, a5, a6, a7, z, a8, X, A, r, a9, ba, Y int32
	var bb, bc, bd, be, s, Z, aa, ab, B, ac, bf, ad, ae, C, af, ag int32
	var ah, ai, bg, t, i, bh, c, aj, bi, D, ak, al, E, am, an, bj int32
	var bk, bl, d, bm int32
	var bn, bo, bp, bq, br, ao, bs, bt, bu, ap, F, bv, bw, aq, ar, G int64
	var as, H, at, au, u, av, aw, ax, bx, by, bz, ay, I, bA, bB, az int64
	var aA, J, aB, K, aC, aD, v, aE, aF, aG, bC, aH, bD, bE, bF, bG int64
	var bH, L, bI, aI, n, bJ, bK, bL, aJ, bM, bN int64
	var bO, N, j, e, aK, aL, aM, o, aN, bP float64
	_, _, _, _, _, _, _ = aS, aX, a0, a6, bb, be, bi
	aO = m.G0
	b = aO - 176
	m.G0 = b
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn&4294967167 != 67 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
o:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	bs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	if base.I32_wrap_i64(ao) != 67 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 67
	bO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	O = base.I32_trunc_sat_f64_u(bO)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(P+O)))
	Q = f + 4
	if uint32(Q) < 8193 {
		goto p
	}
	R = 195
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	k = Q
e:
	aR = *(*int32)(unsafe.Add(a, _consts[70]))
	if aR != 0 {
		goto q
	}
	Fn3698(m)
	a = m.M
	goto e
n:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	Fn1506(m, b+144, b+80)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		goto o
	}
b:
	return
d:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn1655(m, b+96, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aK
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	t = b + 96
	i = b + 16
	bh = m.G0
	c = bh - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if aI == L {
		goto r
	}
	aL = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(t))) = aL
	if aI != 1 {
		goto t
	}
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	n = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	bJ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	aj = Fn3801(m, c+16, c)
	a = m.M
	if aj != 2 {
		d = aj
		goto a
	}
	bi = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto u
	}
	o = aM
v:
	if base.I32_wrap_i64(n) == 2 {
		goto w
	}
	aJ = n
x:
	D = base.I32_wrap_i64(aJ)
	ak = D & -129
	if ak != 67 {
		goto f
	}
	if D != 1 {
		goto f
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto y
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	if d != 0 {
		goto z
	}
	aN = float64(1)
A:
	*(*float64)(unsafe.Add(a, uint32(t))) = aN
t:
	m.G0 = c + 32
	bP = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(bP, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = aK
g:
	m.G0 = b + 176
	return
c:
	Z = P + s
	aa = 0
	if aa < f {
		goto C
	}
	ab = aa
D:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	if f < 1 {
		goto E
	}
	B = Z + 4
	ac = f
	N = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = N
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn1654(m, b+128, b+64, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(j)
G:
	if 255 < C {
		goto H
	}
	e = base.F64_convert_i32_s(C)
I:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ah = base.I32_trunc_sat_f64_s(e)
J:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ah)
	ai = ac + -1
	if ai != 0 {
		B = B + 1
		ac = ai
		N = base.F64_add(N, float64(1))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(s)
	goto d
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+11)>>3))+uint32(_consts[75]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[7]))))
	y = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(a1) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = q + V
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(q)>>4)))) = uint8(a3)
	s = q
	goto c
L:
	s = T
	goto c
M:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bx = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bx) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[78]))
	a0 = Fn3668(m, aZ, 33562026, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = p + S
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(p)>>4)))) = uint8(R)
	T = p
	goto j
q:
	aS = 0
	bt = *(*int64)(unsafe.Add(a, _consts[79]))
	bu = *(*int64)(unsafe.Add(a, _consts[80]))
	ap = bt + bu
	F = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	bv = *(*int64)(unsafe.Add(a, _consts[82]))
	if bv < 51 {
		H = F
		goto O
	}
	bw = *(*int64)(unsafe.Add(a, _consts[83]))
	aq = bw << 1
	ar = 134217728
	if aq < ar {
		goto P
	}
	G = ar
Q:
	if F < G {
		goto R
	}
	as = F
S:
	H = as
O:
	at = 134217728
	au = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	if uint64(au) < uint64(at) {
		goto T
	}
	u = 0
U:
	av = 1048576
	if uint64(av) < uint64(u) {
		goto V
	}
	aw = av
W:
	if uint64(u) < uint64(H) {
		goto X
	}
	ax = H
Y:
	if ap < ax {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, ap)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	aT = Fn3718(m, k, R)
	a = m.M
	T = aT
	goto j
P:
	G = aq
	goto Q
R:
	as = G
	goto S
T:
	u = int64(uint64(at-au) >> 2)
	goto U
V:
	aw = u
	goto W
X:
	ax = aw
	goto Y
aa:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[75]))))
	aU = Fn3716(m, w)
	a = m.M
	if aU == 0 {
		goto M
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	x = w * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aV) <= uint32(p) {
		k = S
		goto e
	}
	goto N
K:
	W = 195
	a4 = m.G0
	h = a4 - 32
	m.G0 = h
	l = V
k:
	a5 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a5 != 0 {
		goto ab
	}
	Fn3698(m)
	a = m.M
	goto k
ac:
	s = Y
	goto c
ad:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bc
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bC = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bC) >> 20)
	bd = *(*int32)(unsafe.Add(a, _consts[78]))
	be = Fn3668(m, bd, 33562026, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = h + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))) = r + X
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(r)>>4)))) = uint8(W)
	Y = r
	goto l
ab:
	a6 = 0
	by = *(*int64)(unsafe.Add(a, _consts[79]))
	bz = *(*int64)(unsafe.Add(a, _consts[80]))
	ay = by + bz
	I = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	bA = *(*int64)(unsafe.Add(a, _consts[82]))
	if bA < 51 {
		K = I
		goto af
	}
	bB = *(*int64)(unsafe.Add(a, _consts[83]))
	az = bB << 1
	aA = 134217728
	if az < aA {
		goto ag
	}
	J = aA
ah:
	if I < J {
		goto ai
	}
	aB = I
aj:
	K = aB
af:
	aC = 134217728
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	if uint64(aD) < uint64(aC) {
		goto ak
	}
	v = 0
al:
	aE = 1048576
	if uint64(aE) < uint64(v) {
		goto am
	}
	aF = aE
an:
	if uint64(v) < uint64(K) {
		goto ao
	}
	aG = K
ap:
	if ay < aG {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, ay)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	a7 = Fn3718(m, l, W)
	a = m.M
	Y = a7
	goto l
ag:
	J = az
	goto ah
ai:
	aB = J
	goto aj
ak:
	v = int64(uint64(aC-aD) >> 2)
	goto al
am:
	aF = v
	goto an
ao:
	aG = aF
	goto ap
ar:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[75]))))
	a8 = Fn3716(m, z)
	a = m.M
	if a8 == 0 {
		goto ad
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[7]))))
	A = z * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if uint32(a9) <= uint32(r) {
		l = X
		goto k
	}
	goto ae
C:
	ab = f
	goto D
h:
	if base.F64_lt(j, float64(0)) != 0 {
		goto as
	}
	ad = 2147483647
at:
	if base.F64_ne(j, j) != 0 {
		goto au
	}
	ae = ad
av:
	C = ae
	goto G
as:
	ad = -2147483648
	goto at
au:
	ae = 0
	goto av
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aw
	}
	af = 2147483647
ax:
	if base.F64_ne(e, e) != 0 {
		goto ay
	}
	ag = af
az:
	ah = ag
	goto J
H:
	e = float64(32)
	goto I
aw:
	af = -2147483648
	goto ax
ay:
	ag = 0
	goto az
r:
	aL = float64(1)
	goto s
u:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	goto v
m:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+an)))
	d = base.B2i32(bl == bj)
	goto a
f:
	E = 0
	if D != 1 {
		d = E
		goto a
	}
	if ak != 67 {
		d = E
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		d = E
		goto a
	}
	am = base.I32_trunc_sat_f64_u(o)
	if am != 0 {
		an = am
		goto m
	}
	d = 1
	goto a
w:
	aJ = 1
	goto x
y:
	al = base.I32_trunc_sat_f64_u(o)
	if al != 0 {
		an = al
		goto m
	}
	d = 1
	goto a
z:
	aN = float64(0)
	goto A
B:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn1656(m, l0, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1573(m, b+48, b+32)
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
	bd = *(*int32)(unsafe.Add(a, _consts[70]))
	if bd != 0 {
		goto v
	}
	Fn3698(m)
	a = m.M
	goto i
f:
	return
r:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	Fn1514(m, b+48, b+16)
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[75]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[7]))))
	H = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	if uint32(bn) <= uint32(s) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8]))) = s + ak
	bo = *(*int32)(unsafe.Add(a, _consts[10]))
	bp = 195
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(s)>>4)))) = uint8(bp)
	n = s
	goto e
L:
	n = ai
	goto e
M:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bk
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	bR = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bR) >> 20)
	bl = *(*int32)(unsafe.Add(a, _consts[78]))
	bm = Fn3668(m, bl, 33562026, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8]))) = r + ah
	bi = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(r)>>4)))) = uint8(ag)
	ai = r
	goto n
v:
	be = 0
	bN = *(*int64)(unsafe.Add(a, _consts[79]))
	bO = *(*int64)(unsafe.Add(a, _consts[80]))
	aK = bN + bO
	S = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	bP = *(*int64)(unsafe.Add(a, _consts[82]))
	if bP < 51 {
		U = S
		goto O
	}
	bQ = *(*int64)(unsafe.Add(a, _consts[83]))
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
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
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
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, aK)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	bf = Fn3718(m, k, ag)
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[75]))))
	bg = Fn3716(m, F)
	a = m.M
	if bg == 0 {
		goto M
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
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
	br = *(*int32)(unsafe.Add(a, _consts[70]))
	if br != 0 {
		goto ab
	}
	Fn3698(m)
	a = m.M
	goto o
ac:
	n = an
	goto e
ad:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = by
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bW = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bW) >> 20)
	bz = *(*int32)(unsafe.Add(a, _consts[78]))
	bA = Fn3668(m, bz, 33562026, i)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8]))) = t + am
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(t)>>4)))) = uint8(al)
	an = t
	goto p
ab:
	bs = 0
	bS = *(*int64)(unsafe.Add(a, _consts[79]))
	bT = *(*int64)(unsafe.Add(a, _consts[80]))
	aT = bS + bT
	V = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	bU = *(*int64)(unsafe.Add(a, _consts[82]))
	if bU < 51 {
		X = V
		goto af
	}
	bV = *(*int64)(unsafe.Add(a, _consts[83]))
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
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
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
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, aT)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	bt = Fn3718(m, l, al)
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[75]))))
	bu = Fn3716(m, I)
	a = m.M
	if bu == 0 {
		goto ad
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[7]))))
	J = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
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
	bD = Fn3683(m, C)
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
	bE = Fn3683(m, d)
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
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, b, ad, aZ, a0, a1, a2, F, f, g, ae, af, a3, ag, ah, G int32
	var p, a4, a5, a6, a7, h, ai, aj, H, I, q, r, s, a8, ak, a9 int32
	var al, ba, bb, J, K, am, L, N, an, bc, ao, ap, bd, t, aq, O int32
	var be, bf, P, ar, as, e, bg, Q, i, j, at, au, bh, av, aw, R int32
	var u, bi, bj, bk, bl, k, ax, ay, S, T, v, w, x, bm, az, bn int32
	var aA, bo, bp, U, V, aB, W, X, aC, bq, aD, Y, aE, br, aF, y int32
	var bs, z, A, aG, n, aH, aI, o, Z, bt, aa, ab, bu, aJ, ac, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, B, bv, bw, aS int32
	var bx, by, bz, bA, bB, bC, l, aT, aU, c, bD, bE, C, bF, D, d float64
	var aV, E float64
	var bG, bH, bI, bJ, bK, bL, bM, aW, aX, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV int64
	aY = m.G0
	b = aY - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ad {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto q
	default:
	}
	if ad == 67 {
		goto g
	}
f:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG&4294967167 != 67 {
		goto r
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
s:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bM
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a2 != 195 {
		goto g
	}
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(by)
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a3 = Fn3696(m, af, 67)
	a = m.M
	h = a3
h:
	*(*int32)(unsafe.Add(a, uint32(f+h))) = g
	if g == 0 {
		goto i
	}
	ai = g & 3
	if uint32(g) < 4 {
		K = 0
		goto u
	}
	aj = 0
	H = h
	I = F
v:
	q = f + H
	r = 4
	s = f + I
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	*(*uint16)(unsafe.Add(a, uint32(q+r))) = uint16(a8)
	ak = 6
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+ak))) = uint16(a9)
	al = 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	*(*uint16)(unsafe.Add(a, uint32(q+al))) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(bb)
	J = aj + r
	if g&-4 != J {
		aj = J
		H = H + al
		I = I + r
		goto v
	}
	if ai == 0 {
		goto i
	}
	K = J
u:
	am = 4
	L = K + F + f + am
	N = h + K<<1 + f + am
	an = ai
w:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bc)
	ao = an + -1
	if ao != 0 {
		L = L + 1
		N = N + 2
		an = ao
		goto w
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
g:
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aW == 0 {
		goto x
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = base.B2i32(aW != 0) | base.B2i32(base.I32_trunc_sat_f64_u(bz) != 0)
y:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn1573(m, b+64, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bQ
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = base.I32_trunc_sat_f64_u(bA)
	O = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	if ap != 0 {
		goto z
	}
	e = O
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg != 195 {
		goto A
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(bD)
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	at = j << 1
	au = at + 6
	if uint32(au) < 8193 {
		goto B
	}
	bh = Fn3696(m, au, 67)
	a = m.M
	k = bh
j:
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	if j == 0 {
		goto k
	}
	ax = j & 3
	if uint32(j) < 4 {
		V = 0
		goto C
	}
	ay = 0
	S = k
	T = Q
D:
	v = i + S
	w = 4
	x = i + T
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(bm)
	az = 6
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+az))) = uint16(bn)
	aA = 8
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x+az))))
	*(*uint16)(unsafe.Add(a, uint32(v+aA))) = uint16(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(bp)
	U = ay + w
	if j&-4 != U {
		ay = U
		S = S + aA
		T = T + w
		goto D
	}
	if ax == 0 {
		goto k
	}
	V = U
C:
	aB = 4
	W = V + Q + i + aB
	X = k + V<<1 + i + aB
	aC = ax
E:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bq)
	aD = aC + -1
	if aD != 0 {
		W = W + 1
		X = X + 2
		aC = aD
		goto E
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(k)
A:
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(bE)
	aE = *(*int32)(unsafe.Add(a, uint32(t+Y)))
	if aE != -1 {
		ac = aE
		goto F
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	C = float64(0)
	br = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(b)))
	y = aF + base.I32_trunc_sat_f64_u(bF)
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(aF+(bs-z)+-4)))
	if A < br {
		d = C
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < aG {
		ab = aG
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_wrap_i64(bV)
	if 83 <= n {
		goto G
	}
	o = 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < Z {
		goto H
	}
	if A < z {
		d = C
		goto c
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(o)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aa = base.I32_trunc_sat_f64_s(D)
I:
	if aa < 0 {
		d = C
		goto c
	}
	ab = aa
l:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aJ = base.I32_trunc_sat_f64_s(d)
J:
	ac = aJ
F:
	aV = float64(0)
	aK = e - ac
	if aK < 0 {
		E = aV
		goto e
	}
	aL = 1
	aM = ac << (uint(aL) % 32)
	if aL <= aM {
		goto K
	}
	E = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 80
	return
q:
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bx) != 0 {
		goto f
	}
	Fn3694(m, 42, 52776)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3694(m, 42, 52776)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
r:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn1506(m, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[75]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[7]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	if !(uint32(a4) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8]))) = p + ah
		a5 = *(*int32)(unsafe.Add(a, _consts[10]))
		a6 = 67
		*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(p)>>4)))) = uint8(a6)
		h = p
		goto h
	}
	a7 = Fn3696(m, ah, 67)
	a = m.M
	h = a7
	goto h
x:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(l3))) = aX
	ap = 0
	goto y
z:
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be != 1 {
		goto L
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = bB
M:
	P = 0
	aT = float64(0)
	if base.F64_gt(l, aT)|base.F64_lt(l, aT) != 1 {
		e = P
		goto a
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = l
		goto N
	}
	aU = base.F64_trunc(l)
	if base.F64_eq(aU, float64(0)) != 0 {
		e = P
		goto a
	}
	c = aU
N:
	if base.F64_le(c, float64(0)) != 0 {
		e = P
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(O)) != 0 {
		e = O
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	e = base.I32_trunc_sat_f64_s(c)
	goto a
L:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	Fn1514(m, b+64, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = bC
	goto M
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto O
	}
	ar = 2147483647
P:
	if base.F64_ne(c, c) != 0 {
		goto Q
	}
	as = ar
R:
	e = as
	goto a
O:
	ar = -2147483648
	goto P
Q:
	as = 0
	goto R
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+13)>>3))+uint32(_consts[75]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[7]))))
	R = av * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	bi = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	if !(uint32(bi) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))) = u + aw
		bj = *(*int32)(unsafe.Add(a, _consts[10]))
		bk = 67
		*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(u)>>4)))) = uint8(bk)
		k = u
		goto j
	}
	bl = Fn3696(m, aw, 67)
	a = m.M
	k = bl
	goto j
G:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto S
	}
	aH = 8
T:
	if n == 89 {
		goto U
	}
	aI = aH
V:
	o = aI
	goto d
S:
	aH = 4
	goto T
U:
	aI = 2
	goto V
m:
	bt = Fn3683(m, D)
	a = m.M
	aa = bt
	goto I
H:
	if Z*o+z <= A {
		ab = Z
		goto l
	}
	d = C
	goto c
n:
	bu = Fn3683(m, d)
	a = m.M
	aJ = bu
	goto J
K:
	aN = aK<<1 + aq
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto W
	}
	aP = aO
X:
	aQ = 2147483647
	if uint32(Y) < uint32(aQ) {
		goto Y
	}
	aR = aQ
Z:
	B = 0
aa:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aP+t+4+B))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aR+t+4+B))))
	if bv != bw {
		E = aV
		goto e
	}
	aS = B + 2
	if aS < aM {
		B = aS
		goto aa
	}
	E = float64(1)
	goto e
W:
	aP = aN
	goto X
Y:
	aR = Y
	goto Z
}
func Fn1752(m *base.Module, l0 int32) {
	a := m.M
	var T, U, e, b, A, c, B, C, D, f, E, k, r, s, F, l int32
	var V, W, t, G, n, H, d, h, X, Y, I, u, J, o, v, K int32
	var i, Z, aa, w, p, L, N, x, O, P, Q, g, j, ab, ac, y int32
	var ad, ae int32
	var q, af, z float64
	var R, S int64
	_, _ = T, ad
	T = 0
	U = m.G0
	e = U - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, _consts[84]))
	A = b + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = A
	c = *(*int32)(unsafe.Add(a, _consts[85]))
	if c <= A {
		goto d
	}
	B = 0
	q = *(*float64)(unsafe.Add(a, _consts[86]))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, _consts[87]))
	D = base.I32_trunc_sat_f64_u(af)
	f = C + D
	E = 1
	k = B
	r = f + b<<(uint(E)%32) + 6
	s = f + 5
	F = -1
	l = B
e:
	if base.F64_eq(q, float64(0)) != 0 {
		goto f
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	t = V
g:
	if uint32(t+-58) < 4294967286 {
		goto h
	}
	G = 2
	*(*int32)(unsafe.Add(a, _consts[84])) = b + l + G
	if k < 214748364 {
		goto i
	}
	n = k
j:
	H = l + 1
	if b-c+E+H != 0 {
		k = n
		r = r + G
		s = s + 1
		F = n
		l = H
		goto e
	}
	d = c
	h = n
k:
	if -1 < h {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	z = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = e + 32
	return
m:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = R
	S = 4676425263070838784
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	Fn1718(m, y, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if c <= d {
		goto b
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto o
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(f+d<<1)+4)))
	I = X
p:
	if I != 44 {
		goto b
	}
	u = d + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = u
	if c <= u {
		g = u
		j = -1
		goto c
	}
	J = 0
	o = J
	v = D + d<<1 + C + 6
	K = -1
	i = d + 2
q:
	if base.F64_eq(q, float64(0)) != 0 {
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = Z
s:
	if uint32(w+-58) < 4294967286 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = i
	if o < 214748364 {
		goto u
	}
	p = o
v:
	L = 1
	N = i + L
	if J-c+N != L {
		o = p
		v = v + 2
		K = p
		i = N
		goto q
	}
	x = p
	O = c
w:
	P = -1
	if P < x {
		goto x
	}
	Q = P
y:
	g = O
	j = Q
c:
	if c <= g {
		goto z
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto A
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1)+4)))
	y = ab
B:
	if y == 125 {
		goto C
	}
z:
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	z = float64(0)
	goto a
h:
	d = b + l + 1
	h = F
	goto k
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
	t = W
	goto g
i:
	n = k*10 + t + -48
	goto j
b:
	g = d
	j = h
	goto c
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+d)+4)))
	I = Y
	goto p
t:
	x = K
	O = i + -1
	goto w
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+i+3))))
	w = aa
	goto s
u:
	p = o*10 + w + -48
	goto v
x:
	Q = x
	goto y
C:
	*(*int32)(unsafe.Add(a, _consts[84])) = g + 1
	if j == -1 {
		goto D
	}
	if j < h {
		goto m
	}
D:
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = j
	*(*int32)(unsafe.Add(a, _consts[89])) = h
	z = float64(1)
	goto a
A:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+g)+4)))
	y = ac
	goto B
n:
	return
}
func Fn1800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, O, P, Q, R, S, T, U, V, W, X, Y, Z, j, t, aa int64
	var ab int64
	var ac, b, u, ad, v, w, ae, af, x, ag, ah, k, l, ai, aj, ak int32
	var c, y, e, d, z, al, am, an, n, f, ao, ap, A, B, C, D int32
	var E, g, aq, o, p, ar, F, G, as, h, H, at, I, J, au, i int32
	var av, q, K, aw, L, N, ax int32
	var ay, az, r float64
	s = 0
	ac = m.G0
	b = ac - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	u = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad != 7 {
		k = u
		l = u
		goto c
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(ay)
	if v != 0 {
		goto e
	}
	w = 1
	k = w
	l = w
c:
	if l6 == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn1780(m, l0, b+112, b+96, b+80, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
h:
	if k != 0 {
		goto a
	}
	ak = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(az)
	e = c + y
	d = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if d == ak {
		goto a
	}
	if y == 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 5 {
		goto i
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if z == 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[90]))
	an = *(*int32)(unsafe.Add(a, uint32(c+am+d*24)+8))
	n = al
	f = an + c + 17
j:
	ao = *(*int32)(unsafe.Add(a, uint32(f+-5)))
	if ao != base.I32_trunc_sat_f64_u(r) {
		goto k
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ap&255 == 5 {
		goto l
	}
k:
	A = n + 1
	if z != A {
		n = A
		f = f + 12
		goto j
	}
a:
	m.G0 = b + 160
	return
e:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	x = af + v
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	k = base.B2i32(ah == ae)
	l = ag + 1
	goto c
f:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn1890(m, l0, b+64, b+48, b+32, l4)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto h
	}
g:
	return
b:
	if i == l {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[90]))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if q != 0 {
		goto m
	}
	K = e + 12
n:
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	L = i + -1
	if q != 0 {
		goto o
	}
	N = 20
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+aw+L*N+16))))
	if ax&9 != 8 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+l5+d<<2&28))) = L | d<<16
	goto a
l:
	i = n + 1
	goto b
i:
	if d == 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[90]))
	C = d * 24
	D = B + C
	E = c + D
	g = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if 11 < uint32(g) {
		goto q
	}
	if g == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	o = 0
	p = c + aq + 8
r:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if ar == l4 {
		goto s
	}
	F = o + 1
	if g != F {
		o = F
		p = p + 12
		goto r
	}
	goto a
d:
	at = *(*int32)(unsafe.Add(a, uint32(c+H+C)+8))
	I = c + at + h*12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == base.I32_trunc_sat_f64_u(r) {
		i = h
		goto b
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(J)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	au = Fn3787(m, b+16, b)
	a = m.M
	if au != 0 {
		i = h
		goto b
	}
	goto a
s:
	h = o + 1
	H = B
	goto d
q:
	G = Fn2050(m, D, g, l4)
	a = m.M
	if G == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[90]))
	h = G
	H = as
	goto d
m:
	K = c + av + q*24 + 8
	goto n
o:
	N = 12
	goto p
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn1777(m, b+176, b+112, b+96, -1793307432)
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
	Fn1806(m, b+144, b+48)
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
	Fn2464(m, b+144, b+32, b+16, b)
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
	S = Fn3787(m, b+80, b+64)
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
func Fn1818(m *base.Module) int32 {
	a := m.M
	var D, b, g, E, h, i, j, e, d, F, G, H, c, f, k, l int32
	var n, I, J, K, L, N, O, P, Q, R, o int32
	var p, q, r, s, t, S, u, v, w, x, T, U, y, z, A, V int64
	var W, X, Y, Z, B, C, aa, ab, ac, ad int64
	D = m.G0
	b = D - 400
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if g != 0 {
		o = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[7]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(F) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + j
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = E + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[91])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	p = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	q = 4679827701802991616
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	Fn1811(m, b+384, b+192, b+176, b+160, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	w = 4679828251558805504
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn1811(m, b+384, b+144, b+128, b+112, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4635329916471083008
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	if K != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	y = 4679801313523924992
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn1767(m, b+384, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4645322278144311296
	N = Fn1818(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(N)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn1531(m, b+320, b+80, b+64, b+48, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = 4679801313523924992
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1811(m, b+384, b+32, b+16, b, 10)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[91]))
	o = R
b:
	m.G0 = b + 400
	return o
c:
	H = Fn3696(m, j, i)
	a = m.M
	c = H
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	if 66 < l1 {
		goto d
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
e:
	if l1&-33 != 2 {
		goto f
	}
	d = Fn1818(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	return
c:
	ad = Fn1828(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	return
b:
	b = Fn1841(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(b)
	return
d:
	if l1 == 195 {
		goto b
	}
	if l1 != 67 {
		goto e
	}
	goto b
a:
	return
f:
	switch l1 + -5 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 23:
		goto m
	case 25:
		goto n
	case 26:
		goto o
	case 27:
		goto p
	case 35:
		goto q
	case 36:
		goto r
	case 37:
		goto s
	case 38:
		goto t
	case 39:
		goto u
	case 40:
		goto v
	case 42:
		goto w
	case 46:
		goto x
	case 48:
		goto y
	case 49:
		goto z
	case 50:
		goto A
	case 51:
		goto B
	case 67:
		goto C
	}
	ab = Fn1830(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ab)
	return
B:
	Z = Fn1859(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	return
A:
	X = Fn1858(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	return
z:
	V = Fn1857(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(V)
	return
y:
	T = Fn1855(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	return
x:
	R = Fn1856(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	return
w:
	P = Fn1849(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	return
v:
	N = Fn1834(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	return
u:
	K = Fn1845(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	return
t:
	I = Fn1836(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I)
	return
s:
	G = Fn1847(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
	return
r:
	E = Fn1809(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	return
q:
	C = Fn1812(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	return
p:
	A = Fn1832(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	return
o:
	y = Fn1851(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	return
n:
	w = Fn1854(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	return
m:
	u = Fn1852(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	return
l:
	s = Fn1825(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	return
k:
	q = Fn1839(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	return
j:
	o = Fn1820(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	return
i:
	l = Fn1860(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
C:
	j = Fn1815(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	return
h:
	h = Fn1821(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	return
g:
	f = Fn1843(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
}
func Fn2039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, x, al, am, an, ao, e, J, K, L, ap, aq, f, N, O, P int64
	var ar, as, at, au, av, aw int64
	var ax, b, ay, az, y, Q, g, i, l, R, n, o, S, aA, T, U int32
	var z, p, aB, aC, aD, aE, c, V, W, q, X, Y, j, r, A, B int32
	var C, Z, aa, aF, aG, D, s, h, ab, ac, E, t, aH, aI, aJ, aK int32
	var d, aL, ad, u, ae, v, w, F, G, H, af, ag, aM, aN, I, aO int32
	var aP, aQ, ah, aR, aS, aT, ai, aU, aj, ak, aV int32
	var aW, aX float64
	k = 0
	ax = m.G0
	b = ax - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == k {
		goto f
	}
	if x != 7 {
		goto j
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto f
	}
j:
	if base.I32_wrap_i64(x) != 33 {
		goto k
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn1595(m, b+176, b+80, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	y = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = Q + base.I32_trunc_sat_f64_u(aX)
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if y < i {
		goto m
	}
	l = y
n:
	R = 4
	if R < l {
		goto o
	}
	n = R
p:
	if 16777217 <= l {
		goto q
	}
	o = n << 3
	S = o + 16
	if uint32(S) < 8193 {
		goto r
	}
	aA = Fn3696(m, S, 72)
	a = m.M
	c = aA
g:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	q = W + c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	X = c + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	if o == V {
		goto s
	}
	base.MemoryFill(m, W+X, int32(0), o)
s:
	Y = 0
	if Y < i {
		goto t
	}
	j = Y
u:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	A = r + c
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) <= uint32(j) {
		D = r
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(C) <= uint32(j) {
		D = r
		goto h
	}
	if uint32(B) < uint32(C) {
		goto v
	}
	Z = C
w:
	aa = (Z - j) << 3
	if aa == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	base.MemoryFill(m, r+aF+j<<3, int32(0), aa)
x:
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aG
h:
	*(*int32)(unsafe.Add(a, uint32(D+c))) = j
	if i < 1 {
		goto y
	}
	s = Q
	h = 0
z:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[7]))))
	E = ab * 12
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	aH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	if uint32(aH) <= uint32(t) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))) = t + ac
	aI = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = 72
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(t)>>4)))) = uint8(aJ)
	d = t
B:
	aL = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	u = ad + d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	ae = d + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, ad+ae, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	v = 2
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	F = w + d
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(v) {
		I = w
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(v) {
		I = w
		goto i
	}
	if uint32(G) < uint32(H) {
		goto C
	}
	af = H
D:
	ag = (af - v) << 3
	if ag == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, w+aM+16, int32(0), ag)
E:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aN
i:
	*(*int32)(unsafe.Add(a, uint32(I+d))) = v
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aO) <= uint32(h) {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aP) <= uint32(h) {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(s+aQ)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn3771(m, d, 0, b+64)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aR) <= uint32(h) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aS) <= uint32(h) {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(s+aT)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1759(m, b+128, b+48, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	aj = 1
	Fn3771(m, d, aj, b+16)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn3771(m, c, h, b)
	a = m.M
	ak = h + aj
	if i != ak {
		s = s + 8
		h = ak
		goto z
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 192
	return
f:
	Fn3694(m, 42, 6888)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn1784(m, b+176, b+96, 5)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto l
	}
a:
	return
m:
	l = i
	goto n
o:
	n = l
	goto p
q:
	Fn3764(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[75]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[7]))))
	z = T * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if !(uint32(aB) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = p + U
		aC = *(*int32)(unsafe.Add(a, _consts[10]))
		aD = 72
		*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(p)>>4)))) = uint8(aD)
		c = p
		goto g
	}
	aE = Fn3696(m, U, 72)
	a = m.M
	c = aE
	goto g
t:
	j = i
	goto u
v:
	Z = B
	goto w
A:
	aK = Fn3696(m, ac, 72)
	a = m.M
	d = aK
	goto B
C:
	af = G
	goto D
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	goto c
F:
	if e&4398046511104 != 0 {
		ah = b + 112
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
d:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	goto e
G:
	if f&4398046511104 != 0 {
		ai = b + 112
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1523(m, b+144, b+128)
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
	ac = Fn3787(m, b+112, b+96)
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
	ae = Fn3801(m, b+48, b+32)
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
	af = Fn3801(m, b+16, b)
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
	ad = Fn3787(m, b+80, b+64)
	a = m.M
	if ad != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aQ = *(*int32)(unsafe.Add(a, _consts[70]))
	if aQ != 0 {
		goto D
	}
	Fn3698(m)
	a = m.M
	goto i
n:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	Fn1514(m, b+32, b+16)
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
	Fn1514(m, b+32, b)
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[75]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[7]))))
	C = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	if uint32(a0) <= uint32(r) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = r + ab
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	a2 = 195
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(r)>>4)))) = uint8(a2)
	t = r
	goto c
R:
	t = Z
	goto c
S:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	br = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(br) >> 20)
	aY = *(*int32)(unsafe.Add(a, _consts[78]))
	aZ = Fn3668(m, aY, 33562026, f)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = f + 32
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8]))) = q + Y
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(q)>>4)))) = uint8(X)
	Z = q
	goto j
D:
	aR = 0
	bn = *(*int64)(unsafe.Add(a, _consts[79]))
	bo = *(*int64)(unsafe.Add(a, _consts[80]))
	aq = bn + bo
	I = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	bp = *(*int64)(unsafe.Add(a, _consts[82]))
	if bp < 51 {
		K = I
		goto U
	}
	bq = *(*int64)(unsafe.Add(a, _consts[83]))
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
	av = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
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
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, aq)
	a = m.M
af:
	if uint32(n) < 8193 {
		goto ag
	}
	aS = Fn3718(m, n, X)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[75]))))
	aT = Fn3716(m, A)
	a = m.M
	if aT == 0 {
		goto S
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[7]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a4 != 0 {
		goto ah
	}
	Fn3698(m)
	a = m.M
	goto k
ai:
	t = ae
	goto c
aj:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	bw = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bw) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[78]))
	bd = Fn3668(m, bc, 33562026, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = g + 32
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))) = s + ad
	a9 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(s)>>4)))) = uint8(ac)
	ae = s
	goto l
ah:
	a5 = 0
	bs = *(*int64)(unsafe.Add(a, _consts[79]))
	bt = *(*int64)(unsafe.Add(a, _consts[80]))
	az = bs + bt
	L = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	bu = *(*int64)(unsafe.Add(a, _consts[82]))
	if bu < 51 {
		O = L
		goto al
	}
	bv = *(*int64)(unsafe.Add(a, _consts[83]))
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
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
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
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, az)
	a = m.M
aw:
	if uint32(o) < 8193 {
		goto ax
	}
	a6 = Fn3718(m, o, ac)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[75]))))
	a7 = Fn3716(m, D)
	a = m.M
	if a7 == 0 {
		goto aj
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[7]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	if uint32(a8) <= uint32(s) {
		o = ad
		goto k
	}
	goto ak
O:
	ai = e
	goto P
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aU = *(*int32)(unsafe.Add(a, _consts[70]))
	if aU != 0 {
		goto G
	}
	Fn3698(m)
	a = m.M
	goto g
m:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn1514(m, b+32, b+16)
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
	Fn1514(m, b+32, b)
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
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[75]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[7]))))
	C = ae * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	if uint32(a4) <= uint32(r) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = r + af
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(a6)
	t = r
	goto c
Z:
	t = ad
	goto c
aa:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bv = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bv) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[78]))
	a3 = Fn3668(m, a2, 33562026, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8]))) = q + ac
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(q)>>4)))) = uint8(ab)
	ad = q
	goto i
G:
	aV = 0
	br = *(*int64)(unsafe.Add(a, _consts[79]))
	bs = *(*int64)(unsafe.Add(a, _consts[80]))
	au = br + bs
	J = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	bt = *(*int64)(unsafe.Add(a, _consts[82]))
	if bt < 51 {
		L = J
		goto ac
	}
	bu = *(*int64)(unsafe.Add(a, _consts[83]))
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
	az = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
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
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, au)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	aW = Fn3718(m, k, ab)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[75]))))
	aX = Fn3716(m, A)
	a = m.M
	if aX == 0 {
		goto aa
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[7]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a8 != 0 {
		goto ap
	}
	Fn3698(m)
	a = m.M
	goto j
aq:
	t = ai
	goto c
ar:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bA = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bA) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[78]))
	bh = Fn3668(m, bg, 33562026, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))) = s + ah
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(s)>>4)))) = uint8(ag)
	ai = s
	goto k
ap:
	a9 = 0
	bw = *(*int64)(unsafe.Add(a, _consts[79]))
	bx = *(*int64)(unsafe.Add(a, _consts[80]))
	aD = bw + bx
	N = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	by = *(*int64)(unsafe.Add(a, _consts[82]))
	if by < 51 {
		P = N
		goto at
	}
	bz = *(*int64)(unsafe.Add(a, _consts[83]))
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
	aI = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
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
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, aD)
	a = m.M
aE:
	if uint32(l) < 8193 {
		goto aF
	}
	ba = Fn3718(m, l, ag)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[75]))))
	bb = Fn3716(m, D)
	a = m.M
	if bb == 0 {
		goto ar
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[7]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	if uint32(bc) <= uint32(s) {
		l = ah
		goto j
	}
	goto as
W:
	am = f
	goto X
}
func Fn2158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, aF, b, g, d, h, x, R, aG, j, aH, S, k, T, l, n int32
	var U, aI, V, W, y, o, aJ, aK, aL, aM, f, X, Y, p, Z, aa int32
	var c, aN, ab, aO, ac, ad, z, A, q, ae, r, af, ag, ah, ai, e int32
	var s, B, C, D, aj, ak, aP, aQ, E, al, F, am, t, aR, an, ao int32
	var ap, aS, aq, u, aT, ar, as, aU, aV, aW, at, aX, G, aY, aZ, a0 int32
	var H, a1, a2, au, a3, a4, a5, v, I, J, K, av, aw, a6, a7, L int32
	var a8, ax, ay, a9, az, aA, ba, bb, bc, aB, bd, be, N, bf, bg, bh int32
	var O, bi, bj, aC, bk, bl, bm int32
	var bn, w, P float64
	var aD, bo, bp, bq, aE, br, bs, bt, bu, bv, bw, bx, by, bz, bA, Q int64
	i = 0
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bn)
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
	aI = Fn3696(m, U, 72)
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
	bo = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(ac+ae))) = bo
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
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	Fn3771(m, x, t, b)
	a = m.M
C:
	if -1 < f {
		ap = f
		goto D
	}
	if base.F64_lt(w, float64(0)) != 0 {
		goto E
	}
	an = 2147483647
F:
	if base.F64_ne(w, w) != 0 {
		goto G
	}
	ao = an
H:
	ap = ao
D:
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if d == 0 {
		goto a
	}
	aS = 0
	aq = *(*int32)(unsafe.Add(a, _consts[70]))
	if aq == aS {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(bw)
	if uint32(d) < uint32(aq) {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, _consts[71]))
	ar = int32(uint32(d) >> 5)
	as = aT + ar&134217472 + ar&224
	bx = *(*int64)(unsafe.Add(a, uint32(as)))
	by = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(by^-1) == 0 {
		goto J
	}
I:
	aU = *(*int32)(unsafe.Add(a, _consts[72]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(d)>>9)))) = uint8(aV)
J:
	if u < 1 {
		goto a
	}
	if uint32(u+-196) < 52 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(d)>>4)))))
	if at == u&255 {
		goto a
	}
	if at == 246 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[73]))
	G = int32(uint32(d) >> 13)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+G))))
	switch aY + -1 {
	case 0:
		goto K
	case 1:
		goto L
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
		goto M
	}
	av = K
N:
	aw = (av - e) << 3
	if aw == 0 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	base.MemoryFill(m, v+a6+e<<3, int32(0), aw)
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = a7
f:
	*(*int32)(unsafe.Add(a, uint32(L+c))) = e
	a8 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[70]))
	if ax == a8 {
		goto b
	}
	ay = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ax) {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[71]))
	az = int32(uint32(c) >> 5)
	aA = a9 + az&134217472 + az&224
	bz = *(*int64)(unsafe.Add(a, uint32(aA)))
	bA = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(ay))%64))&(bA^-1) == 0 {
		goto Q
	}
P:
	ba = *(*int32)(unsafe.Add(a, _consts[72]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
Q:
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bc+ay))))
	if aB == 72 {
		goto b
	}
	if aB == 246 {
		goto b
	}
	bd = 72
	be = *(*int32)(unsafe.Add(a, _consts[73]))
	N = int32(uint32(c) >> 13)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+N))))
	switch bf + -1 {
	case 0:
		goto R
	case 1:
		goto S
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
	Fn3764(m, base.I64_extend_i32_u(l))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+23)>>3))+uint32(_consts[75]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[7]))))
	y = V * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if !(uint32(aJ) <= uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = o + W
		aK = *(*int32)(unsafe.Add(a, _consts[10]))
		aL = 72
		*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(o)>>4)))) = uint8(aL)
		f = o
		goto c
	}
	aM = Fn3696(m, W, 72)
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
	br = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	bt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn1764(m, b+80, b+48, b+32, b+16)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto C
	}
	return
E:
	an = -2147483648
	goto F
G:
	ao = 0
	goto H
g:
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(d)>>4)))) = uint8(u)
	goto a
L:
	if d&8191 != 0 {
		goto a
	}
	goto g
K:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[74]))
	H = a0 + G*12
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if a1&8 == aZ {
		au = G
		goto T
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	au = a2
T:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	a4 = base.I32_rem_u_s(d-au<<13, a3)
	if a4 == 0 {
		goto g
	}
	goto a
M:
	av = J
	goto N
h:
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(c)>>4)))) = uint8(bd)
	goto b
S:
	if c&8191 != 0 {
		goto b
	}
	goto h
R:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[74]))
	O = bh + N*12
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bi&8 == bg {
		aC = N
		goto U
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aC = bj
U:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bl = base.I32_rem_u_s(c-aC<<13, bk)
	if bl == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn2214(m *base.Module, l0 int32, l1 int32) {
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
	a8 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a8 != 0 {
		goto j
	}
	Fn3698(m)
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
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+13)>>3))+uint32(_consts[75]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[7]))))
	E = aw * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	if uint32(bi) <= uint32(q) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))) = q + ax
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	bk = 67
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(q)>>4)))) = uint8(bk)
	d = q
	goto a
z:
	d = av
	goto a
A:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	aV = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(aV) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[78]))
	bh = Fn3668(m, bg, 33562026, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = g + 32
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[8]))) = p + au
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(p)>>4)))) = uint8(at)
	av = p
	goto f
j:
	a9 = 0
	aR = *(*int64)(unsafe.Add(a, _consts[79]))
	aS = *(*int64)(unsafe.Add(a, _consts[80]))
	V = aR + aS
	w = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	aT = *(*int64)(unsafe.Add(a, _consts[82]))
	if aT < 51 {
		y = w
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, _consts[83]))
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
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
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
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, V)
	a = m.M
N:
	if uint32(j) < 8193 {
		goto O
	}
	ba = Fn3718(m, j, at)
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[75]))))
	bb = Fn3716(m, C)
	a = m.M
	if bb == 0 {
		goto A
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[7]))))
	D = C * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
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
	bm = *(*int32)(unsafe.Add(a, _consts[70]))
	if bm != 0 {
		goto P
	}
	Fn3698(m)
	a = m.M
	goto g
Q:
	d = aA
	goto a
R:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	a0 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a0) >> 20)
	bu = *(*int32)(unsafe.Add(a, _consts[78]))
	bv = Fn3668(m, bu, 33562026, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = h + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8]))) = r + az
	br = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(r)>>4)))) = uint8(ay)
	aA = r
	goto h
P:
	bn = 0
	aW = *(*int64)(unsafe.Add(a, _consts[79]))
	aX = *(*int64)(unsafe.Add(a, _consts[80]))
	ae = aW + aX
	z = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	aY = *(*int64)(unsafe.Add(a, _consts[82]))
	if aY < 51 {
		B = z
		goto T
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[83]))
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
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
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
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, ae)
	a = m.M
ae:
	if uint32(k) < 8193 {
		goto af
	}
	bo = Fn3718(m, k, ay)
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[75]))))
	bp = Fn3716(m, F)
	a = m.M
	if bp == 0 {
		goto R
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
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
	Fn1514(m, b+16, b)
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
func Fn2261(m *base.Module, l0 int32) {
	a := m.M
	var F, b, q, G, H, r, s, l, e, I, J, K, L, c, N, t int32
	var f, u, O, v, w, x, n, y, z, o, g, P, Q, R, d, h int32
	var A, S, T, U, V, W, X, B int32
	var i, Y, Z, aa, ab, C, ac, j, ad, ae, af, ag, ah, ai, p, aj int64
	var ak, al, D, am, an, ao, ap, aq, ar int64
	var k, as, E float64
	F = m.G0
	b = F - 4368
	m.G0 = b
	q = 33030144
	if uint32(q) <= uint32(b+240) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(G-(b+240)) < 131073 {
		goto b
	}
	Fn1427(m, b+240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	r = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[7]))))
	l = r * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if uint32(I) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = e + s
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = 72
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(e)>>4)))) = uint8(K)
	c = e
f:
	N = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	f = t + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	u = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, t+u, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	O = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = c + v
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	x = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	k = float64(0)
	n = -48
g:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	Y = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	y = 72
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[7]))))
	o = x * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	P = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if uint32(P) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = g + z
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(y)
	d = g
i:
	h = v + d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn3768(m, d, A, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn2214(m, b+176, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn1665(m, b+224, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	p = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	if p == 1 {
		goto j
	}
	if base.I32_wrap_i64(p) != 1 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	if uint32(n) < 10 {
		goto l
	}
	E = float64(131072)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_add(E, k)
n:
	if uint32(q) <= uint32(b+2320) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(U-(b+2320)) < 131073 {
		goto d
	}
	Fn1427(m, b+2320)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(W)
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn2466(m, b+2288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = n + 1
	if B != 80 {
		k = base.F64_add(k, float64(1))
		n = B
		goto g
	}
	m.G0 = b + 4368
	return
a:
	return
e:
	L = Fn3696(m, s, 72)
	a = m.M
	c = L
	goto f
h:
	R = Fn3696(m, z, y)
	a = m.M
	d = R
	goto i
c:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	goto n
j:
	as = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_eq(as, float64(-1)) != 0 {
		goto k
	}
	goto c
l:
	E = float64(65536)
	goto m
}
func Fn2280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, t, u, v, e, i, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I int32
	var j, J, K, k, l, L, N, O, P, Q, R, S, T, U, f, n int64
	var V, W, X, Y, o, Z, aa, p int64
	var ab, c, q, r, ac, d, g float64
	s = m.G0
	b = s - 4288
	m.G0 = b
	h = 33030144
	if uint32(h) <= uint32(b+160) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(t-(b+160)) < 131073 {
		goto d
	}
	Fn1427(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = v + base.I32_trunc_sat_f64_u(ab)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = float64(0)
i:
	if i != 72 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	r = base.F64_convert_i32_u(w)
k:
	if base.F64_lt(c, r) != 0 {
		goto e
	}
	g = float64(1)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 4288
	return
a:
	return
g:
	c = base.F64_add(c, float64(1))
	goto i
e:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = c
	if i != 195 {
		goto c
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(c, base.F64_convert_i32_s(A)) == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(c))+4)))
	d = base.F64_convert_i32_u(B)
	f = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = d
	if uint32(h) <= uint32(b+2224) {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(D-(b+2224)) < 131073 {
		goto h
	}
	Fn1427(m, b+2224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4631952216750555136
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = n
	if f != n {
		goto m
	}
	if base.F64_ge(d, float64(48)) == 0 {
		goto b
	}
	if base.F64_le(d, float64(57)) == 0 {
		goto b
	}
	goto g
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	y = Fn3800(m, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto e
	}
	g = float64(1)
	goto f
j:
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn2465(m, b+2224, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = q
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	if k != l {
		goto n
	}
	r = q
	goto k
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn2462(m, b+2224, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	d = ac
	f = U
	goto l
b:
	g = float64(0)
	goto f
m:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	F = Fn3800(m, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 2 <= uint32(F) {
		goto b
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = o
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	p = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	H = Fn3800(m, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto g
	}
	goto b
	goto b
}
func Fn2313(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u, v, w, x, d, c int32
	var y, z, e, A, B int32
	var f, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, g, h, Z, aa, ab, ac, ad, ae, i int64
	var af, ag, ah int64
	var ai, aj, j float64
	k = m.G0
	a = k - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[5]))
	if uint32(l-(a+432)) < 131073 {
		goto b
	}
	Fn1427(m, a+432)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	E = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	F = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = F
	Fn2272(m, a+400, a+240, a+224)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn3806(m, a+384, a+208, 401472, 1715336)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	Fn2284(m, a+416, a+192)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	Fn3806(m, a+400, a+176, 370808, 1715408)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	Fn3806(m, a+368, a+160, 370912, 1715480)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	Fn3806(m, a+352, a+144, 370832, 1715552)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	Fn2288(m, a+336, a+128, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	Z = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aa
	Fn2471(m, a+320, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, _consts[99]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[100]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	Fn2471(m, a+288, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+296))
	ai = *(*float64)(unsafe.Add(b, uint32(a)+288))
	Fn1511(m, l0, 2)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	aj = *(*float64)(unsafe.Add(b, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(aj)
	y = 195
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(y)
	if x|base.I32_trunc_sat_f64_u(ai) != 0 {
		goto c
	}
	j = float64(403008)
d:
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = j
	z = 1
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(z)
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[101])))
	if e != 0 {
		goto e
	}
	A = Fn3774(m, 403032)
	b = m.M
	i = 72
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_u(A)
	af = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn2020(m, a+256, a+16, 1700792, a)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.G0 = a + 2480
	return
a:
	return
c:
	j = float64(403000)
	goto d
e:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(e)
	goto f
}
func Fn2357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn1427(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn3806(m, b+224, b+112, 495656, 1720816)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn2157(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn3633(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn2157(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn2358(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn1427(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn3806(m, b+224, b+112, 495664, 1720888)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn2157(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn3633(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn2157(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn2388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, d, e, E, F, f, G, g, H int32
	var I int32
	var h, J, K, i, j, L, N, O, P, k, l, Q, R, S, T, n int64
	var o, U, V, W, X, p, q, Y, Z, aa, r, ab, ac, ad, ae int64
	var af, s, t, u, v, w, c float64
	x = m.G0
	b = x - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(y-(b+304)) < 131073 {
		goto c
	}
	Fn1427(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 72 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(af))))
	t = base.F64_convert_i32_u(C)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	u = float64(0)
	d = base.F64_gt(t, u)
	if d != 0 {
		goto h
	}
	v = u
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	if d != 0 {
		goto d
	}
e:
	m.G0 = b + 2384
	return
a:
	return
d:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	Fn2471(m, b+288, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	f = Fn3786(m, b+112, 459936, 1)
	a = m.M
	if f == 0 {
		goto j
	}
	c = base.F64_convert_i32_s(f)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	goto e
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	e = Fn3800(m, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if e == 1 {
		goto l
	}
	w = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	if e != 1 {
		goto e
	}
	goto d
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn2465(m, b+2368, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j
	if i != j {
		goto k
	}
	t = s
	goto g
h:
	v = float64(1)
	goto i
l:
	w = float64(1)
	goto m
j:
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn2471(m, b+256, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	g = Fn3786(m, b+64, 371040, 1)
	a = m.M
	if g != 0 {
		c = base.F64_convert_i32_s(g)
		goto b
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn2471(m, b+224, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4691502591144624128
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	r = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = r
	if aa&4294967167 != r {
		c = float64(0)
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	I = Fn3787(m, b+16, b)
	a = m.M
	c = base.F64_convert_i32_s(I)
	goto b
}
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn1427(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn3806(m, b+224, b+112, 216, 1720960)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn2157(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn3633(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn2157(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn2408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn1427(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn3806(m, b+224, b+112, 495640, 1720744)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn2157(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn3633(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn2157(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, g, h, e, B, C, D, k, E, F, G int32
	var H, l, I, J int32
	var n, o, p, K, L, q, c, r, s, N, t, O, d, P, i, u int64
	var Q, R, f, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, v, ad, j float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn1427(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	o = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	Fn3806(m, b+224, b+112, 495624, 1720672)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(ab)
	e = g + h
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	if base.I32_wrap_i64(s) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn2157(m, b+192, b+96, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+H)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn3633(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		k = b + 160
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn2157(m, b+160, b+80, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = R
	j = ad
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 160
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = P
	v = ac
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = v
		goto e
	}
	goto c
j:
	i = int64(uint64(d)>>43) & 255
	v = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w, x int32
	var e, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var aj float64
	_ = w
	i = m.G0
	b = i - 2416
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(j-(b+336)) < 131073 {
		goto c
	}
	Fn1427(m, b+336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch f + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if f == 195 {
		goto h
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn3806(m, b+320, b+144, 497288, 1722832)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if p == 6 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn2468(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
b:
	m.G0 = b + 2416
	return
a:
	return
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	Fn2107(m, l0, b+288, b+272, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	Fn1930(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn2216(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
j:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[78]))
	w = Fn3668(m, v, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	g = base.I32_trunc_sat_f64_u(aj)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 2646 <= uint32(h) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[104])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+304, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, i, p, q, r, s, t, u, j, k, v, w, x int32
	var d, y, z, A int32
	var e, f, B, C, D, E, g, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, c, S, T, U, V, W, X, h, Y, Z, aa, ab int64
	var ac float64
	_ = z
	l = m.G0
	b = l - 2464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(n-(b+368)) < 131073 {
		goto c
	}
	Fn1427(m, b+368)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if i == 195 {
		goto h
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn3806(m, b+352, b+128, 497288, 1722904)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if s == 6 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn2463(m, b+288, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 2464
	return
a:
	return
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn2107(m, l0, b+272, b+256, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1930(m, l0, b+224, b+208, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn2216(m, l0, b+176, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	z = Fn3668(m, y, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 2646 <= uint32(k) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[104])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, i, p, q, r, s, t, u, j, k, v, w, x int32
	var d, y, z, A int32
	var e, f, B, C, D, E, g, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, c, S, T, U, V, W, X, h, Y, Z, aa, ab int64
	var ac float64
	_ = z
	l = m.G0
	b = l - 2464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(n-(b+368)) < 131073 {
		goto c
	}
	Fn1427(m, b+368)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if i == 195 {
		goto h
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn3806(m, b+352, b+128, 497304, 1722976)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if s == 6 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn2463(m, b+288, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 2464
	return
a:
	return
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn1665(m, l0, b+272, b+256, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1921(m, l0, b+224, b+208, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1703(m, l0, b+176, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	z = Fn3668(m, y, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 2646 <= uint32(k) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[104])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, i, p, q, r, s, t, u, j, k, v, w, x int32
	var g, y, z, A int32
	var h, d, B, C, e, D, E, F, G, H, I, J, K, c, L, N int64
	var O, P, f, Q, R int64
	var S float64
	_ = z
	l = m.G0
	b = l - 2512
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(n-(b+400)) < 131073 {
		goto c
	}
	Fn1427(m, b+400)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if i == 195 {
		goto h
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn3806(m, b+384, b+112, 497288, 1723048)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if s == 6 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn2474(m, b+272, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
b:
	m.G0 = b + 2512
	return
a:
	return
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	Fn2107(m, l0, b+256, b+240, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	Fn1930(m, l0, b+208, b+192, b+176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	Fn2216(m, l0, b+160, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	x = m.G0
	g = x - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561850
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	z = Fn3668(m, y, 33561868, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = base.I32_trunc_sat_f64_u(S)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 2646 <= uint32(k) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[104])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+272, base.I64_extend_i32_u(j), b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, i, p, q, r, s, t, u, j, k, v, w, x int32
	var d, y, z, A int32
	var e, f, B, C, D, E, g, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, c, S, T, U, V, W, X, h, Y, Z, aa, ab int64
	var ac float64
	_ = z
	l = m.G0
	b = l - 2464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(n-(b+368)) < 131073 {
		goto c
	}
	Fn1427(m, b+368)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if i == 195 {
		goto h
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn3806(m, b+352, b+128, 497464, 1724992)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if s == 6 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn2463(m, b+288, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 2464
	return
a:
	return
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn1664(m, l0, b+272, b+256, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1920(m, l0, b+224, b+208, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1702(m, l0, b+176, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	z = Fn3668(m, y, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 2646 <= uint32(k) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[104])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, f, g, u int32
	var v, w, d, x, y int32
	var e, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad int64
	var ae float64
	_ = y
	h = m.G0
	b = h - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(i-(b+304)) < 131073 {
		goto c
	}
	Fn1427(m, b+304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 19:
		goto g
	case 20:
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn3806(m, b+288, b+128, 57648, 1725064)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn2463(m, b+272, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
b:
	m.G0 = b + 2400
	return
a:
	return
j:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	x = *(*int32)(unsafe.Add(a, _consts[78]))
	y = Fn3668(m, x, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn2223(m, l0, b+256, b+240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn2228(m, l0, b+224, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn2120(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn2203(m, l0, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = base.I32_trunc_sat_f64_u(ae)
	g = *(*int32)(unsafe.Add(a, uint32(t+f)))
	if 2646 <= uint32(g) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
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
	u = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[104])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+272, base.I64_extend_i32_u(f)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, o, C, p, q, r, j, d, D, E, F, e, k int32
	var G, H, s, t, u, l, f, I, J, K, g, n, L, N, O, P int32
	var Q, v, w, R, S, T, h, U, V int32
	var i, x, W, X, Y, y, Z, aa, ab, ac, ad, ae, af, ag, ah, c int64
	var ai, aj, ak, al int64
	var am float64
	_ = V
	z = m.G0
	b = z - 2368
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(A-(b+256)) < 131073 {
		goto b
	}
	Fn1427(m, b+256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 195 {
		goto e
	}
	if o != 67 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	q = 72
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[7]))))
	j = p * 12
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(D) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = d + r
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(d)>>4)))) = uint8(q)
	e = d
h:
	k = C + e
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(e)
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn2407(m, l0, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
i:
	T = m.G0
	h = T - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561850
	U = *(*int32)(unsafe.Add(a, _consts[78]))
	V = Fn3668(m, U, 33561868, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	Fn3806(m, b+240, b+112, 497528, 1725496)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if O == 6 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn2474(m, b+192, b+96, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto c
e:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[7]))))
	l = s * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if uint32(I) <= uint32(f) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = f + u
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(f)>>4)))) = uint8(t)
	g = f
l:
	n = H + g
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(g)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	Fn2354(m, l0, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
g:
	F = Fn3696(m, r, q)
	a = m.M
	e = F
	goto h
k:
	K = Fn3696(m, u, t)
	a = m.M
	g = K
	goto l
j:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*float64)(unsafe.Add(a, uint32(b)+240))
	v = base.I32_trunc_sat_f64_u(am)
	w = *(*int32)(unsafe.Add(a, uint32(Q+v)))
	if 2646 <= uint32(w) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	R = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[104])))
	m.T0[R].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+192, base.I64_extend_i32_u(v), b+64, b+48, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3702(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, ak, al, g, am, D, E, h, q, an, F, G, H, I, J int32
	var ao, ap, K, L, r, aq, d, N, ar, s, e, O, b, i, j, P int32
	var t, Q, u, v, w, R, k, S, l, c, x, T, y, U, V, W int32
	var X, Y, Z, z, aa, n, f, ab, ac, ad, ae, af, ag, A, ah, ai int32
	var o int32
	var p, as, at, au, av, aw, aj, ax, ay int64
	_, _ = ak, an
	if l0 != 1 {
		goto j
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[105]))
	if C == B {
		o = B
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[106]))
	g = int32(uint32(al) >> 6)
	am = *(*int32)(unsafe.Add(a, _consts[76]))
	D = int32(uint32(am) >> 19)
	if uint32(D) < uint32(g) {
		goto b
	}
	E = D - g + 1
	h = g<<3 + 34169936
	q = 0 - g<<6
k:
	p = *(*int64)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto l
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = C + -1
	*(*int64)(unsafe.Add(a, uint32(h))) = (p + -1) & p
	F = base.I32_wrap_i64(base.I64_ctz(p)) - q
	*(*int32)(unsafe.Add(a, _consts[106])) = F + 1
	return F
a:
	return o
j:
	if 16 < uint32(l0) {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	if I == 0 {
		goto c
	}
	J = I + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint8(J)
	ao = *(*int32)(unsafe.Add(a, uint32(l0<<5+J&255<<2)+uint32(_consts[108])))
	o = ao
	goto a
b:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = H
	return H
l:
	G = E + -1
	if G != 0 {
		E = G
		h = h + 8
		q = q + -64
		goto k
	}
	goto b
c:
	ap = 0
	K = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(K) < uint32(l0) {
		o = ap
		goto a
	}
	L = 0
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	aq = *(*int32)(unsafe.Add(a, _consts[70]))
	d = int32(uint32(aq) >> 13)
	if uint32(d) < uint32(r) {
		goto m
	}
	N = d
n:
	ar = *(*int32)(unsafe.Add(a, _consts[76]))
	s = int32(uint32(ar) >> 13)
	if uint32(r) < uint32(s) {
		goto o
	}
	e = d
p:
	if uint32(s) <= uint32(e) {
		k = L
		goto d
	}
	O = 0
	b = e
	i = O
	j = O
q:
	P = b & 63
	if P|i != 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[110])))
	if as != 0 {
		goto e
	}
	u = b | 63
	v = 0
	w = j
f:
	R = u + 1
	if uint32(R) < uint32(s) {
		b = R
		i = v
		j = w
		goto q
	}
	k = 0
d:
	if k != 0 {
		aa = L
		n = k
		goto r
	}
	if uint32(e) <= uint32(d) {
		goto g
	}
	S = 0
	l = S
	c = d
	x = S
s:
	T = c & 63
	if T|l != 0 {
		goto t
	}
	au = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[110])))
	if au == 0 {
		goto u
	}
t:
	av = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[110])))
	if int64(uint64(av)>>(uint(base.I64_extend_i32_u(T))%64))&1 == 0 {
		V = c
		goto h
	}
	if l != 0 {
		goto v
	}
	y = c
w:
	U = l + 1
	if U != l0 {
		W = U
		X = c
		Y = y
		goto i
	}
	z = y
x:
	aa = base.B2i32(z == 0)
	n = z
r:
	if aa != 0 {
		o = 0
		goto a
	}
	if l0 == 0 {
		goto y
	}
	f = n
	ab = l0 & -2
z:
	ac = 3
	ad = 536870904
	ae = int32(uint32(f)>>(uint(ac)%32)) & ad
	aw = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[110])))
	aj = -2
	*(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[110]))) = aw & base.I64_rotl(aj, base.I64_extend_i32_u(f))
	af = f + 1
	ag = int32(uint32(af)>>(uint(ac)%32)) & ad
	ax = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[110]))) = ax & base.I64_rotl(aj, base.I64_extend_i32_u(af))
	A = f + 2
	ah = ab + -2
	if ah != 0 {
		f = A
		ab = ah
		goto z
	}
	if l0&1 == 0 {
		goto A
	}
	ai = int32(uint32(A)>>3) & 536870904
	ay = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[110]))) = ay & base.I64_rotl(int64(-2), base.I64_extend_i32_u(A))
A:
	*(*int32)(unsafe.Add(a, _consts[105])) = K - l0
y:
	*(*int32)(unsafe.Add(a, _consts[109])) = n + l0
	return n
m:
	N = r
	goto n
o:
	e = N
	goto p
e:
	at = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[110])))
	if base.B2i32(int64(uint64(at)>>(uint(base.I64_extend_i32_u(P))%64))&1 == 0) != 0 {
		u = b
		v = 0
		w = j
		goto f
	}
	if i != 0 {
		goto B
	}
	t = b
C:
	Q = i + 1
	if Q == l0 {
		k = t
		goto d
	}
	u = b
	v = Q
	w = t
	goto f
B:
	t = j
	goto C
g:
	z = 0
	goto x
i:
	Z = X + 1
	if uint32(Z) < uint32(e) {
		l = W
		c = Z
		x = Y
		goto s
	}
	goto g
h:
	W = 0
	X = V
	Y = x
	goto i
u:
	V = c | 63
	goto h
v:
	y = x
	goto w
}
func Fn3758(m *base.Module) {
	a := m.M
	var af, b, ag, ah, ai, aj, e, k, s, t, D, u, E, v, F, G int32
	var f, c, ak, l, al, am, d, g, an, ao, w, x, H, y, h, I int32
	var J, K, L, N, O, ap, aq, P, Q, R, S, T, ar, as, U, V int32
	var W, at, X, n, au, z, av, A, aw, ax, ay, az, Y, Z, aa, B int32
	var o, C, ab, aA int32
	var aB, p, aC, ac, aD, i, aE, aF, j, aG, aH int64
	var q, ad, r, ae float64
	_, _ = at, aw
	af = m.G0
	b = af - 64
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, _consts[111]))
	if ag < 1 {
		goto h
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, _consts[112]))
	e = ai
	k = aj
	s = ah
i:
	t = *(*int32)(unsafe.Add(a, uint32(k+s<<2)))
	D = e + t
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	if u != 0 {
		goto j
	}
	E = 0
	d = E
	g = E
a:
	an = *(*int32)(unsafe.Add(a, _consts[113]))
	if an != 0 {
		goto k
	}
	w = 1
l:
	if uint32(d) <= uint32(w) {
		o = e
		C = k
		goto b
	}
	x = w
	H = 1
m:
	y = x
	h = e + g + x<<3
n:
	aD = *(*int64)(unsafe.Add(a, uint32(h)))
	if aD == -1 {
		goto o
	}
	I = h + 16
	i = *(*int64)(unsafe.Add(a, uint32(I)))
	if 18444492273895866367 < uint64(i) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
c:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	K = b + 16
	q = *(*float64)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L != 4 {
		ad = q
		goto q
	}
	if base.F64_lt(q, float64(2.251799813685248e+15)) != 0 {
		goto d
	}
	ad = base.F64_add(q, float64(-2.251799813685248e+15))
q:
	N = 1
	O = base.I32_trunc_sat_f64_s(ad)
	if O < N {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(O) < uint32(ap) {
		P = N
		goto r
	}
d:
	aq = Fn3733(m, q, L)
	a = m.M
	P = aq
r:
	if P != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = -2251799813685248
s:
	j = *(*int64)(unsafe.Add(a, uint32(h)))
	if 18444492273895866367 < uint64(j) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
e:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	r = *(*float64)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != 4 {
		ae = r
		goto u
	}
	if base.F64_lt(r, float64(2.251799813685248e+15)) != 0 {
		goto f
	}
	ae = base.F64_add(r, float64(-2.251799813685248e+15))
u:
	S = 1
	T = base.I32_trunc_sat_f64_s(ae)
	if T < S {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(T) < uint32(ar) {
		U = S
		goto v
	}
f:
	as = Fn3733(m, r, R)
	a = m.M
	U = as
v:
	if U == 0 {
		goto w
	}
o:
	V = y + 3
	if uint32(V) < uint32(d) {
		y = V
		h = h + 24
		goto n
	}
	if H&1 == 0 {
		goto g
	}
	o = e
	C = k
b:
	*(*int32)(unsafe.Add(a, uint32(o+t)+4)) = d
	ab = s + 1
	aA = *(*int32)(unsafe.Add(a, _consts[111]))
	if ab < aA {
		e = o
		k = C
		s = ab
		goto i
	}
h:
	m.G0 = b + 64
	return
x:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = e + u
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	G = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(F) < uint32(G) {
		goto y
	}
	f = G
z:
	c = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if c == u+16 {
		d = f
		g = c
		goto a
	}
	if c < 1 {
		d = f
		g = c
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
	l = ak + int32(uint32(c)>>5)&67108832
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	p = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if aB&p == 0 {
		d = f
		g = c
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[113]))
	if am == al {
		goto A
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aC&p == 0 {
		d = f
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 1
A:
	ac = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if ac&p != 0 {
		d = f
		g = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ac | p
	d = f
	g = c
	goto a
y:
	f = F
	goto z
k:
	ao = *(*int32)(unsafe.Add(a, uint32(D)+4))
	w = ao
	goto l
B:
	at = 0
	X = *(*int32)(unsafe.Add(a, _consts[115]))
	n = *(*int32)(unsafe.Add(a, _consts[116]))
	au = *(*int32)(unsafe.Add(a, _consts[117]))
	if n != au {
		Y = e
		Z = k
		aa = X
		B = n
		goto C
	}
	if n != 0 {
		goto D
	}
	z = 64
E:
	*(*int32)(unsafe.Add(a, _consts[117])) = z
	av = 0
	A = Fn1423(m, X, z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[115])) = A
	if A == av {
		goto x
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, _consts[116]))
	az = *(*int32)(unsafe.Add(a, _consts[112]))
	Y = ax
	Z = az
	aa = A
	B = ay
C:
	*(*int32)(unsafe.Add(a, _consts[116])) = B + 1
	*(*int32)(unsafe.Add(a, uint32(aa+B<<2))) = t
	o = Y
	C = Z
	goto b
g:
	goto B
w:
	*(*int64)(unsafe.Add(a, uint32(h))) = -1
	W = y + 3
	if uint32(W) < uint32(d) {
		x = W
		H = 0
		goto m
	}
	goto g
p:
	if i&4398046511104 != 0 {
		J = b + 48
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
t:
	if j&4398046511104 != 0 {
		Q = b + 32
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
D:
	z = n << 1
	goto E
}
func Fn3793(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var bV, b, bW, y, T, bX, z, U, ay, az, aA, bY, aB, A, aC, V int32
	var bZ, aD, B, aE, C, W, aF, aG, aH, D, aI, aJ, aK, aL, X, E int32
	var F, aM, aN, Y, aO, aP, G, b0, Z, b1, aa, p, aQ, aR, b2, j int32
	var q, b3, b4, b5, ab, b6, aS, ac, H, b7, b8, aT, b9, ca, cb, cc int32
	var aU, aV, ad, I, cd, ce, cf, aW, cg, k, r, ch, ci, cj, ae, ck int32
	var aX, af, J, cl, cm, aY, cn, co, cp, cq, K, cr, cs, aZ int32
	var e, s, a0, g, a1, a2, L, h, N, i, a3, a4, c, a5, a6, a7 float64
	var O, t, a8, a9, ba, P, l, d, u, bb, ag, bc, bd, f, be, bf float64
	var n, bg float64
	var v, ah, bh, bi, bj, w, ai, bk, bl, bm, bn, x, aj, o, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, ak, al, am, an, bz, bA, ao int64
	var ap, Q, aq, bB, ar, bC, ct, cu, bD, as, cv, cw, bE, bF, at, bG int64
	var au, bH, bI, R, bJ, bK, bL, cx, cy, cz, bM, av, cA, cB, bN, bO int64
	var aw, bP, ax, bQ, bR, S, bS, bT, bU, cC int64
	_, _, _, _, _, _ = b4, b9, cc, ci, cn, cq
	bV = m.G0
	b = bV - 2208
	m.G0 = b
	if l2 == 10 {
		goto v
	}
	if base.I64_reinterpret_f64(l1)&9223372036854775807 <= 9218868437227405311 {
		goto w
	}
v:
	Fn3792(m, l0, l1)
	a = m.M
x:
	m.G0 = b + 2208
	return
w:
	if base.F64_lt(l1, float64(0)) != 0 {
		goto y
	}
	e = l1
z:
	s = base.F64_floor(e)
	a0 = base.F64_sub(e, s)
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(e, e)&base.F64_eq(g, g) != 0 {
		goto A
	}
	L = base.F64_add(e, g)
b:
	h = base.F64_mul(base.F64_sub(L, e), float64(0.5))
	N = float64(0)
	i = float64(1)
	if base.F64_eq(N, N)&base.F64_eq(i, i) != 0 {
		goto B
	}
	c = base.F64_add(N, i)
c:
	if base.F64_ne(h, h) != 0 {
		a7 = c
		goto g
	}
	if base.F64_eq(c, c) != 0 {
		goto C
	}
	O = h
h:
	if base.F64_ge(a0, O) != 0 {
		goto D
	}
	d = base.F64_convert_i32_s(l2)
	u = s
	A = 1100
d:
	bb = base.F64_div(u, d)
	if base.F64_ge(bb, float64(9.007199254740992e+15)) == 0 {
		bd = u
		aD = 1100
		goto E
	}
	ag = bb
	aC = 1100
F:
	V = aC + -1
	bZ = 48
	*(*uint8)(unsafe.Add(a, uint32(V+b))) = uint8(bZ)
	bc = base.F64_div(ag, d)
	if base.F64_ge(bc, float64(9.007199254740992e+15)) != 0 {
		ag = bc
		aC = V
		goto F
	}
	bd = ag
	aD = V
E:
	f = bd
	B = aD + -1
G:
	x = base.I64_reinterpret_f64(d)
	aj = x << 1
	if aj == 0 {
		goto i
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	o = base.I64_reinterpret_f64(f)
	aE = 2047
	C = base.I32_wrap_i64(int64(uint64(o)>>52)) & aE
	if C != aE {
		goto H
	}
i:
	be = base.F64_mul(f, d)
	n = base.F64_div(be, be)
a:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(n))+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(b+B))) = uint8(b0)
	Z = B + -1
	bg = base.F64_div(base.F64_sub(f, n), d)
	if base.F64_gt(bg, float64(0)) != 0 {
		f = bg
		B = Z
		goto G
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto I
	}
	aa = B + 0
J:
	p = A - aa
	aQ = p + 4
	if uint32(aQ) < 8193 {
		goto K
	}
	aR = 195
	b2 = m.G0
	j = b2 - 32
	m.G0 = j
	q = aQ
j:
	b3 = *(*int32)(unsafe.Add(a, _consts[70]))
	if b3 != 0 {
		goto L
	}
	Fn3698(m)
	a = m.M
	goto j
D:
	bW = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+1100)) = uint8(bW)
	t = base.F64_convert_i32_s(l2)
	a8 = a0
	a9 = O
	y = 1101
M:
	ba = base.F64_mul(a8, t)
	T = base.I32_trunc_sat_f64_s(ba)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(bX)
	P = base.F64_mul(a9, t)
	l = base.F64_sub(ba, base.F64_convert_i32_s(T))
	if base.F64_gt(l, float64(0.5)) != 0 {
		goto N
	}
	if T&1 == 0 {
		goto e
	}
	if base.F64_ne(l, float64(0.5)) != 0 {
		goto e
	}
	if base.F64_gt(base.F64_add(P, l), float64(1)) != 0 {
		goto k
	}
e:
	aB = y + 1
	if base.F64_ge(l, P) != 0 {
		a8 = l
		a9 = P
		y = aB
		goto M
	}
	d = t
	u = s
	A = aB
	goto d
y:
	e = base.F64_neg(l1)
	goto z
A:
	v = base.I64_reinterpret_f64(e)
	ah = base.I64_reinterpret_f64(g)
	if v == ah {
		a2 = g
		goto l
	}
	bh = 9223372036854775807
	bi = ah & bh
	bj = v & bh
	if bj != 0 {
		goto O
	}
	if bi == 0 {
		goto P
	}
	a1 = base.F64_copysign(float64(5e-324), g)
Q:
	L = a1
	goto b
l:
	L = a2
	goto b
O:
	if uint64(bi) < uint64(bj) {
		goto R
	}
	if -1 < ah^v {
		goto S
	}
R:
	L = base.F64_reinterpret_i64(v + -1)
	goto b
P:
	a1 = g
	goto Q
S:
	a2 = base.F64_reinterpret_i64(v + 1)
	goto l
B:
	w = base.I64_reinterpret_f64(N)
	ai = base.I64_reinterpret_f64(i)
	if w == ai {
		a4 = i
		goto m
	}
	bk = 9223372036854775807
	bl = ai & bk
	bm = w & bk
	if bm != 0 {
		goto T
	}
	if bl == 0 {
		goto U
	}
	a3 = base.F64_copysign(float64(5e-324), i)
V:
	c = a3
	goto c
m:
	c = a4
	goto c
T:
	if uint64(bl) < uint64(bm) {
		goto W
	}
	if -1 < ai^w {
		goto X
	}
W:
	c = base.F64_reinterpret_i64(w + -1)
	goto c
U:
	a3 = i
	goto V
X:
	a4 = base.F64_reinterpret_i64(w + 1)
	goto m
g:
	O = a7
	goto h
C:
	bn = base.I64_reinterpret_f64(h)
	if -1 < base.I64_reinterpret_f64(c)^bn {
		goto Y
	}
	if bn < 0 {
		goto Z
	}
	a5 = h
aa:
	O = a5
	goto h
Y:
	if base.F64_lt(h, c) != 0 {
		goto ab
	}
	a6 = h
ac:
	a7 = a6
	goto g
Z:
	a5 = c
	goto aa
ab:
	a6 = c
	goto ac
k:
	z = y + 2
ad:
	if z != 1102 {
		goto ae
	}
	d = t
	u = base.F64_add(s, float64(1))
	A = 1100
	goto d
N:
	if base.F64_gt(base.F64_add(P, l), float64(1)) == 0 {
		goto e
	}
	goto k
af:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[119]))))
	*(*uint8)(unsafe.Add(a, uint32(b+U+-1))) = uint8(bY)
	d = t
	u = s
	A = U
	goto d
ae:
	U = z + -1
	ay = int32(*(*int8)(unsafe.Add(a, uint32(b+z+-2))))
	if 57 < ay {
		goto ag
	}
	az = -48
ah:
	aA = ay + az
	if l2 <= aA+1 {
		z = U
		goto ad
	}
	goto af
ag:
	az = -87
	goto ah
H:
	bo = o << 1
	if uint64(aj) < uint64(bo) {
		goto ai
	}
	if bo == aj {
		goto aj
	}
	bf = f
ak:
	n = bf
	goto a
ai:
	W = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if C != 0 {
		goto al
	}
	aF = 0
	bp = o << 12
	if bp < 0 {
		D = aF
		goto am
	}
	bq = bp
	aG = aF
an:
	aH = aG + -1
	br = bq << 1
	if -1 < br {
		bq = br
		aG = aH
		goto an
	}
	D = aH
am:
	bs = o << (uint(base.I64_extend_i32_u(1-D)) % 64)
	if W != 0 {
		bu = bs
		aI = D
		goto n
	}
	bv = bs
	aJ = D
ao:
	bw = x << 12
	if 0 <= bw {
		goto ap
	}
	X = 0
aq:
	ak = x << (uint(base.I64_extend_i32_u(1-X)) % 64)
	al = bv
	E = aJ
	F = X
ar:
	if E <= F {
		ao = al
		Y = E
		goto o
	}
	am = al
	aM = E
as:
	an = am - ak
	if an <= -1 {
		bz = am
		goto p
	}
	if an != 0 {
		bz = an
		goto p
	}
	n = base.F64_mul(f, float64(0))
	goto a
aj:
	bf = base.F64_mul(f, float64(0))
	goto ak
n:
	ak = x&4503599627370495 | 4503599627370496
	al = bu
	E = aI
	F = W
	goto ar
al:
	bt = o&4503599627370495 | 4503599627370496
	if W == 0 {
		bv = bt
		aJ = C
		goto ao
	}
	bu = bt
	aI = C
	goto n
ap:
	bx = bw
	aK = 0
at:
	aL = aK + -1
	by = bx << 1
	if -1 < by {
		bx = by
		aK = aL
		goto at
	}
	X = aL
	goto aq
o:
	ap = ao - ak
	if ap <= -1 {
		Q = ao
		goto q
	}
	if ap != 0 {
		Q = ap
		goto q
	}
	n = base.F64_mul(f, float64(0))
	goto a
au:
	ao = bA
	Y = F
	goto o
p:
	bA = bz << 1
	aN = aM + -1
	if F < aN {
		am = bA
		aM = aN
		goto as
	}
	goto au
q:
	if 4503599627370495 < uint64(Q) {
		ar = Q
		G = Y
		goto av
	}
	aq = Q
	aO = Y
aw:
	aP = aO + -1
	bB = aq << 1
	if uint64(aq) < 2251799813685248 {
		aq = bB
		aO = aP
		goto aw
	}
	ar = bB
	G = aP
av:
	if G <= 0 {
		goto ax
	}
	bC = ar + -4503599627370496 | base.I64_extend_i32_u(G)<<52
ay:
	n = base.F64_reinterpret_i64(bC | o&int64(-9223372036854775807-1))
	goto a
ax:
	bC = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(1-G)) % 64))
	goto ay
I:
	b1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(b1)
	aa = Z
	goto J
f:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = cs + K
	*(*int32)(unsafe.Add(a, uint32(aZ))) = p
	if p == cr {
		goto az
	}
	base.MemoryCopy(m, aZ+4, b+aa, p)
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	goto x
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+11)>>3))+uint32(_consts[75]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[7]))))
	ad = aU * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	if uint32(cd) <= uint32(I) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8]))) = I + aV
	ce = *(*int32)(unsafe.Add(a, _consts[10]))
	cf = 195
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(I)>>4)))) = uint8(cf)
	K = I
	goto f
aB:
	K = aT
	goto f
aC:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cx = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cx) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[78]))
	cc = Fn3668(m, cb, 33562026, j)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = j + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8]))) = H + aS
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(H)>>4)))) = uint8(aR)
	aT = H
	goto r
L:
	b4 = 0
	ct = *(*int64)(unsafe.Add(a, _consts[79]))
	cu = *(*int64)(unsafe.Add(a, _consts[80]))
	bD = ct + cu
	as = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	cv = *(*int64)(unsafe.Add(a, _consts[82]))
	if cv < 51 {
		au = as
		goto aE
	}
	cw = *(*int64)(unsafe.Add(a, _consts[83]))
	bE = cw << 1
	bF = 134217728
	if bE < bF {
		goto aF
	}
	at = bF
aG:
	if as < at {
		goto aH
	}
	bG = as
aI:
	au = bG
aE:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	if uint64(bI) < uint64(bH) {
		goto aJ
	}
	R = 0
aK:
	bJ = 1048576
	if uint64(bJ) < uint64(R) {
		goto aL
	}
	bK = bJ
aM:
	if uint64(R) < uint64(au) {
		goto aN
	}
	bL = au
aO:
	if bD < bL {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, bD)
	a = m.M
aP:
	if uint32(q) < 8193 {
		goto aQ
	}
	b5 = Fn3718(m, q, aR)
	a = m.M
	aT = b5
	goto r
aF:
	at = bE
	goto aG
aH:
	bG = at
	goto aI
aJ:
	R = int64(uint64(bH-bI) >> 2)
	goto aK
aL:
	bK = R
	goto aM
aN:
	bL = bK
	goto aO
aQ:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[75]))))
	b6 = Fn3716(m, ab)
	a = m.M
	if b6 == 0 {
		goto aC
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[7]))))
	ac = ab * 12
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	if uint32(b7) <= uint32(H) {
		q = aS
		goto j
	}
	goto aD
aA:
	aW = 195
	cg = m.G0
	k = cg - 32
	m.G0 = k
	r = aV
s:
	ch = *(*int32)(unsafe.Add(a, _consts[70]))
	if ch != 0 {
		goto aR
	}
	Fn3698(m)
	a = m.M
	goto s
aS:
	K = aY
	goto f
aT:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = co
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	cC = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cC) >> 20)
	cp = *(*int32)(unsafe.Add(a, _consts[78]))
	cq = Fn3668(m, cp, 33562026, k)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = k + 32
	goto aS
u:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[8]))) = J + aX
	cm = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(J)>>4)))) = uint8(aW)
	aY = J
	goto t
aR:
	ci = 0
	cy = *(*int64)(unsafe.Add(a, _consts[79]))
	cz = *(*int64)(unsafe.Add(a, _consts[80]))
	bM = cy + cz
	av = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	cA = *(*int64)(unsafe.Add(a, _consts[82]))
	if cA < 51 {
		ax = av
		goto aU
	}
	cB = *(*int64)(unsafe.Add(a, _consts[83]))
	bN = cB << 1
	bO = 134217728
	if bN < bO {
		goto aV
	}
	aw = bO
aW:
	if av < aw {
		goto aX
	}
	bP = av
aY:
	ax = bP
aU:
	bQ = 134217728
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	if uint64(bR) < uint64(bQ) {
		goto aZ
	}
	S = 0
a0:
	bS = 1048576
	if uint64(bS) < uint64(S) {
		goto a1
	}
	bT = bS
a2:
	if uint64(S) < uint64(ax) {
		goto a3
	}
	bU = ax
a4:
	if bM < bU {
		goto a5
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	Fn3717(m, bM)
	a = m.M
a5:
	if uint32(r) < 8193 {
		goto a6
	}
	cj = Fn3718(m, r, aW)
	a = m.M
	aY = cj
	goto t
aV:
	aw = bN
	goto aW
aX:
	bP = aw
	goto aY
aZ:
	S = int64(uint64(bQ-bR) >> 2)
	goto a0
a1:
	bT = S
	goto a2
a3:
	bU = bT
	goto a4
a6:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[75]))))
	ck = Fn3716(m, ae)
	a = m.M
	if ck == 0 {
		goto aT
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[7]))))
	af = ae * 12
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[8])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[9])))
	if uint32(cl) <= uint32(J) {
		r = aX
		goto s
	}
	goto u
	goto u
}
func Fn3794(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aG, d, aH, J, g, e, v, aI, K, L, h, N, i, n, aJ, aK int32
	var w, O, P, Q, aL, aM, x, R, S, y, o, T, aN, aO, z, U int32
	var V, b, aP, W, j, k, f, X, Y, aQ, A, Z, aa, ab, ac, ad int32
	var B, C, p, ae, af, D, ag, aR, aS, ah, E, ai, l, aj, ak, F int32
	var al, am, an, ao, ap, aq, q, ar, as, at, aT, c, au, av, aU, aV int32
	var aW, aX, r, aY, aZ, aw, ax, s, G, ay, az, a0, aA, aB, aC, a1 int32
	var H, a2, a3, aD int64
	var a4, I, aE, a5, t, aF, u float64
	aG = m.G0
	d = aG - 272
	m.G0 = d
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = base.I32_trunc_sat_f64_u(a4)
	g = aH + J
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 256 {
		goto j
	}
	v = Fn1421(m, e+17, 4)
	a = m.M
	if v == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(e+1)<<5 | 4
	K = v + 16
l:
	h = K
m:
	if e == 1 {
		o = 0
		goto n
	}
	N = 0
	i = N
	n = N
o:
	if H != 67 {
		goto p
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(g+n+4))))
	w = aJ
q:
	O = h + i
	P = 127
	if uint32(w) < uint32(P) {
		goto r
	}
	Q = P
s:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Q)
	if H == 67 {
		goto t
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g+i+5))))
	x = aL
u:
	R = 127
	if uint32(x) < uint32(R) {
		goto v
	}
	S = R
w:
	*(*uint8)(unsafe.Add(a, uint32(O+1))) = uint8(S)
	y = i + 2
	if e&-2 != y {
		i = y
		n = n + 4
		goto o
	}
	if e&1 == 0 {
		b = h
		goto f
	}
	o = y
n:
	T = g + 4
	if H == 67 {
		goto x
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T+o))))
	z = aN
y:
	U = 127
	if uint32(z) < uint32(U) {
		goto z
	}
	V = U
A:
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(V)
	b = h
f:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(aP)
	W = b + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = base.B2i32(j == 43) | base.B2i32(j == 45)
	if k != 0 {
		goto B
	}
	f = b
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if X != 48 {
		goto D
	}
	if k != 0 {
		goto E
	}
	Y = 1
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+Y))))
	A = aQ | 32
	Z = A + -98
	if 22 < uint32(Z) {
		goto c
	}
	if int32(1)<<(uint(Z)%32)&4202497 == 0 {
		goto c
	}
	if l1 == 0 {
		goto G
	}
	switch j + -43 {
	case 0, 2:
		goto a
	default:
	}
	if k != 0 {
		goto H
	}
	aa = 2
I:
	ab = b + aa
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 0 {
		goto a
	}
	if A == 111 {
		goto J
	}
	ad = 2
K:
	if A == 120 {
		goto L
	}
	B = ad
M:
	C = ac
	p = ab
	I = float64(0)
N:
	ae = (C + -48) & 255
	if uint32(ae) <= 9 {
		D = ae
		goto O
	}
	af = C | 32
	if 25 < uint32((af+-97)&255) {
		goto g
	}
	D = af&255 + -87
O:
	if uint32(B) <= uint32(D) {
		goto g
	}
	ag = p + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	C = aR
	p = ag
	I = base.F64_add(base.F64_mul(I, base.F64_convert_i32_u(B)), base.F64_convert_i32_u(D))
	goto N
j:
	L = d + 16
	if e == 0 {
		b = L
		goto f
	}
	h = L
	goto m
k:
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = 48
	K = aI
	goto l
p:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g+i+4))))
	w = aK
	goto q
r:
	Q = w
	goto s
t:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(g+n+6))))
	x = aM
	goto u
v:
	S = x
	goto w
x:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(T+o<<1))))
	z = aO
	goto y
z:
	V = z
	goto A
B:
	f = W
	goto C
b:
	if b == d+16 {
		goto h
	}
	if b == 0 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	ax = int32(1) << (uint(base.I32_wrap_i64(aD)) % 32)
	s = b - ax
	G = int32(int64(base.I32_wrap_i64(int64(uint64(aD)>>5))) + int64(ax))
	if 32768 < uint32(G+4) {
		goto P
	}
	ay = 32 - base.I32_clz(G+3)
	az = ay & 65535 << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ay)&65535)%64))+-4))) = a0
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121]))) = s
h:
	m.G0 = d + 272
	return u
G:
	if k != 0 {
		goto Q
	}
	aw = W
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	if j == 45 {
		goto S
	}
	aF = float64(0)
T:
	u = aF
	goto b
a:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
d:
	if uint32(r) <= uint32(f) {
		goto a
	}
	if l1 == 0 {
		u = t
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+J)))
	if r == b+aZ {
		u = t
		goto b
	}
	goto a
c:
	at = d + 12
	aT = m.G0
	c = aT - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	au = c + 16
	Fn2440(m, au, 0)
	a = m.M
	av = 1
	Fn2443(m, c, au, av, av)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(at))) = b + (aU - aV) + aW
U:
	a5 = Fn3859(m, a3, a2)
	a = m.M
	m.G0 = c + 128
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = aX
	t = a5
	goto d
D:
	switch X | 32 + -105 {
	case 0, 5:
		goto V
	default:
		goto c
	}
E:
	Y = 2
	goto F
H:
	aa = 3
	goto I
J:
	ad = 8
	goto K
L:
	B = 16
	goto M
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	r = p
	t = I
	goto d
V:
	aS = 33561479
	ah = 8
	if f != aS {
		goto W
	}
	q = 0
e:
	if q != 0 {
		goto a
	}
	if k != 0 {
		goto X
	}
	ar = 8
Y:
	as = b + ar
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	if j == 45 {
		goto Z
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
aa:
	r = as
	t = aE
	goto d
W:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if E == ai {
		goto ab
	}
	am = 0
	an = E
	ao = ai
ac:
	if uint32(ah) <= uint32(am) {
		aq = 0
		goto ad
	}
	if uint32(an) < uint32(ao) {
		goto ae
	}
	ap = 1
af:
	aq = ap
ad:
	q = aq
	goto e
ab:
	l = 0
	aj = E
ag:
	if aj&255 != 0 {
		goto ah
	}
	q = 0
	goto e
ai:
	am = ak
	an = F
	ao = al
	goto ac
ah:
	if !(uint32(l) < uint32(ah)) {
		q = 0
		goto e
	}
	ak = l + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+1+l))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[123]))))
	if F == al {
		l = ak
		aj = F
		goto ag
	}
	goto ai
ae:
	ap = -1
	goto af
X:
	ar = 9
	goto Y
Z:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto aa
Q:
	aw = b + 2
	goto R
S:
	aF = math.Float64frombits(uint64(0x8000000000000000))
	goto T
i:
	goto h
P:
	aA = 16
	aB = 32 - base.I32_clz(int32(uint32(G+65543)>>(uint(aA)%32))+-1)
	aC = aB & 65535 << 2
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aB)&65535)%64))<<(uint(aA)%32)+-4))) = a1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124]))) = s
	goto i
}
func Fn3835(m *base.Module, l0 float64) float64 {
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
			Q = Fn3836(m, l0, f)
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
func Fn3842(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var e, s, N, O, P, Q, R, S, T, U, aY, aZ, t, c, d, u int64
	var V, v, W, X, w, Y, x, Z, aa, ab, a0, a1, ac, a2, y, ad int64
	var ae, a3, k, af, ag, ah, ai, aj, l, z, A, B, ak, a4, a5, al int64
	var C, am, n, D, E, an, ao, a6, a7, F, o, G, ap, aq, ar, H int64
	var I, J, a8, a9, f, g int64
	var ba, b, as, at, au, av, aw, j, ax, ay, az, aA, aB, K, aC, aD int32
	var aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, aP, aQ, i, aR int32
	var aS, p, q, aT, aU, L, aV, aW, r, aX int32
	e = 0
	ba = m.G0
	b = ba - 128
	m.G0 = b
	s = l4 & 9223372036854775807
	N = 9223090561878065152
	if s == N {
		goto i
	}
	as = base.B2i32(uint64(N) < uint64(s))
j:
	if as != 0 {
		j = 34165168
		goto d
	}
	if base.B2i32(e|l3|(0|s) == 0) == 0 {
		goto k
	}
	j = 34165176
d:
	O = *(*int64)(unsafe.Add(a, uint32(j)))
	if O&4294967296 == 0 {
		goto l
	}
	ax = base.I32_wrap_i64(O)
m:
	if ax == 0 {
		goto e
	}
	P = l4 & 9223372036854775807
	Q = 9223090561878065152
	if P == Q {
		goto n
	}
	ay = base.B2i32(uint64(Q) < uint64(P))
o:
	R = l4 & 9223372036854775807
	S = 9223090561878065152
	if R == S {
		goto p
	}
	az = base.B2i32(uint64(S) < uint64(R))
q:
	if ay|az != 0 {
		goto e
	}
	aA = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	aB = 32767
	K = aA & aB
	if K != aB {
		goto r
	}
e:
	Fn3848(m, b+16, l1, l2, l3, l4)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Fn3847(m, b, T, U, T, U)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	f = aY
	g = aZ
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	m.G0 = b + 128
	return
r:
	t = 9223372036854775807
	c = l2 & t
	d = l4 & t
	aC = 34165168
	u = c & t
	V = 9223090561878065152
	if u == V {
		goto s
	}
	aD = base.B2i32(uint64(V) < uint64(u))
t:
	if aD != 0 {
		h = aC
		goto b
	}
	v = d & 9223372036854775807
	W = 9223090561878065152
	if v == W {
		goto u
	}
	aE = base.B2i32(uint64(W) < uint64(v))
v:
	if aE != 0 {
		h = aC
		goto b
	}
	if base.B2i32(l3|l1|(v|u) == 0) == 0 {
		goto w
	}
	h = 34165176
b:
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	if X&4294967296 == 0 {
		goto x
	}
	aJ = base.I32_wrap_i64(X)
y:
	if 0 < aJ {
		goto z
	}
	aK = 34165168
	w = c & 9223372036854775807
	Y = 9223090561878065152
	if w == Y {
		goto A
	}
	aL = base.B2i32(uint64(Y) < uint64(w))
B:
	if aL != 0 {
		i = aK
		goto c
	}
	x = d & 9223372036854775807
	Z = 9223090561878065152
	if x == Z {
		goto C
	}
	aM = base.B2i32(uint64(Z) < uint64(x))
D:
	if aM != 0 {
		i = aK
		goto c
	}
	if base.B2i32(l3|l1|(x|w) == 0) == 0 {
		goto E
	}
	i = 34165176
c:
	aa = *(*int64)(unsafe.Add(a, uint32(i)))
	if aa&4294967296 == 0 {
		goto F
	}
	aR = base.I32_wrap_i64(aa)
G:
	if aR == 0 {
		goto H
	}
	f = l2
	g = l1
	goto a
i:
	as = base.B2i32(l3 != e)
	goto j
k:
	if e&l4 < 0 {
		goto I
	}
	if l4 == e {
		goto J
	}
	at = base.B2i32(l4 < e)
K:
	if at == 0 {
		goto L
	}
	j = 34165184
	goto d
M:
	if l3^e|(l4^e) == 0 {
		goto N
	}
	aw = 34165192
O:
	j = aw
	goto d
L:
	if l3^e|(l4^e) == 0 {
		goto P
	}
	av = 34165192
Q:
	j = av
	goto d
I:
	if l4 == e {
		goto R
	}
	au = base.B2i32(e < l4)
S:
	if au == 0 {
		goto M
	}
	j = 34165184
	goto d
J:
	at = base.B2i32(uint64(l3) < uint64(e))
	goto K
R:
	au = base.B2i32(uint64(e) < uint64(l3))
	goto S
P:
	av = 34165176
	goto Q
N:
	aw = 34165176
	goto O
l:
	ax = 1
	goto m
n:
	ay = base.B2i32(l3 != 0)
	goto o
p:
	az = base.B2i32(l3 != 0)
	goto q
f:
	if aS != 0 {
		k = l3
		af = d
		q = aS
		goto T
	}
	Fn3848(m, b+80, l3, d, 0, 4645181540655955968)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+88))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	k = a3
	af = ae
	q = base.I32_wrap_i64(int64(uint64(ae)>>48)) + -120
T:
	ag = 281474976710655
	ah = 281474976710656
	ai = af&ag | ah
	aj = ad&ag | ah
	if p <= q {
		n = y
		L = p
		D = aj
		goto g
	}
	l = y
	aT = p
	z = aj
U:
	A = z - ai - base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(k)))
	if A <= -1 {
		goto V
	}
	B = l - k
	if base.B2i32(A|B == 0) == 0 {
		goto W
	}
	ak = 0
	Fn3848(m, b+32, l1, l2, ak, ak)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	f = a4
	g = a5
	goto a
X:
	Fn3848(m, b+96, l1, c, 0, 4645181540655955968)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	y = a2
	p = base.I32_wrap_i64(int64(uint64(ac)>>48)) + -120
	ad = ac
	goto f
H:
	ab = 0
	Fn3848(m, b+112, l1, l2, ab, ab)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	f = a0
	g = a1
	goto a
z:
	aS = base.I32_wrap_i64(int64(uint64(l4)>>48)) & 32767
	if K == 0 {
		goto X
	}
	y = l1
	p = K
	ad = c
	goto f
s:
	aD = base.B2i32(l1 != 0)
	goto t
u:
	aE = base.B2i32(l3 != 0)
	goto v
w:
	if d&c < 0 {
		goto Y
	}
	if c == d {
		goto Z
	}
	aF = base.B2i32(c < d)
aa:
	if aF == 0 {
		goto ab
	}
	h = 34165184
	goto b
ac:
	if l1^l3|(c^d) == 0 {
		goto ad
	}
	aI = 34165192
ae:
	h = aI
	goto b
ab:
	if l1^l3|(c^d) == 0 {
		goto af
	}
	aH = 34165192
ag:
	h = aH
	goto b
Y:
	if c == d {
		goto ah
	}
	aG = base.B2i32(d < c)
ai:
	if aG == 0 {
		goto ac
	}
	h = 34165184
	goto b
Z:
	aF = base.B2i32(uint64(l1) < uint64(l3))
	goto aa
ah:
	aG = base.B2i32(uint64(l3) < uint64(l1))
	goto ai
af:
	aH = 34165176
	goto ag
ad:
	aI = 34165176
	goto ae
x:
	aJ = 1
	goto y
A:
	aL = base.B2i32(l1 != 0)
	goto B
C:
	aM = base.B2i32(l3 != 0)
	goto D
E:
	if d&c < 0 {
		goto aj
	}
	if c == d {
		goto ak
	}
	aN = base.B2i32(c < d)
al:
	if aN == 0 {
		goto am
	}
	i = 34165184
	goto c
an:
	if l1^l3|(c^d) == 0 {
		goto ao
	}
	aQ = 34165192
ap:
	i = aQ
	goto c
am:
	if l1^l3|(c^d) == 0 {
		goto aq
	}
	aP = 34165192
ar:
	i = aP
	goto c
aj:
	if c == d {
		goto as
	}
	aO = base.B2i32(d < c)
at:
	if aO == 0 {
		goto an
	}
	i = 34165184
	goto c
ak:
	aN = base.B2i32(uint64(l1) < uint64(l3))
	goto al
as:
	aO = base.B2i32(uint64(l3) < uint64(l1))
	goto at
aq:
	aP = 34165176
	goto ar
ao:
	aQ = 34165176
	goto ap
F:
	aR = 1
	goto G
g:
	E = D - ai - base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(k)))
	if -1 < E {
		goto au
	}
	F = n
	o = D
av:
	if 281474976710655 < uint64(o) {
		I = F
		r = L
		J = o
		goto aw
	}
	G = F
	aV = L
	ap = o
ax:
	aW = aV + -1
	aq = 1
	ar = G << (uint(aq) % 64)
	H = int64(uint64(G)>>63) | ap<<(uint(aq)%64)
	if uint64(H) < 281474976710656 {
		G = ar
		aV = aW
		ap = H
		goto ax
	}
	I = ar
	r = aW
	J = H
aw:
	aX = aA & 32768
	if 0 < r {
		goto ay
	}
	Fn3848(m, b+64, I, J&281474976710655|base.I64_extend_i32_u(r+120|aX)<<48, 0, 4577627546245398528)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	f = a8
	g = a9
	goto a
az:
	n = am
	L = q
	D = C
	goto g
h:
	am = al << 1
	aU = aT + -1
	if q < aU {
		l = am
		aT = aU
		z = C
		goto U
	}
	goto az
W:
	al = B
	C = A<<1 | int64(uint64(B)>>63)
	goto h
V:
	al = l
	C = z<<1 | int64(uint64(l)>>63)
	goto h
au:
	an = n - k
	if E|an != 0 {
		F = an
		o = E
		goto av
	}
	ao = 0
	Fn3848(m, b+48, l1, l2, ao, ao)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	f = a6
	g = a7
	goto a
ay:
	f = J&281474976710655 | base.I64_extend_i32_u(aX|r)<<48
	g = I
	goto a
}
