package p304

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p303"
	"math"
	"unsafe"
)

func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, k, c, d, E, e, i, F, l, n, o int32
	var G, H, p, f, I, g, j, J, q, r, s, K, L, N int32
	var h, O, P, Q, R, S, T, U, V, t, u, W, X, Y, Z, aa int64
	var ab, ac, ad, v, w, x, y, ae, af, ag, ah int64
	var ai, aj, ak, al float64
	z = m.G0
	b = z - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn9166(m, b+208, b+144, 133880, b+128, 3414408, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto g
	}
	d = k
h:
	if d == 0 {
		e = k
		goto i
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
i:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + F
	n = i & 65535
	o = n << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	aj = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aj
j:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn9881(m, b+176, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	p = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa == 7 {
		goto k
	}
	f = p
l:
	if f == 0 {
		g = p
		goto m
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
m:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + J
	r = j & 65535
	s = r << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	al = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = al
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	y = 4681793628593455104
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = base.I32_trunc_sat_f64_u(ai)
	goto h
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	Fn9162(m, b+176, b+112, 268064, 3414480)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(ak)
	goto l
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9162(m, b+176, b+64, 245008, 3414552)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, s, t, u, v int32
	var c, e, w, x, f, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, g int64
	var ah, h, i float64
	j = m.G0
	b = j - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	ah = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ah
	if e != 6 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	Fn8778(m, b+288, b+176)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(f+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
d:
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn9870(m, b+272, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn224(m, b+272, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
i:
	m.G0 = b + 2400
	return
a:
	return
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	Fn10157(m, b+304, b+256, 96720, 6220464)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn9876(m, b+272, b+240, b+224, b+208, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	Fn10157(m, b+320, b+144, 96720, 3847704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	Fn9876(m, b+272, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
g:
	if f == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	o = Fn10003(m, b+160)
	a = m.M
	if o == 0 {
		goto d
	}
	goto c
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto i
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, d, v, w, x, y, z, A, B int32
	var C, D int32
	var c, E, F, G, H, I, J, e, f, i, K, j, L, N, O, P int64
	var Q, R, S, T, U, k, V, W, X, Y, Z, l int64
	var g, h, aa, n, ab, ac float64
	o = m.G0
	a = o - 2336
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+272)) < 131073 {
		goto c
	}
	Fn8678(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	Fn10157(m, a+256, a+160, 721928, 5540856)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	Fn10157(m, a+240, a+144, 723760, 5540928)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	Fn10157(m, a+2320, a+128, 724936, 5541000)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if e == 0 {
		goto g
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if e != 7 {
		f = e
		h = g
		goto d
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		f = e
		h = g
		goto d
	}
g:
	f = 1
	h = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(l1)
	u = *(*int32)(unsafe.Add(b, _consts[1]))
	d = u + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	aa = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	Fn10157(m, a+2320, a+112, 724936, 5541072)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	j = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = n
	if j != 1 {
		goto e
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if L != 1 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.F64_lt(n, ab) != 0 {
		goto b
	}
f:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 2336
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	Fn10157(m, a+224, a+64, 721928, 5541144)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	Fn10157(m, a+208, a+48, 723760, 5541216)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = ac
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	V = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = V
	A = *(*int32)(unsafe.Add(b, uint32(a)+216))
	Fn10157(m, a+176, a+32, 724936, 5541288)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	Fn9166(m, a+2320, a+16, 724936, a, 5541360, 1)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
e:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	w = Fn10149(m, a+96, a+80)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto f
	}
	goto b
	goto b
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, h, d, e, y, f, g, z, i, j, k, A, B int32
	var C, l, D, E, F, G int32
	var c, H, I, J, K, n, o, L, N, p, O, P, q, Q, R, S int64
	var r, s, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, t, u, ah float64
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = y
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + z
	j = g & 65535
	k = j << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	ag = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ag
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn9881(m, l0, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(p+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto b
	}
e:
	m.G0 = b + 2352
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(af)
	goto g
d:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	Fn9162(m, b+224, b+176, 310448, 3646536)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	ah = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ah
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn10157(m, b+256, b+112, 376, 3646608)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn8763(m, b+208, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	s = 4688513293906608128
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn9218(m, b+240, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn9870(m, b+224, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto e
j:
	if p == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	C = Fn10003(m, b+128)
	a = m.M
	if C != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, e, f, w, x, d, y int32
	var g, z, A, B int32
	var c, h, C, D, E, F, G, H, i, I, J, K, L, j, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z int64
	var k, l, aa, ab, ac float64
	n = m.G0
	b = n - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(h+-1) {
		goto d
	}
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn10157(m, b+304, b+160, 513400, 4421112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	Fn10157(m, b+288, b+144, 514280, 4421184)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	aa = *(*float64)(unsafe.Add(a, uint32(f)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn10157(m, b+256, b+128, 513104, 4421256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn10157(m, b+240, b+112, 513144, 4421328)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+224, 2)
	a = m.M
	ac = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = e + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ab
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(y)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if g != 0 {
		goto f
	}
	z = Fn10115(m, 515368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(z)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn9394(m, b+192, b+96, 2312736, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	m.G0 = b + 2368
	return
a:
	return
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = Fn10113(m, s+4513, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	goto h
d:
	if h == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	q = Fn10003(m, b+176)
	a = m.M
	if q != 0 {
		goto e
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto g
}
func Fn939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, I, k, c, e, J, f, i, K, l, n int32
	var o, L, N, d, p, g, O, h, j, P, q, r, s, Q, R int32
	var t, u, v, S, T, w, U, V, W, X, Y, Z, x, y, aa, ab int64
	var ac, ad, ae, af, z, A, ag, ah int64
	var B, C, ai, aj, ak, al float64
	D = m.G0
	b = D - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	u = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn9906(m, b+176, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(w+-1) {
		goto h
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+176))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto c
	}
d:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto i
	}
	e = k
j:
	if e == 0 {
		f = k
		goto k
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = J
k:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[7])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + K
	n = i & 65535
	o = n << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	aj = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aj
l:
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn9881(m, b+144, b+64, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = c
m:
	p = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto n
	}
	g = p
o:
	if g == 0 {
		h = p
		goto p
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = O
p:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[8])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	q = d + P
	r = j & 65535
	s = r << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	al = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = al
g:
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9881(m, l0, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	d = I
	goto m
h:
	if w == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	H = Fn10003(m, b+96)
	a = m.M
	if H == 0 {
		goto d
	}
	goto c
i:
	e = base.I32_trunc_sat_f64_u(ai)
	goto j
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn9162(m, b+144, b+80, 227976, 3473304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
n:
	g = base.I32_trunc_sat_f64_u(ak)
	goto o
f:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn9162(m, b+144, b+32, 277632, 3473376)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, g, e, d, h, i, w, x, y, j, z, A, B int32
	var C, D, E int32
	var F, G, H, I float64
	var k, J, c, K, L, l, n, N, o, p, f, q, r, s, O, P int64
	var Q, R, S, T int64
	t = m.G0
	b = t - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = g + e
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + h
	F = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(h)
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn10157(m, b+288, b+152, 129072, 2730840)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -536561674247920
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674256632
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = -536561674252656
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -536561674252448
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -536561674252480
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn9895(m, b+272, b+136, b+120, b+104, 5, b+200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = G
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + y
	H = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = H
	n = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn10157(m, b+272, b+88, 129072, 2730912)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	q = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	Fn9870(m, b+272, b+72, b+56, b+40)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+272))
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = I
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = Fn10113(m, C+453, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(D)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == B {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn10004(m, l0, b+24, b+8)
	a = m.M
f:
	m.G0 = b + 2384
	return
a:
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto f
}
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, a, t, u, v, w, x, y, z, e, A, B, C, D int32
	var c, f, g, E, F, h, G, H, i, j, I, J, K, L, d, N int64
	var O, P, k, Q, R, S, l, n, T, U, V, W, X, Y, Z, aa int64
	var o, p, q, r, ab float64
	s = m.G0
	a = s - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(t-(a+352)) < 131073 {
		goto d
	}
	Fn8678(m, a+352)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	f = 4630122629401935872
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	Fn9906(m, a+336, a+192, a+176)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if 1 < uint64(h+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+336))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
e:
	d = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	N = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(l0))) = N
	if 1 < uint64(d+-1) {
		goto h
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+336))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
f:
	m.G0 = a + 2400
	return
a:
	return
c:
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	j = 4624070917402656768
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = j
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = I
	Fn9906(m, a+256, a+144, a+128)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = L
	goto e
g:
	if h == 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = H
	w = Fn10003(m, a+160)
	b = m.M
	if w != 0 {
		goto e
	}
	goto c
b:
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	e = z + l1
	ab = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = ab
	k = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	Fn10157(m, a+304, a+96, 376, 3611688)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	Fn8763(m, a+224, a+80)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	n = 4681558882860924928
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	T = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = W
	Fn9218(m, a+288, a+64, a+48, a+32)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn9881(m, l0, a+16, a)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
h:
	if d == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = P
	y = Fn10003(m, a+112)
	b = m.M
	if y != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, w, f, x, i, y, z, j, A, B, k, C int32
	var D, E int32
	var c, l, F, G, H, I, g, J, K, L, N, O, h, n, P, Q int64
	var d, o, p, R, S, q, T, U, r, e, V, W, X, Y, Z, aa int64
	var ab int64
	var ac, ad, ae float64
	s = m.G0
	b = s - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l == c {
		goto d
	}
	if l != 7 {
		goto e
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto d
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn10157(m, b+272, b+176, 134064, 2951736)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn10157(m, l0, b+160, 127048, 2951808)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f = base.I32_wrap_i64(J)
	if uint32(f+-80) < 12 {
		d = g
		goto b
	}
	if f == 72 {
		d = 0
		goto b
	}
	if f == 195 {
		d = 0
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn9115(m, b+256, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	Fn10116(m, b+128)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+256))
	i = base.I32_trunc_sat_f64_u(ad)
	h = *(*int64)(unsafe.Add(a, uint32(b)+264))
	n = h & 4294967295
	if n != 0 {
		goto f
	}
	if i == 0 {
		d = h
		goto b
	}
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn9207(m, b+240, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = base.B2i32(n == 0) | base.B2i32(i != 0)
	q = h
g:
	if q != 0 {
		goto h
	}
	if j == 0 {
		goto i
	}
h:
	Fn10117(m)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9116(m, b+208, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	k = B + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	ae = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ae
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn9870(m, b+208, b+48, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn10157(m, b+208, b, 133880, 2951880)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
		m.G0 = b + 2336
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn9878(m, b+240, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	q = d
	goto g
}
func Fn1551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, l, c, d, G, e, j, H, n, o, p, I, J int32
	var K, q, f, L, g, k, N, r, s, t, O, P int32
	var h, Q, R, S, T, u, v, i, w, x, U, V, y, W, X, Y int64
	var Z, aa, ab, z, A int64
	var ac, ad, B, C, ae, af float64
	D = m.G0
	b = D - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto h
	}
	d = l
i:
	if d == 0 {
		e = l
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = G
j:
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(j)>>16) != e {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + H
	o = j & 65535
	p = o << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	ad = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ad
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	w = 4688377779098484736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	x = 4688501749034516480
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn9876(m, l0, b+96, b+80, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(y+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto b
	}
e:
	m.G0 = b + 2256
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ac)
	goto i
d:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9162(m, b+160, b+112, 244760, 3118128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
b:
	q = 0
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto m
	}
	f = q
n:
	if f == 0 {
		g = q
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = L
o:
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[10])))
	if int32(uint32(k)>>16) != g {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + N
	s = k & 65535
	t = s << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	af = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = af
g:
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	P = Fn10129(m, b, 269744, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(P)
	goto e
l:
	if y == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	K = Fn10003(m, b+32)
	a = m.M
	if K != 0 {
		goto e
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(ae)
	goto n
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9162(m, b+160, b+16, 276920, 3118200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, h, l, f, n, o, d, x, y, z, p, A int32
	var B, C, D, E, F, G int32
	var g, H, I, e, J, i, q, K, L, j, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, c, ae, r, af, k, s, ag float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = base.I32_trunc_sat_f64_u(ad)
	f = h + l
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == w {
		goto g
	}
	c = float64(0)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto d
	}
	d = base.I32_trunc_sat_f64_u(c)
i:
	if 2147483646 < uint32(d) {
		goto e
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(x) <= uint32(d) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(y) <= uint32(d) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+z+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto j
	}
	k = base.F64_reinterpret_i64(e)
	j = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = k
k:
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn1711(m, b+144, l1, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = base.F64_add(c, float64(1))
	if base.F64_lt(s, base.F64_convert_i32_u(n)) != 0 {
		c = s
		goto h
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ag))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(E)
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto n
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2256
	return
a:
	return
d:
	if base.F64_gt(c, float64(0)) != 0 {
		goto p
	}
	o = 0
q:
	d = o
	goto i
p:
	o = -1
	goto q
e:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9290(m, b+160, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
b:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(l)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn9424(m, b+144, b+80, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	af = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = af
	j = L
	goto f
j:
	if e&4398046511104 == 0 {
		goto r
	}
	p = b + 144
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = ae
	i = J
s:
	if base.I32_wrap_i64(i) != 0 {
		k = r
		j = i
		goto f
	}
	goto b
r:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	i = int64(uint64(e)>>43) & 255
	goto s
l:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn9872(m, b+192, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
n:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto o
}
func Fn1757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, h, l, f, n, o, d, x, y, z, p, A int32
	var B, C, D, E, F, G int32
	var g, H, I, e, J, i, q, K, L, j, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, c, ae, r, af, k, s, ag float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = base.I32_trunc_sat_f64_u(ad)
	f = h + l
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == w {
		goto g
	}
	c = float64(0)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto d
	}
	d = base.I32_trunc_sat_f64_u(c)
i:
	if 2147483646 < uint32(d) {
		goto e
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(x) <= uint32(d) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(y) <= uint32(d) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+z+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto j
	}
	k = base.F64_reinterpret_i64(e)
	j = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = k
k:
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn1758(m, b+144, l1, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = base.F64_add(c, float64(1))
	if base.F64_lt(s, base.F64_convert_i32_u(n)) != 0 {
		c = s
		goto h
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ag))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(E)
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto n
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2256
	return
a:
	return
d:
	if base.F64_gt(c, float64(0)) != 0 {
		goto p
	}
	o = 0
q:
	d = o
	goto i
p:
	o = -1
	goto q
e:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9290(m, b+160, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
b:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(l)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn9424(m, b+144, b+80, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	af = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = af
	j = L
	goto f
j:
	if e&4398046511104 == 0 {
		goto r
	}
	p = b + 144
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = ae
	i = J
s:
	if base.I32_wrap_i64(i) != 0 {
		k = r
		j = i
		goto f
	}
	goto b
r:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	i = int64(uint64(e)>>43) & 255
	goto s
l:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn9872(m, b+192, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
n:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto o
}
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var t, a, u, v, w, x, y, g, z, A, h, B, C, i, e, D int32
	var E, c int32
	var d, F, G, H, I, J, K, j, k, L, N, l, O, P, n, Q int64
	var R, S, T, U, V, o, p, W, X, Y, Z, aa, ab, ac, ad int64
	var q, r, s, f float64
	t = m.G0
	a = t - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+304)) < 131073 {
		goto c
	}
	Fn8678(m, a+304)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = G
	Fn10157(m, a+288, a+192, 139696, 6153432)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	q = float64(0)
	x = Fn10129(m, a+176, 48096, 6)
	b = m.M
	if x == 0 {
		f = q
		goto d
	}
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	Fn10157(m, a+272, a+160, 139696, 6153504)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	k = 4676843077489393664
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j
	L = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	g = Fn10151(m, a+144, a+128)
	b = m.M
	if g != 2 {
		h = g
		goto e
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	n = 4676843077489393664
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	z = Fn9093(m, a+112, a+96)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
e:
	if h == 0 {
		f = q
		goto d
	}
	Q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn10157(m, a+208, a+80, 607976, 6153576)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	Fn10157(m, a+256, a+64, 607976, 6153648)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+272))
	o = *(*int64)(unsafe.Add(b, uint32(a)+264))
	s = *(*float64)(unsafe.Add(b, uint32(a)+256))
	p = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if p != 1 {
		goto f
	}
	c = base.B2i32(o == 1) & base.F64_eq(r, s)
b:
	f = base.F64_convert_i32_s(c)
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 2352
	return
a:
	return
f:
	i = base.I32_wrap_i64(o)
	e = base.I32_wrap_i64(p)
	if e&-129 != 67 {
		goto g
	}
	if i&-129 == 67 {
		W = *(*int64)(unsafe.Add(b, uint32(a)+280))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = W
		X = *(*int64)(unsafe.Add(b, uint32(a)+272))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
		Y = *(*int64)(unsafe.Add(b, uint32(a)+256))
		*(*int64)(unsafe.Add(b, uint32(a))) = Y
		Z = *(*int64)(unsafe.Add(b, uint32(a)+264))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
		D = Fn10130(m, a+16, a)
		b = m.M
		c = D
		goto b
	}
g:
	if e != i {
		c = 0
		goto b
	}
	if e == 4 {
		aa = *(*int64)(unsafe.Add(b, uint32(a)+280))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = aa
		ab = *(*int64)(unsafe.Add(b, uint32(a)+272))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
		ac = *(*int64)(unsafe.Add(b, uint32(a)+256))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = ac
		ad = *(*int64)(unsafe.Add(b, uint32(a)+264))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = ad
		E = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(E == 0)
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(s))
	goto b
}
func Fn1922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u, v, w int32
	var x, y int32
	var d, z, A, B, C, D, E, F, G, H, e, I, f, g, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, h int64
	var ag, ah float64
	i = m.G0
	b = i - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	Fn10157(m, b+272, b+240, 127168, 5835408)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn9876(m, b+256, b+224, b+208, b+192, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn10157(m, b+256, b+160, 127168, 5835480)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn10157(m, b+288, b+80, 724328, 5835552)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn9166(m, b+256, b+64, 724328, b+48, 5835624, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10157(m, b+256, b+32, 724344, 5835696)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	if u == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9166(m, b+256, b+16, 724344, b, 5835768, 1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2352
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u, v, w int32
	var x, y int32
	var d, z, A, B, C, D, E, F, G, H, e, I, f, g, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, h int64
	var ag, ah float64
	i = m.G0
	b = i - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	Fn10157(m, b+272, b+240, 127168, 5834976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn9876(m, b+256, b+224, b+208, b+192, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn10157(m, b+256, b+160, 127168, 5835048)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn10157(m, b+288, b+80, 724328, 5835120)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn9166(m, b+256, b+64, 724328, b+48, 5835192, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10157(m, b+256, b+32, 724344, 5835264)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	if u == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9166(m, b+256, b+16, 724344, b, 5835336, 1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2352
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, d, y, z, A, B int32
	var c, C, D, E, F, G, H, e, f, I, J, K, L, g, h, N int64
	var i, j, k, l, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var n int64
	var aa, ab float64
	o = m.G0
	b = o - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	Fn10157(m, b+336, b+224, 97528, 3591096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	s = Fn10129(m, b+208, 108440, 15)
	a = m.M
	if s != 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn10157(m, b+272, b+192, 97528, 3591168)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	u = Fn10129(m, b+176, 245024, 16)
	a = m.M
	if u == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	Fn10157(m, b+320, b+160, 3152, 3591240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn10157(m, b+304, b+144, 127048, 3591312)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if g == 0 {
		goto b
	}
	if g != 7 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l1)
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	d = x + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ab = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn10157(m, b+272, b+128, 376, 3591384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	Fn8763(m, b+256, b+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	l = 4688819645333897216
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn9218(m, b+288, b+96, b+80, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9876(m, b+272, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2400
	return
a:
	return
}
func Fn2102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, f, B, h, C, D, E, F, i, G, j, k, c int32
	var l, H, I int32
	var d, J, K, L, N, O, g, n, P, Q, R, S, T, U, e, o int64
	var p, V, W, q, r, X, Y, Z, aa, s, t, u, ab, ac, v, ad int64
	var ae, af int64
	var ag, ah, ai, aj, ak, w, x, al float64
	y = m.G0
	b = y - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_wrap_i64(J)
	if uint32(f+-80) < 12 {
		e = d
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
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn9115(m, b+240, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn10116(m, b+144)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+240))
	h = base.I32_trunc_sat_f64_u(ag)
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	n = g & 4294967295
	if n != 0 {
		goto d
	}
	if h == 0 {
		e = g
		goto b
	}
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn9207(m, b+224, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn9207(m, b+224, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+224))
	i = base.B2i32(n == 0) | base.B2i32(h != 0)
	s = g
	t = T
	w = ah
	u = U
	x = ai
e:
	if s != 0 {
		goto f
	}
	if i == 0 {
		goto g
	}
f:
	Fn10117(m)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn9116(m, b+224, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	j = 2
	Fn9120(m, l0, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = k + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if l != 0 {
		goto h
	}
	H = Fn10115(m, 677608)
	a = m.M
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(H)
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9394(m, b+224, b+16, 2433912, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	m.G0 = b + 2304
	return
a:
	return
b:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9878(m, b+224, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9878(m, b+224, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+224))
	i = 0
	s = e
	t = X
	w = aj
	u = aa
	x = ak
	goto e
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto i
}
func Fn2183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, o, p, d, q, r, s, t, u, v, w, x int32
	var c, y, e, f, g, z, A, B, h, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac int64
	var i, ad, j, k float64
	l = m.G0
	a = l - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+320)) < 131073 {
		goto c
	}
	Fn8678(m, a+320)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	y = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	e = y & 4294967167
	if e == 67 {
		goto e
	}
	i = float64(0)
f:
	*(*float64)(unsafe.Add(b, uint32(l0))) = i
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	if e != 67 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	d = p + l1
	ad = *(*float64)(unsafe.Add(b, uint32(d)+712))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = ad
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+720)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+288, a+192, 569488, 4488144)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+296))
	if r != 9 {
		goto h
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	Fn8778(m, a+208, a+112)
	b = m.M
	h = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if 1 < uint64(h+-1) {
		goto i
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+208))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto b
	}
d:
	V = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	Fn8800(m, a+256, a+16, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
j:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aa
k:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
g:
	m.G0 = a + 2368
	return
a:
	return
e:
	i = float64(1)
	goto f
h:
	N = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = O
	Fn10157(m, a+224, a+176, 97168, 6255384)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	Fn9870(m, a+272, a+160, a+144, a+128)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
b:
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	Fn10157(m, a+240, a+80, 97168, 4488216)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = L
	Fn9870(m, a+256, a+64, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
i:
	if h == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	s = Fn10003(m, a+96)
	b = m.M
	if s == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, d, z, A, B, C, D int32
	var g, h, E, F, G, H, I, J, f, K, L, N, O, P, Q, R int64
	var S, T, i, e, U, V, W, j, k, c, l, n, o, p, X, Y int64
	var Z, aa, q, r, ab float64
	s = m.G0
	b = s - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if E != h {
		goto g
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_lt(Z, float64(0)) == 0 {
		goto e
	}
d:
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	n = 4692135222647455744
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	p = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9125(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn10015(m, b)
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
e:
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	d = y + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = K
	aa = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = aa
	if 1 < uint64(f+-1) {
		goto h
	}
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn9873(m, b+240, b+160, b+144, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ab
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2432
	return
g:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	w = Fn10149(m, b+208, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto d
	}
	goto e
b:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 9218868437227405312
	goto f
h:
	if f == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	z = Fn10003(m, b+176)
	a = m.M
	if z != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn2553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, v, w, e, c, x, y, z, g, f, A, B, C, D int32
	var h, i, E, F, j, k, l, n, G, H, I, J, K, L, N, O int64
	var P, Q, o, p, R, S, q, r, T, U int64
	var d, s, t float64
	_ = x
	u = m.G0
	b = u - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+240)) < 131073 {
		goto e
	}
	Fn8678(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	d = *(*float64)(unsafe.Add(a, uint32(l5)))
	i = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if i != 1 {
		goto h
	}
	if base.F64_eq(d, float64(155)) != 0 {
		goto c
	}
	if base.F64_eq(d, float64(195)) != 0 {
		goto c
	}
	if base.F64_eq(d, float64(175)) != 0 {
		goto g
	}
a:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto i
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2288
	return
f:
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto j
	}
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
k:
	g = base.I32_wrap_i64(j)
	f = base.I32_wrap_i64(k)
	if f&-129 != 67 {
		goto l
	}
	if g&-129 == 67 {
		goto m
	}
l:
	if f != g {
		goto a
	}
	if f != 4 {
		goto n
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	A = Fn10146(m, b+144, b+128)
	a = m.M
	if A == 0 {
		goto d
	}
	goto a
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto o
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
g:
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn10157(m, b+224, b+160, 163968, 3793848)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if k != 1 {
		goto k
	}
	if j != 1 {
		goto a
	}
	if base.F64_eq(t, s) != 0 {
		goto d
	}
	goto a
h:
	e = base.I32_trunc_sat_f64_u(d)
	c = base.I32_wrap_i64(i)
	x = base.B2i32(c != 1)
	if c != 1 {
		goto p
	}
	if e == 155 {
		goto c
	}
p:
	if c != 1 {
		goto q
	}
	if e == 195 {
		goto c
	}
q:
	if c != 1 {
		goto a
	}
	if e != 175 {
		goto a
	}
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
n:
	if base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(s) {
		goto d
	}
	goto a
m:
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	B = Fn10130(m, b+112, b+96)
	a = m.M
	if B == 0 {
		goto a
	}
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn2573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, k, C, D, E, F, G, H, I, J, K, h, f int32
	var L, c, o, N, l, p, n, q, O, P, Q, e int32
	var i, r, s, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, t, g, ai, aj, ak, u, al int64
	var d, am, an, ao, v, w, j, x, ap, y float64
	_ = N
	z = m.G0
	b = z - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+176)) < 131073 {
		goto e
	}
	Fn8678(m, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(r)
	switch k {
	case 0:
		goto i
	case 1:
		d = float64(216)
		goto a
	case 2:
		goto j
	case 3:
		goto f
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
	if k == 67 {
		goto n
	}
	if k != 195 {
		goto f
	}
n:
	d = float64(2856)
a:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = d
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	C = Fn10129(m, b+96, 216, 6)
	a = m.M
	if C != 0 {
		goto o
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	D = Fn10129(m, b+64, 111656, 6)
	a = m.M
	if D == 0 {
		goto p
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn8719(m, b+128, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(am, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
d:
	m.G0 = b + 2224
	return
b:
	return
j:
	d = float64(96584)
	goto a
f:
	d = float64(111656)
	goto a
k:
	d = float64(96632)
	goto a
l:
	d = float64(96616)
	goto a
m:
	d = float64(96600)
	goto a
i:
	d = float64(536)
	goto a
o:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	h = b + 128
	f = b + 80
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	t = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if t == 1 {
		goto r
	}
	v = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = v
	if t != 1 {
		goto t
	}
	w = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	o = Fn10151(m, c+16, c)
	a = m.M
	if o != 2 {
		e = o
		goto c
	}
	N = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = w
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	u = g
x:
	l = base.I32_wrap_i64(u)
	p = l & -129
	if p != 67 {
		goto g
	}
	if l != 1 {
		goto g
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto h
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	x = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = x
t:
	m.G0 = c + 32
	ap = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ap, float64(0)) != 0 {
		goto A
	}
	y = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = y
	al = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	goto d
p:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto d
q:
	if r&4294967295 != 7 {
		goto C
	}
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto d
	}
C:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Fn8763(m, b+112, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn9364(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I != 7 {
		goto D
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if G == base.I32_trunc_sat_f64_u(ao) {
		goto E
	}
D:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	Fn10157(m, b+160, b+16, 80, 5678160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn10157(m, b+144, b, 368, 5678232)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto d
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4682409355105009664
	goto d
r:
	v = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(w))
	goto v
h:
	q = base.I32_trunc_sat_f64_u(j)
	if q != 0 {
		goto F
	}
	e = 1
	goto c
g:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if p != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto h
w:
	u = 1
	goto x
F:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+q)))
	e = base.B2i32(Q == O)
	goto c
y:
	x = float64(0)
	goto z
A:
	y = float64(432352)
	goto B
}
func Fn2585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, u, v, g, c, w, h, x, y, z, A, B, C int32
	var D, i, j, E, F float64
	var k, l, G, n, o, d, H, I, J, K, p, L, N, e, q, O int64
	var P, Q, R, S, T, U, f, r, V, W, X, Y, Z, aa, ab, ac int64
	var ad, s int64
	t = m.G0
	b = t - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = g + l1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + w
	D = *(*float64)(unsafe.Add(a, uint32(h)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	Fn10157(m, b+368, b+240, 6328, 2724360)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 4681586370651619328
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	Fn9876(m, b+336, b+224, b+208, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(p+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+336))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto c
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = F
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn9933(m, b+272, b+64, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
h:
	m.G0 = b + 2448
	return
a:
	return
c:
	E = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = E
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn9933(m, b+272, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
e:
	if p == 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	z = Fn10003(m, b+160)
	a = m.M
	if z == 0 {
		goto d
	}
	goto c
g:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto h
}
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var o, f, F, g, i, G, p, q, r, H, I, J, K int32
	var s, L, N, O, P, t, u, v, w, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x int64
	var ai, aj, ak, al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[16])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[17])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn10157(m, b+176, b+48, 141216, 3947064)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 241168, 3946920)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9162(m, b+160, b+64, 443768, 3946992)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn3114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, j, c, d, F, e, h, G, k, l, n, H int32
	var I, o, f, J, g, i, K, p, q, r, L, N int32
	var s, O, P, Q, R, S, T, t, u, v, w, U, V, W, X, Y int64
	var Z, aa, ab, x, y, z, A, ac, ad, ae, af int64
	var ag, ah, ai, aj float64
	B = m.G0
	b = B - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn9907(m, b+224, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[18])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + G
	l = h & 65535
	n = l << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	ah = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ah
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn9876(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[19])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + K
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aj = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aj
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	z = 4681610559907430400
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	Fn9876(m, b+208, b+48, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ag)
	goto g
c:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn9162(m, b+208, b+144, 277760, 3132240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ai)
	goto k
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn9162(m, b+208, b+64, 244464, 3132312)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, n, c, e, E, f, j, F, o, p, q, G, H int32
	var I, J, K, r, d, L, g, k, N, s, t, u, v, O, P int32
	var h, Q, R, S, T, w, x, U, V, W, X, i, Y, Z, y, aa int64
	var z, ab, ac, ad, ae, A int64
	var af, ag, l, ah, ai float64
	B = m.G0
	b = B - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = E
j:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[20])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + F
	p = j & 65535
	q = p << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = R
	ag = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ag
k:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn10157(m, b+144, b+96, 216864, 3547536)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9881(m, b+176, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9881(m, b+2240, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	switch base.I32_wrap_i64(y) {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
n:
	m.G0 = b + 2256
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(af)
	goto i
d:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9162(m, b+2240, b+112, 245536, 3547464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto o
	}
	r = 0
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa == 7 {
		goto p
	}
	d = r
q:
	if d == 0 {
		g = r
		goto r
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = L
r:
	if g == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(k)>>16) != g {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	N = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	s = c + N
	t = k & 65535
	u = 3
	v = t << (uint(u) % 32)
	ai = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(s+v+k&65528)+8)) = ai
	*(*uint8)(unsafe.Add(a, uint32(s+t+v&524224))) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < uint32(u) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto n
l:
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto e
	}
	goto f
m:
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto f
	}
	goto e
o:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = base.I32_trunc_sat_f64_u(ah)
	goto q
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9166(m, b+2240, b+16, 245536, b, 3547608, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var o, f, F, g, i, G, p, q, r, H, I, J, K int32
	var s, L, N, O, P, t, u, v, w, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x int64
	var ai, aj, ak, al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[22])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[23])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn10157(m, b+176, b+48, 141216, 3914736)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 241168, 3914592)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9162(m, b+160, b+64, 443768, 3914664)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn3498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, e, d, B, C, D, E, F, G, H, j, k, l int32
	var c, n, o, I, J int32
	var p, q, r, K, L, s, N, t, u, O, P, v, Q, w, R, S int64
	var f, T, g, x, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, h, ae, i, af float64
	y = m.G0
	b = y - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	X = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	Y = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Y
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn3494(m, b+240, B, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Z
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn10157(m, b+224, b+80, 111736, 4619616)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+224))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn3492(m, b+192, E, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+192))
	ac = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ac
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn10157(m, b+176, b+48, 214592, 4619688)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if w == 0 {
		goto b
	}
	if w != 7 {
		goto e
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto b
	}
e:
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn10157(m, b+144, b+32, 128032, 4619760)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if f != 7 {
		g = f
		i = h
		goto d
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		g = f
		i = h
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	k = e + j
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
	ae = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	g = T
	i = ae
d:
	l = 5
	Fn9120(m, l0, l)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(P)
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693384474015039488
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ab
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if o != 0 {
		goto f
	}
	I = Fn10115(m, 615480)
	a = m.M
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(I)
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9394(m, b+144, b+16, 2371992, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	m.G0 = b + 2304
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto g
}
func Fn3965(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, i, c, d, w, e, f, x, j, k, l, y, z int32
	var A, B, C, D, g, E, F int32
	var n, G, H, I, J, h, K, L, N, o, O, P, Q, p, q, r int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, s int64
	var ad, ae, af, ag, ah float64
	t = m.G0
	b = t - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 7 {
		goto f
	}
	d = i
g:
	if d == 0 {
		e = i
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
h:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + x
	k = f & 65535
	l = k << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	ae = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ae
i:
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	if h == 0 {
		goto d
	}
	if h != 7 {
		goto j
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto d
	}
j:
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn10157(m, b+176, b+112, 263232, 3270120)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	if base.I32_wrap_i64(o) != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	ag = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ag))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(A)
	g = b + 208
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	ah = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_add(ah, float64(-1))
l:
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9873(m, b+160, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ad)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	Fn9162(m, b+192, b+128, 245536, 3270048)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
d:
	Fn10017(m, 42, 96968)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn9872(m, b+208, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if base.I32_wrap_i64(p) != 4 {
		goto m
	}
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn9070(m, b+160, 1, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	goto l
m:
	if p == 1 {
		g = b + 208
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn9067(m, b+160, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = b + 160
	goto e
}
func Fn4390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, e, d, c, f, g, v, w, x, y, h, z, A int32
	var B, C, D, E, F, G, H, I int32
	var i, j, k, l, J, n, o, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, X, Y, Z, p, q, aa, ab, ac, ad, r int64
	var ae, af, ag, ah float64
	s = m.G0
	b = s - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = af
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = e + f
	ag = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ag
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	Fn10157(m, b+208, b+160, 127168, 5582760)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9876(m, b+176, b+144, b+128, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn10157(m, b+240, b+80, 721928, 5582832)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = e + y
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	ah = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ah
	z = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if z == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn9166(m, b+192, b+64, 137896, b+48, 5582904, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10157(m, b+176, b+32, 721928, 5582976)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = Fn10113(m, D+6215, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if F == C {
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9166(m, b+176, b+16, 244040, b, 5583552, 1)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2304
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, d, v, w, x, y, z, A, B int32
	var C, D int32
	var c, E, F, G, H, I, J, e, f, i, K, j, L, N, O, P int64
	var Q, R, S, T, U, k, V, W, X, Y, Z, l int64
	var g, h, aa, n, ab, ac float64
	o = m.G0
	a = o - 2336
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+272)) < 131073 {
		goto c
	}
	Fn8678(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	Fn10157(m, a+256, a+160, 721928, 5536824)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	Fn10157(m, a+240, a+144, 723760, 5536896)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	Fn10157(m, a+2320, a+128, 725136, 5536968)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if e == 0 {
		goto g
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if e != 7 {
		f = e
		h = g
		goto d
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		f = e
		h = g
		goto d
	}
g:
	f = 1
	h = math.Float64frombits(uint64(0xfff0000000000000))
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(l1)
	u = *(*int32)(unsafe.Add(b, _consts[1]))
	d = u + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	aa = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	Fn10157(m, a+2320, a+112, 725136, 5537040)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	j = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = n
	if j != 1 {
		goto e
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if L != 1 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.F64_gt(n, ab) != 0 {
		goto b
	}
f:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 2336
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	Fn10157(m, a+224, a+64, 721928, 5537112)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	Fn10157(m, a+208, a+48, 723760, 5537184)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = ac
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	V = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = V
	A = *(*int32)(unsafe.Add(b, uint32(a)+216))
	Fn10157(m, a+176, a+32, 725136, 5537256)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	Fn9166(m, a+2320, a+16, 725136, a, 5537328, 1)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
e:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	w = Fn10149(m, a+96, a+80)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto f
	}
	goto b
	goto b
}
func Fn4635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, h, d, e, f, y, i, z, A, B, C, D, E int32
	var F, G, c, j, k, H, I, J int32
	var K, L, l, N, O, P, n, o, Q, R, S, T, U, V, W, X int64
	var p, g, Y, q, r, s, t, u int64
	var Z, aa, ab, ac float64
	v = m.G0
	b = v - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	h = 2
	d = Fn10114(m, l1, h)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	Fn9120(m, b+256, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = e + base.I32_trunc_sat_f64_u(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if i != 0 {
		goto c
	}
	z = Fn10115(m, 214936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(z)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9394(m, b+240, b+144, 2191848, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9304(m, b+240, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = Fn10113(m, D+1174, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F == C {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn9166(m, b+272, b+64, 6328, b+48, 2937192, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	c = e + d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(j)
	k = e + j
	p = int64(*(*uint8)(unsafe.Add(a, uint32(k)+160)))
	aa = *(*float64)(unsafe.Add(a, uint32(k)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9881(m, b+192, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+192))
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ab
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	r = 4683544600860688384
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn8806(m, b+192, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+192))
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ac
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2336
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(i)
	goto d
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
func Fn4728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, k, c, d, C, e, i, D, l, n, o, E int32
	var F, p, G, q, f, H, g, j, I, r, s, t, J, K, L int32
	var h, N, O, P, Q, R, S, T, U, u, V, W, X, Y, Z, v int64
	var w, aa, ab, ac, ad, ae, af, ag, ah, x int64
	var ai, aj, ak, al, am float64
	y = m.G0
	b = y - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	B = Fn10129(m, b+128, 210600, 1)
	a = m.M
	if B == 0 {
		goto f
	}
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if P == 7 {
		goto g
	}
	d = k
h:
	if d == 0 {
		e = k
		goto i
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
i:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + D
	n = i & 65535
	o = n << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	aj = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aj
j:
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	F = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	p = c + F
	ak = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ak
	u = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	Fn10157(m, b+192, b+96, 276048, 3135552)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if W == 7 {
		goto k
	}
	f = q
l:
	if f == 0 {
		g = q
		goto m
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = H
m:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + I
	s = j & 65535
	t = s << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	am = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = am
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn10157(m, b+160, b+64, 262944, 3135696)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn9876(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2288
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(ai)
	goto h
c:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn9162(m, b+208, b+112, 245448, 3135480)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(al)
	goto l
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn9162(m, b+144, b+80, 245536, 3135624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, d, v, w, x, y, z, A, B int32
	var C, D int32
	var c, E, F, G, H, I, J, e, f, i, K, j, L, N, O, P int64
	var Q, R, S, T, U, k, V, W, X, Y, Z, l int64
	var g, h, aa, n, ab, ac float64
	o = m.G0
	a = o - 2336
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+272)) < 131073 {
		goto c
	}
	Fn8678(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	Fn10157(m, a+256, a+160, 721928, 5534880)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	Fn10157(m, a+240, a+144, 723760, 5534952)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	Fn10157(m, a+2320, a+128, 724936, 5535024)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if e == 0 {
		goto g
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if e != 7 {
		f = e
		h = g
		goto d
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		f = e
		h = g
		goto d
	}
g:
	f = 1
	h = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(l1)
	u = *(*int32)(unsafe.Add(b, _consts[1]))
	d = u + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	aa = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	Fn10157(m, a+2320, a+112, 724936, 5535096)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	j = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = n
	if j != 1 {
		goto e
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if L != 1 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.F64_lt(n, ab) != 0 {
		goto b
	}
f:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 2336
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	Fn10157(m, a+224, a+64, 721928, 5535168)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	Fn10157(m, a+208, a+48, 723760, 5535240)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = ac
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	V = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = V
	A = *(*int32)(unsafe.Add(b, uint32(a)+216))
	Fn10157(m, a+176, a+32, 724936, 5535312)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	Fn9166(m, a+2320, a+16, 724936, a, 5535384, 1)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
e:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	w = Fn10149(m, a+96, a+80)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto f
	}
	goto b
	goto b
}
func Fn4995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, e, d, c, f, g, v, w, x, y, h, z, A int32
	var B, C, D, E, F, G, H, I int32
	var i, j, k, l, J, n, o, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, X, Y, Z, p, q, aa, ab, ac, ad, r int64
	var ae, af, ag, ah float64
	s = m.G0
	b = s - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = af
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = e + f
	ag = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ag
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	Fn10157(m, b+208, b+160, 127168, 5583624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9876(m, b+176, b+144, b+128, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn10157(m, b+240, b+80, 721928, 5583696)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = e + y
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	ah = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ah
	z = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if z == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn9166(m, b+192, b+64, 137896, b+48, 5583768, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10157(m, b+176, b+32, 721928, 5583840)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = Fn10113(m, D+6217, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if F == C {
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9166(m, b+176, b+16, 244040, b, 5584560, 1)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2304
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, c, z, A, B, C, D int32
	var d, E, k, l, e, n, o, F, G, H, I, J, K, L, N, p int64
	var O, P, f, q, r, Q, R, S, T, U, V, W, X, g, h int64
	var Y, s, Z, aa, t, u, ab, ac, j, i float64
	v = m.G0
	b = v - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = y + l1
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = k
	s = Y
f:
	Z = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = Z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aa
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	Fn9876(m, b+320, b+192, b+176, b+160, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	Fn9886(m, b+240, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(p+-1) {
		goto g
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+240))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto b
	}
d:
	m.G0 = b + 2416
	return
a:
	return
b:
	ab = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ab
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	ac = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn9876(m, b+272, b+80, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9900(m, b+208, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if g == 0 {
		goto h
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if g != 7 {
		i = j
		h = g
		goto e
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		i = j
		h = g
		goto e
	}
h:
	i = s
	h = l
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	l = h
	s = i
	goto f
g:
	if p == 0 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	B = Fn10003(m, b+96)
	a = m.M
	if B == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, f, s, t, u, v, g, w, x, y int32
	var c, z, A, B, C, h, d, D, E, F, G, H, I, J, K, L int64
	var N, e, O, P, Q, R, S, T, U, V, W, i, j, k int64
	var X, Y float64
	l = m.G0
	b = l - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn10157(m, b+352, b+176, 139696, 4673256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	q = Fn10129(m, b+160, 102208, 10)
	a = m.M
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	f = r + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	X = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = X
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn9870(m, l0, b+144, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = b + 2416
	return
a:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn10157(m, b+336, b+96, 139696, 4673328)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	u = Fn10129(m, b+80, 597280, 4)
	a = m.M
	if u != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4676634170280116224
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	g = v + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	Y = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = Y
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn10157(m, b+320, b+64, 594416, 4673400)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	Fn9870(m, b+304, b+48, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if S&4294967167 != 67 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
d:
	i = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	Fn10143(m, l0, 3, b+192)
	a = m.M
	goto c
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn9072(m, b+240, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, h, i, e, f, y, c, j, z, A, B, C, D int32
	var E, F, k, g, G, l, H, I, J, K int32
	var d, n, L, N, O, P, Q, o, R, S, T, U, V, W, X, Y int64
	var p, q, Z, aa, r, ab, ac, ad, ae, af, ag, ah, ai, aj, s int64
	var ak, al, t, u, am float64
	v = m.G0
	b = v - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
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
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + l1
	ak = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ak
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	e = b + 256
	f = b + 200
	y = m.G0
	c = y - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 6 {
		goto f
	}
	if j != 33 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	Fn8721(m, c+32, c+16)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	Fn8779(m, e, c)
	a = m.M
c:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(o+-1) {
		goto h
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+256))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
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
f:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(al))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[43]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(B)>>4) & 1)
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto c
d:
	Fn9120(m, b+320, 4)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn10157(m, b+304, b+168, 376, 5269560)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn9306(m, b+240, b+152, b+136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -2251799813685248
	p = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn9895(m, b+288, b+120, b+104, b+88, 0, b+232)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 2
	Fn9120(m, b+272, k)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = h + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(G)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if l != 0 {
		goto i
	}
	H = Fn10115(m, 693320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = base.F64_convert_i32_u(H)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn9394(m, b+240, b+72, 2455368, b+56)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn5620(m, b+240, b+40, b+24, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2400
	return
h:
	if o == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	C = Fn10003(m, b+184)
	a = m.M
	if C == 0 {
		goto e
	}
	goto d
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto j
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, d, v, w, x, y, z, A int32
	var B int32
	var C, D, e, f, g, E, F float64
	var h, i, G, j, H, I, J, K, L, k, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, l, n, Z, aa, ab, ac int64
	o = m.G0
	b = o - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l1)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn10157(m, b+272, b+160, 569672, 4489296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = D
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(k+-1) {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto d
	}
e:
	Fn5927(m, b+304, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn5930(m, b+176, l1, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn10015(m, b)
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
d:
	g = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = g
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(d)
	Fn5927(m, b+224, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d&127 != 67 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if P&4294967167 != 67 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn10122(m, b+192, b+48, b+32)
	a = m.M
i:
	F = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = F
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, l1)
	a = m.M
f:
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147872856637440
	Fn10056(m, l1)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2368
	return
g:
	if k == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	u = Fn10003(m, b+96)
	a = m.M
	if u == 0 {
		goto e
	}
	goto d
b:
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9559(m, b+192, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
h:
	if d != 1 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if U != 1 {
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(w)
	E = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(g, E)
	goto f
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, d, v, w, x, y, z, A int32
	var B int32
	var C, D, e, f, g, E, F float64
	var h, i, G, j, H, I, J, K, L, k, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, l, n, Z, aa, ab, ac int64
	o = m.G0
	b = o - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l1)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn10157(m, b+272, b+160, 569672, 4489584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = D
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(k+-1) {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto d
	}
e:
	Fn5927(m, b+304, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn5930(m, b+176, l1, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn10015(m, b)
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
d:
	g = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = g
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(d)
	Fn5927(m, b+224, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d&127 != 67 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if P&4294967167 != 67 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn10122(m, b+192, b+48, b+32)
	a = m.M
i:
	F = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = F
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, l1)
	a = m.M
f:
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693148285173497856
	Fn10056(m, l1)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2368
	return
g:
	if k == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	u = Fn10003(m, b+96)
	a = m.M
	if u == 0 {
		goto e
	}
	goto d
b:
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9559(m, b+192, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
h:
	if d != 1 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if U != 1 {
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(w)
	E = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(g, E)
	goto f
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, d, v, w, x, y, z, A int32
	var B int32
	var C, D, e, f, g, E, F float64
	var h, i, G, j, H, I, J, K, L, k, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, l, n, Z, aa, ab, ac int64
	o = m.G0
	b = o - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l1)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn10157(m, b+272, b+160, 569688, 4489728)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = D
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(k+-1) {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto d
	}
e:
	Fn5927(m, b+304, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn5930(m, b+176, l1, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn10015(m, b)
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
d:
	g = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = g
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(d)
	Fn5927(m, b+224, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d&127 != 67 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if P&4294967167 != 67 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn10122(m, b+192, b+48, b+32)
	a = m.M
i:
	F = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = F
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, l1)
	a = m.M
f:
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693148560051404800
	Fn10056(m, l1)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2368
	return
g:
	if k == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	u = Fn10003(m, b+96)
	a = m.M
	if u == 0 {
		goto e
	}
	goto d
b:
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9559(m, b+192, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
h:
	if d != 1 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if U != 1 {
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(w)
	E = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(g, E)
	goto f
}
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var o, a, p, q, r, e, s, t, u, v, w, x int32
	var c, f, y, z, d, g, h, A, B, i, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var j, k, l, n float64
	o = m.G0
	a = o - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(f+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(b, uint32(l3)))
	k = float64(0)
	e = base.F64_gt(j, k) | base.F64_lt(j, k)
g:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_s(e)
	if e == 0 {
		goto c
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	h = 4682441790698029056
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	Fn9329(m, a+288, a+176, a+160)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	Fn8778(m, a+208, a+144)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if 1 < uint64(i+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+208))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
e:
	N = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	Fn8800(m, a+272, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	R = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = S
c:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if x == 0 {
		goto j
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	Fn10004(m, l0, a+16, a)
	b = m.M
k:
	m.G0 = a + 2368
	return
a:
	return
f:
	if f == 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+312)) = 2
		*(*int64)(unsafe.Add(b, uint32(a)+304)) = 0
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	r = Fn10003(m, a+192)
	b = m.M
	e = r
	goto g
d:
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	Fn10157(m, a+256, a+112, 97168, 2692176)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = L
	Fn9870(m, a+272, a+96, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
h:
	if i == 0 {
		goto e
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	t = Fn10003(m, a+128)
	b = m.M
	if t == 0 {
		goto e
	}
	goto d
j:
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(l0))) = Y
	goto k
}
func Fn6105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, e, x, y, z, A, B int32
	var c, C, D, E, f, F, G, g, H, I, J, K, L, N, h, i int64
	var j, k, d, l, n, O, P, Q, R, S, T, U, V int64
	var W, o, p, X float64
	q = m.G0
	a = q - 2416
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+352)) < 131073 {
		goto c
	}
	Fn8678(m, a+352)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	t = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if t != 0 {
		goto e
	}
	Fn9120(m, a+2400, 2)
	b = m.M
	W = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	C = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = C
	*(*float64)(unsafe.Add(b, uint32(l3))) = W
e:
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = E
	Fn6092(m, a+2400, a+160)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if 1 < uint64(f+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto b
	}
g:
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = V
	Fn6106(m, l0, l1, a+128, a+112)
	b = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = a + 2416
		return
	}
a:
	return
b:
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	e = w + l1
	X = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = X
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	H = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = H
	Fn10157(m, a+320, a+96, 368, 5434008)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if I&4294967167 != 67 {
		goto h
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = K
d:
	h = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4694349158029459456
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4694349913943703552
	Fn10143(m, a+304, 3, a+240)
	b = m.M
	k = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	n = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	O = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Fn9125(m, a+224, a+64, a+48, a+32, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	Fn10015(m, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if f == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	v = Fn10003(m, a+144)
	b = m.M
	if v != 0 {
		goto g
	}
	goto b
h:
	L = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	Fn9072(m, a+288, a+80)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, h, i, r, c, s, t, u, d, v, w, x, y int32
	var z, A, B, C, D, E float64
	var j, k, e, F, G, H, I, f, J, K, L, N, g, l, n, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af int64
	o = m.G0
	b = o - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + l1
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	c = h + r
	z = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = A
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn9876(m, b+416, b+256, b+240, b+224, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn9870(m, b+400, b+192, b+176, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	d = h + u
	B = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = B
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	C = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = C
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn10157(m, b+336, b+80, 443768, 6045936)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9870(m, b+320, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aa != 1 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if ab != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	D = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(D, E)
d:
	m.G0 = b + 2512
	return
a:
	return
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9558(m, l0, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, f, B, h, C, D, E, F, i, G, j, k, c int32
	var l, H, I int32
	var d, J, K, L, N, O, g, n, P, Q, R, S, T, U, e, o int64
	var p, V, W, q, r, X, Y, Z, aa, s, t, u, ab, ac, v, ad int64
	var ae, af int64
	var ag, ah, ai, aj, ak, w, x, al float64
	y = m.G0
	b = y - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_wrap_i64(J)
	if uint32(f+-80) < 12 {
		e = d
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
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn9115(m, b+240, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn10116(m, b+144)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+240))
	h = base.I32_trunc_sat_f64_u(ag)
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	n = g & 4294967295
	if n != 0 {
		goto d
	}
	if h == 0 {
		e = g
		goto b
	}
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn9207(m, b+224, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn9207(m, b+224, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+224))
	i = base.B2i32(n == 0) | base.B2i32(h != 0)
	s = g
	t = T
	w = ah
	u = U
	x = ai
e:
	if s != 0 {
		goto f
	}
	if i == 0 {
		goto g
	}
f:
	Fn10117(m)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn9116(m, b+224, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	j = 2
	Fn9120(m, l0, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = k + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	if l != 0 {
		goto h
	}
	H = Fn10115(m, 677640)
	a = m.M
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(H)
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9394(m, b+224, b+16, 2433984, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	m.G0 = b + 2304
	return
a:
	return
b:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9878(m, b+224, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9878(m, b+224, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+224))
	i = 0
	s = e
	t = X
	w = aj
	u = aa
	x = ak
	goto e
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto i
}
func Fn6725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, e, d, c, u, h, v, w, x, i, y, z, A int32
	var B, C, D, E int32
	var j, k, l, n, F, G, H, I, J, K, L, N, O, o, P, f int64
	var g, Q, R, S, T, U, V, W, X, p, Y, Z, aa, ab, q int64
	var ac, ad, ae, af, ag float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ac
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ad
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = e + u
	ae = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	Fn10157(m, b+240, b+192, 127168, 5838648)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn9876(m, b+224, b+176, b+160, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e + x
	af = *(*float64)(unsafe.Add(a, uint32(i)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = af
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn10157(m, b+208, b+112, 127168, 5838720)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn9876(m, b+208, b+96, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn10157(m, b+208, b+32, 721928, 5838792)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ag
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = Fn10113(m, B+7132, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(C)
	if base.I32_wrap_i64(p) != 0 {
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
e:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn9166(m, b+224, b+16, 244040, b, 5840664, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2320
	return
}
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, c, d, g, i, j, k, l, n, C, o, p, e int32
	var D, q, E, F, G, r, f, H, s, I, J int32
	var K, L, N, O, t, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var u, aa, ab, ac int64
	var ad, ae, h, af, v, w, x, y, ag float64
	z = m.G0
	b = z - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = 2
	i = Fn10106(m, c, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+i))) = c
	j = Fn10106(m, c, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = c
	k = Fn10106(m, c, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	l = Fn10106(m, c, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+l))) = c
	n = Fn10106(m, c, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+n))) = c
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn10157(m, b+224, b+128, 217536, 4110072)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+224))
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	o = d + l1
	ae = *(*float64)(unsafe.Add(a, uint32(o)+488))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(o)+496)))
	h = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	p = 5
	Fn9120(m, b+192, p)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	e = d + base.I32_trunc_sat_f64_u(af)
	D = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = 1212696648
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = h
	v = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = v
	w = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = w
	x = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = x
	y = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = y
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if q != 0 {
		goto c
	}
	E = Fn10115(m, 458544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(E)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn9394(m, b+160, b+112, 2271984, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9876(m, b+160, b+80, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 5
	Fn9120(m, l0, r)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = d + base.I32_trunc_sat_f64_u(ag)
	H = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = 1212696648
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = v
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = w
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = x
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = y
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if s != 0 {
		goto e
	}
	I = Fn10115(m, 458600)
	a = m.M
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(I)
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn9394(m, b+160, b+16, 2272056, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	m.G0 = b + 2288
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto f
}
func Fn6976(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, k, c, e, E, f, i, F, l, n, o, G, p int32
	var g, H, h, j, I, q, r, s, J, K, L, t, u, v, d, N int32
	var w, O, P, Q int32
	var x, R, S, T, U, V, W, X, Y, Z, y, aa, ab, ac, z, A int64
	var ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an float64
	B = m.G0
	b = B - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto e
	}
	e = k
f:
	if e == 0 {
		f = k
		goto g
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = E
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[56])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + F
	n = i & 65535
	o = n << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	ak = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ak
h:
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	p = 0
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto i
	}
	g = p
j:
	if g == 0 {
		h = p
		goto k
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = H
k:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[57])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + I
	r = j & 65535
	s = r << 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	t = q + s + j&65528 + 8
	u = J
l:
	am = *(*float64)(unsafe.Add(a, uint32(t)))
	v = 2
	Fn9120(m, b+176, v)
	a = m.M
	an = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = c + base.I32_trunc_sat_f64_u(an)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4693247516097904640
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if w != 0 {
		goto m
	}
	O = Fn10115(m, 902208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(O)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9394(m, b+160, b+80, 2618880, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
n:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = 4695997394678972416
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(aj)
	goto f
c:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn9162(m, b+160, b+112, 641656, 6188496)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	g = base.I32_trunc_sat_f64_u(al)
	goto j
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	Fn9162(m, b+160, b+96, 641680, 6188568)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	t = b + 160
	u = L
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto n
}
func Fn7084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var s, b, t, u, e, h, v, g, w, i, c, x, j, y, z, A int32
	var B int32
	var d, k, C, l, D, E, F, n, G, H, I, J, K, f, o, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, p, q, r, aa, ab float64
	s = m.G0
	b = s - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	h = e + l1
	Z = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Z
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	Fn10157(m, b+288, b+176, 6328, 2904792)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = Fn10106(m, 0, 2)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(l+-1) {
		goto d
	}
	p = *(*float64)(unsafe.Add(a, uint32(l7)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	r = float64(134216)
f:
	aa = *(*float64)(unsafe.Add(a, uint32(l6)))
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	i = 2
	Fn9120(m, b+272, i)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = e + base.I32_trunc_sat_f64_u(ab)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if j != 0 {
		goto g
	}
	y = Fn10115(m, 208192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(y)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn9394(m, b+208, b+144, 2186880, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn10112(m, g, 0, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9933(m, b+240, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2368
	return
a:
	return
b:
	r = float64(134200)
	goto f
d:
	if l == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	w = Fn10003(m, b+160)
	a = m.M
	if w != 0 {
		goto e
	}
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto h
i:
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto j
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, g, e, f, t, c, h, u, v, w, x, y int32
	var z, A, B, C, D, E, F int32
	var d, i, G, H, I, J, K, j, L, N, O, P, Q, R, S, T int64
	var k, l, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al int64
	var am, an, n, o float64
	p = m.G0
	b = p - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	g = s + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))))
	am = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	e = b + 272
	f = b + 232
	t = m.G0
	c = t - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 6 {
		goto f
	}
	if h != 33 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	Fn8721(m, c+32, c+16)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	Fn8779(m, e, c)
	a = m.M
c:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(j+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(an))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[43]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(w)>>4) & 1)
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto c
d:
	Fn9120(m, b+304, 4)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn10157(m, b+288, b+200, 376, 5441568)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn9306(m, b+256, b+184, b+168)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = -2251799813685248
	k = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	Fn9895(m, b+352, b+152, b+136, b+120, 0, b+248)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	Fn7117(m, b+256, l1, b+104, b+88)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	Fn10157(m, b+336, b+72, 712168, 5453664)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn9881(m, b+320, b+56, b+40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn10004(m, l0, b+24, b+8)
	a = m.M
j:
	m.G0 = b + 2416
	return
h:
	if j == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	x = Fn10003(m, b+216)
	a = m.M
	if x == 0 {
		goto e
	}
	goto d
i:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto j
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, d, g, e, v, j, h, w, x, y, z, A, k int32
	var B, f, C, l, D, E, F, G int32
	var c, n, H, I, J, K, L, N, O, P, o, Q, R, S, p, T int64
	var U, q, V, W, X, Y, Z, aa, ab, ac int64
	var ad, i, r, ae, af float64
	s = m.G0
	b = s - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ad
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto e
	}
	Fn10056(m, g)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = d + v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	i = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto f
	}
	r = float64(0)
	if base.F64_gt(i, r)|base.F64_lt(i, r) != 1 {
		goto b
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = Fn10113(m, y+4422, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(z)
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + A
	ae = *(*float64)(unsafe.Add(a, uint32(k)+88))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+96)))
	Fn9120(m, b+208, 2)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = d + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ae
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if l != 0 {
		goto h
	}
	D = Fn10115(m, 509712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(D)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn9394(m, b+2288, b+128, 2309208, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	q = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn9304(m, b+192, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2304
	return
a:
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
f:
	if h&255 == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	w = Fn10003(m, b+144)
	a = m.M
	if w != 0 {
		goto g
	}
	goto b
k:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto c
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto i
j:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto c
}
func Fn7230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, d, g, e, v, j, h, w, x, y, z, A, k int32
	var B, f, C, l, D, E, F, G int32
	var c, n, H, I, J, K, L, N, O, P, o, Q, R, S, p, T int64
	var U, q, V, W, X, Y, Z, aa, ab, ac int64
	var ad, i, r, ae, af float64
	s = m.G0
	b = s - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ad
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto e
	}
	Fn10056(m, g)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = d + v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	i = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto f
	}
	r = float64(0)
	if base.F64_gt(i, r)|base.F64_lt(i, r) != 1 {
		goto b
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = Fn10113(m, y+4420, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(z)
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + A
	ae = *(*float64)(unsafe.Add(a, uint32(k)+72))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	Fn9120(m, b+208, 2)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = d + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ae
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if l != 0 {
		goto h
	}
	D = Fn10115(m, 509664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(D)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn9394(m, b+2288, b+128, 2309136, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	q = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn9304(m, b+192, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2304
	return
a:
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
f:
	if h&255 == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	w = Fn10003(m, b+144)
	a = m.M
	if w != 0 {
		goto g
	}
	goto b
k:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto c
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto i
j:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto c
}
func Fn7347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, d, q, r, s, t int32
	var c, u, v, w, x, y, z, A, B, e, C, D, E, f, g, F int64
	var G, H, I, J, K, L, N, O, P int64
	var Q float64
	h = m.G0
	b = h - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	j = m.ExcPending
	if j != 0 {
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
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	Fn10157(m, b+272, b+176, 97528, 2966856)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	l = Fn10129(m, b+160, 137248, 7)
	a = m.M
	if l == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn10157(m, b+256, b+144, 3152, 2966928)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	o = Fn10129(m, b+128, 80, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(o)
c:
	m.G0 = b + 2336
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(l1)
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = p + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	Q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn10157(m, b+240, b+112, 376, 2967000)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	Fn8763(m, b+208, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	g = 4687659798005547008
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn9218(m, b+224, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, a, l, n, o, p, e, q, r, s, t, u, v, w, x, f int32
	var y, g int32
	var z, c, A, B, C, D, E, F, G, H, d, h, I, J, K, L int64
	var N, O, P, i, j, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab float64
	_, _ = o, r
	k = m.G0
	a = k - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = 0
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	e = p + l1
	z = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = z
	Y = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = Y
	q = *(*int32)(unsafe.Add(b, _consts[5]))
	r = Fn10113(m, q+8273, l1)
	b = m.M
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	A = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	E = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = H
	Fn7571(m, a+416, a+240, s, a+224, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(l1)
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h
	Z = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = Z
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	I = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	K = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	Fn7571(m, a+352, a+144, u, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if base.I32_wrap_i64(i) == 4 {
		goto c
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if j&4294967295 != 4 {
		goto d
	}
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	Fn9070(m, l0, 1, a+16, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.G0 = a + 2480
	return
a:
	return
d:
	if i == 1 {
		f = a + 352
		goto f
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = V
	Fn9067(m, a+272, a+48)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = a + 272
f:
	aa = *(*float64)(unsafe.Add(b, uint32(f)))
	if j == 1 {
		g = a + 416
		goto g
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Fn9067(m, a+256, a+32)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = a + 256
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	ab = *(*float64)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_sub(aa, ab)
	goto e
}
func Fn7573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, a, l, n, o, p, e, q, r, s, t, u, v, w, x, f int32
	var y, g int32
	var z, c, A, B, C, D, E, F, G, H, d, h, I, J, K, L int64
	var N, O, P, i, j, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab float64
	_, _ = o, r
	k = m.G0
	a = k - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = 0
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	e = p + l1
	z = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = z
	Y = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = Y
	q = *(*int32)(unsafe.Add(b, _consts[5]))
	r = Fn10113(m, q+8273, l1)
	b = m.M
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	A = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	E = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = H
	Fn7571(m, a+416, a+240, s, a+224, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(l1)
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h
	Z = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = Z
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	I = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	K = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	Fn7571(m, a+352, a+144, u, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if base.I32_wrap_i64(i) == 4 {
		goto c
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if j&4294967295 != 4 {
		goto d
	}
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	Fn9070(m, l0, 1, a+16, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.G0 = a + 2480
	return
a:
	return
d:
	if i == 1 {
		f = a + 352
		goto f
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = V
	Fn9067(m, a+272, a+48)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = a + 272
f:
	aa = *(*float64)(unsafe.Add(b, uint32(f)))
	if j == 1 {
		g = a + 416
		goto g
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Fn9067(m, a+256, a+32)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = a + 256
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	ab = *(*float64)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_sub(aa, ab)
	goto e
}
func Fn7631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var o, f, F, g, i, G, p, q, r, H, I, J, K int32
	var s, L, N, O, P, t, u, v, w, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x int64
	var ai, aj, ak, al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[64])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 4687790090133438464
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[65])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn10157(m, b+176, b+48, 172984, 3859584)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9162(m, b+160, b+128, 444072, 3859440)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9162(m, b+160, b+64, 443768, 3859512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn7742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, e, o, d, p, q, r, s, t, u, v int32
	var c, f, g, w, h, x, y, z, A, B, C, D, i, j, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z float64
	k = m.G0
	b = k - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if f != c {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2416
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	X = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.B2i32(f != 7) | base.B2i32(base.I32_trunc_sat_f64_u(X) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(e)
	if e != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d = o + l1
	Y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = Y
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	Fn10157(m, b+320, b+208, 442616, 3983064)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Z
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	Fn10157(m, b+288, b+192, 449600, 3983136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	Fn10157(m, b+272, b+176, 97528, 3983208)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn9900(m, b+256, b+160, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	j = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	Fn9878(m, b+240, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9933(m, b+352, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u, g, v, w, x, y int32
	var z int32
	var c, f, A, h, i, B, C, D, E, F, G, H, I, d, j, J int64
	var K, L, N, O, P, Q, R, S, T, U, e, V, W, X, Y int64
	var Z float64
	k = m.G0
	a = k - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	n = m.ExcPending
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(b, _consts[66]))
	if o != 0 {
		goto c
	}
	p = Fn10115(m, 481952)
	b = m.M
	f = 72
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(p)
	q = Fn10115(m, 481976)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	A = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = A
	Fn9552(m, a+288, a+224)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 4684437129424535552
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = E
	Fn9136(m, a+288, a+208, a+192, a+176, 0)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	Fn9552(m, a+288, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, _consts[66])) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, _consts[67])) = I
c:
	u = *(*int32)(unsafe.Add(b, _consts[1]))
	g = u + l1
	Z = *(*float64)(unsafe.Add(b, uint32(g)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = Z
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	j = int64(*(*uint8)(unsafe.Add(b, uint32(g)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	Fn9881(m, a+352, a+144, a+128)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = L
	Fn10157(m, a+336, a+112, 6328, 4332984)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	Fn10157(m, a+320, a+96, 220888, 4333056)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = S
	T = *(*int64)(unsafe.Add(b, _consts[67]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	U = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	Fn9870(m, a+304, a+80, a+64, a+48)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	V = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = a + 2448
		return
	}
a:
	return
}
func Fn7931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, a, r, s, t, h, u, e, v, w, x, y int32
	var d, z, A, B, C, D, E, F, f, i, j, G, H, I, J, K int64
	var L, N, O, P, k, l, g, c, Q, R, n, o, p, S, T, U int64
	var V int64
	var W, X float64
	q = m.G0
	a = q - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+448)) < 131073 {
		goto b
	}
	Fn8678(m, a+448)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if z&4294967167 != 67 {
		goto d
	}
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = B
e:
	E = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = F
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	u = *(*int32)(unsafe.Add(b, uint32(h+l1)))
	e = h + u
	W = *(*float64)(unsafe.Add(b, uint32(e)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = W
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = i
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1584)))
	X = *(*float64)(unsafe.Add(b, uint32(e)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = j
	G = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	J = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	Fn9876(m, a+384, a+144, a+128, a+112, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if K&4294967167 != 67 {
		goto f
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = N
c:
	k = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	Q = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	Fn10143(m, a+352, 5, a+240)
	b = m.M
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	p = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = T
	Fn9118(m, a+224, a+64, a+48, a+32, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	Fn10015(m, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	Fn9072(m, a+416, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
f:
	O = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Fn9072(m, a+320, a+80)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, g, h, d, u, v, w, e, x, y, f, z, A int32
	var B, C, D, E int32
	var c, j, F, G, k, H, I, J, l, K, L, n, N, O, P, Q int64
	var R, S, T, i, U, o, V, W, X, Y, Z int64
	var aa, p, q, ab, ac, ad, ae, af float64
	r = m.G0
	b = r - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 1)
	a = m.M
	d = g + h
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aa
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto f
	}
	Fn10056(m, h)
	a = m.M
f:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn10157(m, b+208, b+128, 466240, 4229592)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(k+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	f = g + y
	ad = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ad
	L = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	ae = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn10157(m, b+144, b+80, 467680, 4229736)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn9878(m, b+192, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	if i == 0 {
		goto i
	}
	if i != 7 {
		goto e
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto e
	}
i:
	Fn10017(m, 42, 97192)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	e = g + w
	ab = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	ac = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ac
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn10157(m, b+144, b+96, 467696, 4229664)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
g:
	if k == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	v = Fn10003(m, b+112)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
e:
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = Fn10113(m, C+3832, h)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(D)
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn9898(m, l0, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = b + 2288
	return
}
func Fn8018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, h, d, e, f, y, i, z, A, B, C, D, E int32
	var F, G, c, j, k, H, I, J int32
	var K, L, l, N, O, P, n, o, Q, R, S, T, U, V, W, X int64
	var p, g, Y, q, r, s, t, u int64
	var Z, aa, ab, ac float64
	v = m.G0
	b = v - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	h = 2
	d = Fn10114(m, l1, h)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	Fn9120(m, b+256, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = e + base.I32_trunc_sat_f64_u(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	if i != 0 {
		goto c
	}
	z = Fn10115(m, 216264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(z)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9394(m, b+240, b+144, 2193144, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9304(m, b+240, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = Fn10113(m, D+1190, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F == C {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn9166(m, b+272, b+64, 6328, b+48, 2941512, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	c = e + d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(j)
	k = e + j
	p = int64(*(*uint8)(unsafe.Add(a, uint32(k)+160)))
	aa = *(*float64)(unsafe.Add(a, uint32(k)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9881(m, b+192, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+192))
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ab
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	r = 4683544600860688384
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn8806(m, b+192, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+192))
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ac
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2336
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(i)
	goto d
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
func Fn8044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, d, B, e, C, D int32
	var c, f, E, F, G, H, I, J, K, L, N, g, h, O, P, i int64
	var Q, R, S, j, k, T, U, l, V, W, X, Y, Z, aa, ab, ac int64
	var n, o, ad, p, q, ae, r float64
	s = m.G0
	b = s - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+288)) < 131073 {
		goto d
	}
	Fn8678(m, b+288)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(f+-1) {
		goto i
	}
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
e:
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(i+-1) {
		goto j
	}
	p = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	e = B + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	r = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = r
	if j != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_add(r, float64(1))
c:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn8043(m, l0, b, b+48, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	m.G0 = b + 2336
	return
a:
	return
b:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn9878(m, b+240, b+176, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	x = Fn10129(m, b+144, 3016, 1)
	a = m.M
	if x == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if N != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ad, float64(1))
	goto h
i:
	if f == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	v = Fn10003(m, b+192)
	a = m.M
	if v != 0 {
		goto e
	}
	goto b
l:
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn9558(m, l0, b+128, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
f:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	d = A + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	ae = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ae
	goto c
j:
	if i == 0 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	z = Fn10003(m, b+96)
	a = m.M
	if z == 0 {
		goto g
	}
	goto f
k:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn9558(m, b+272, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, d, v, w, x, y, z, A, B int32
	var C, D int32
	var c, E, F, G, H, I, J, e, f, i, K, j, L, N, O, P int64
	var Q, R, S, T, U, k, V, W, X, Y, Z, l int64
	var g, h, aa, n, ab, ac float64
	o = m.G0
	a = o - 2336
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+272)) < 131073 {
		goto c
	}
	Fn8678(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	Fn10157(m, a+256, a+160, 721928, 5542872)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	Fn10157(m, a+240, a+144, 723760, 5542944)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	Fn10157(m, a+2320, a+128, 725136, 5543016)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	if e == 0 {
		goto g
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if e != 7 {
		f = e
		h = g
		goto d
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		f = e
		h = g
		goto d
	}
g:
	f = 1
	h = math.Float64frombits(uint64(0xfff0000000000000))
d:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(l1)
	u = *(*int32)(unsafe.Add(b, _consts[1]))
	d = u + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	aa = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	Fn10157(m, a+2320, a+112, 725136, 5543088)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	j = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = n
	if j != 1 {
		goto e
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if L != 1 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.F64_gt(n, ab) != 0 {
		goto b
	}
f:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 2336
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	Fn10157(m, a+224, a+64, 721928, 5543160)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	Fn10157(m, a+208, a+48, 723760, 5543232)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = ac
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	V = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = V
	A = *(*int32)(unsafe.Add(b, uint32(a)+216))
	Fn10157(m, a+176, a+32, 725136, 5543304)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	Fn9166(m, a+2320, a+16, 725136, a, 5543376, 1)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
e:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	w = Fn10149(m, a+96, a+80)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto f
	}
	goto b
	goto b
}
func Fn8144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, d, c, s, t, e, u, v, w, x, f, y, z int32
	var A, B, C, D, E int32
	var F, G, H, I, J float64
	var g, K, L, N, h, i, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, j, k, aa, ab, l, n, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, o int64
	p = m.G0
	b = p - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = F
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	Fn9878(m, b+352, b+224, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = G
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + t
	H = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Fn9878(m, b+288, b+192, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn8143(m, b+256, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn9873(m, b+240, b+144, b+128, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + x
	J = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = J
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn9878(m, b+240, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn9878(m, b+272, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn8142(m, b+256, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if B == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9166(m, b+240, b+16, 151256, b, 4499448, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
e:
	m.G0 = b + 2416
	return
a:
	return
c:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto e
}
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, v, w, x, f, y, z, A, d, B, C, g, e, D, E int32
	var c, F int32
	var h, i, G, H, I, J, K, j, L, N, O, P, k, l, n, o int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, p, q, r, s, t float64
	u = m.G0
	b = u - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	f = x + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ae
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn10157(m, b+224, b+176, 488904, 4372512)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	Fn9878(m, b+272, b+160, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(j+-1) {
		goto d
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = float64(0)
	d = base.F64_gt(p, q) | base.F64_lt(p, q)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn9896(m, b+208, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	Fn9919(m, b+192, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+272))
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	s = *(*float64)(unsafe.Add(a, uint32(b)+192))
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if o != 1 {
		goto g
	}
	c = base.B2i32(n == 1) & base.F64_eq(r, s)
b:
	t = base.F64_convert_i32_s(c)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
f:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2336
	return
a:
	return
d:
	if base.B2i32(j == 0) != 0 {
		t = float64(0)
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	A = Fn10003(m, b+128)
	a = m.M
	d = A
	goto e
g:
	g = base.I32_wrap_i64(n)
	e = base.I32_wrap_i64(o)
	if e&-129 != 67 {
		goto k
	}
	if g&-129 == 67 {
		Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
		R = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
		S = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		D = Fn10130(m, b+48, b+32)
		a = m.M
		c = D
		goto b
	}
k:
	if e != g {
		c = 0
		goto b
	}
	if e == 4 {
		U = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
		V = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
		W = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
		X = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
		E = Fn10146(m, b+80, b+64)
		a = m.M
		c = base.B2i32(E == 0)
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(s))
	goto b
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto j
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u, v, w int32
	var x, y int32
	var d, z, A, B, C, D, E, F, G, H, e, I, f, g, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, h int64
	var ag, ah float64
	i = m.G0
	b = i - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	Fn10157(m, b+272, b+240, 127168, 5844192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn9876(m, b+256, b+224, b+208, b+192, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn10157(m, b+256, b+160, 127168, 5844264)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn10157(m, b+288, b+80, 123896, 5844336)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn9166(m, b+256, b+64, 123896, b+48, 5844408, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10157(m, b+256, b+32, 177440, 5844480)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	if u == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9166(m, b+256, b+16, 177440, b, 5844552, 1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2352
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, r, s, f, i, j, t, u, v, c, w, x, y, z, A, B int64
	var C, D, E, F, k, G, H, l, I, J, n, K, L, o, N, O int64
	var P, Q, g, R, p int64
	var S, a, T, U, q, V, W, X, Y, Z, aa int32
	var h, ab, e, ac, ad, ae float64
	d = 0
	S = m.G0
	a = S - 288
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = s
	Fn8723(m, a+240, a+160)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(b, uint32(l2)))
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if base.I32_wrap_i64(f) != 7 {
		e = h
		c = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		e = h
		c = f
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	j = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = j
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	Fn9293(m, a+256, a+144, a+128)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+256))
	v = *(*int64)(unsafe.Add(b, uint32(a)+264))
	e = ab
	c = v
b:
	q = base.I32_wrap_i64(c)
	if q != 5 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = e
c:
	A = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = B
d:
	C = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	Fn9305(m, a+224, a+96, a+80)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if X != 0 {
		goto g
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto h
	}
g:
	ad = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto i
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	G = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	l = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn9303(m, a+208, a+32, a+16, 1512546099)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(l0))) = J
e:
	m.G0 = a + 288
	return
a:
	return
f:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = e
	if q&-129 == 67 {
		w = *(*int64)(unsafe.Add(b, uint32(a)+280))
		*(*int64)(unsafe.Add(b, uint32(a)+264)) = w
		x = *(*int64)(unsafe.Add(b, uint32(a)+272))
		*(*int64)(unsafe.Add(b, uint32(a)+256)) = x
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = z
	Fn9072(m, a+256, a+112)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
j:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	goto e
h:
	P = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	Fn8763(m, a+256, a)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	R = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = R
	if g == 0 {
		goto k
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+240))
	if g != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto d
	}
k:
	goto j
i:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	K = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = L
	o = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	Fn9303(m, a+208, a+64, a+48, -1892672149)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(l0))) = O
	goto e
}
func Fn9035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, r, G, aE int64
	var aF int64
	var aG, b, H, aH, I, J, aI, aJ, K, aK, aL, s, t, aM, aN, aO int32
	var c, L, i, d, N, aP, aQ, aR, u, j, aS, aT, O, P, Q, R int32
	var S, e, aU, v, w, aV, T, f, x, U, V, k, l, y, aW, W int32
	var n, z, g, aX, aY, aZ, a0, a1, h, X, o, A, a2, Y, Z, aa int32
	var ab, a3, B, ac, ad, ae, af, ag, ah, ai, a4, aj, ak, al, C, a5 int32
	var p, am, a6, an, ao, a7, q, a8, D, ap, a9, aq, ar, ba int32
	var bb, bc, E float64
	F = 0
	aG = m.G0
	b = aG - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	H = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH != 7 {
		s = H
		t = H
		goto d
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = base.I32_trunc_sat_f64_u(bb)
	if I != 0 {
		goto h
	}
	J = 1
	s = J
	t = J
d:
	if l6 == 0 {
		goto i
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn9183(m, l0, b+112, b+96, b+80, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto j
	}
k:
	if s != 0 {
		goto a
	}
	aO = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = base.I32_trunc_sat_f64_u(bc)
	i = c + L
	d = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if d == aO {
		goto a
	}
	if L == 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(r) != 5 {
		goto l
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		goto a
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[71]))
	aR = *(*int32)(unsafe.Add(a, uint32(c+aQ+d*24)+8))
	u = aP
	j = aR + c + 17
m:
	aS = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	if aS != base.I32_trunc_sat_f64_u(E) {
		goto n
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aT&255 == 5 {
		goto o
	}
n:
	O = u + 1
	if N != O {
		u = O
		j = j + 12
		goto m
	}
a:
	m.G0 = b + 160
	return
h:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aJ + I
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	s = base.B2i32(aL == aI)
	t = aK + 1
	goto d
i:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn9222(m, l0, b+64, b+48, b+32, l4)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		goto k
	}
j:
	return
b:
	if q == t {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[71]))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if D != 0 {
		goto p
	}
	ap = i + 12
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = q + -1
	if D != 0 {
		goto r
	}
	ar = 20
s:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+a9+aq*ar+16))))
	if ba&9 != 8 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+l5+d<<2&28))) = aq | d<<16
	goto a
o:
	q = u + 1
	goto b
l:
	if d == 1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[71]))
	Q = d * 24
	R = P + Q
	S = c + R
	e = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if 11 < uint32(e) {
		goto t
	}
	if e == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	v = 0
	w = c + aU + 8
u:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if aV == l4 {
		goto v
	}
	T = v + 1
	if e != T {
		v = T
		w = w + 12
		goto u
	}
	goto a
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+am+Q)+8))
	an = c + a6 + p*12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao == base.I32_trunc_sat_f64_u(E) {
		q = p
		goto b
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(an+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	aE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	a7 = Fn10130(m, b+16, b)
	a = m.M
	if a7 != 0 {
		q = p
		goto b
	}
	goto a
v:
	p = v + 1
	am = P
	goto e
t:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	x = f + R
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	V = *(*int32)(unsafe.Add(a, uint32(x)+8))
	k = 32
w:
	l = k << 1
	if k < e<<1 {
		k = l
		goto w
	}
	y = k + -1
	if U != 0 {
		ac = U
		goto x
	}
	if uint32(l) < 8193 {
		goto y
	}
	aW = Fn10019(m, l, 0)
	a = m.M
	h = aW
c:
	X = 2147483647
	if uint32(h) < uint32(X) {
		goto z
	}
	o = X
A:
	if e < 1 {
		goto B
	}
	A = 0
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(f+V+8+A*12)))
	Y = a2
D:
	Z = Y & y
	aa = 1
	ab = f + o + Z<<(uint(aa)%32)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if a3 != 0 {
		Y = Z + aa
		goto D
	}
	B = A + 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(B)
	if B < e {
		A = B
		goto C
	}
B:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	ac = o
x:
	ad = f + ac
	ae = l4 & y
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ad+ae<<1))))
	if af == 0 {
		goto f
	}
	ag = af
	ah = ae
E:
	ai = ag & 65535
	a4 = *(*int32)(unsafe.Add(a, uint32(f+V+-4+ai*12)))
	if a4 == l4 {
		goto F
	}
	aj = 1
	ak = (ah + aj) & y
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ad+ak<<(uint(aj)%32)))))
	if al == 0 {
		goto f
	}
	ag = al
	ah = ak
	goto E
g:
	if C == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[71]))
	p = C
	am = a5
	goto e
y:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>3))+uint32(_consts[72]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[73]))))
	z = W * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[75])))
	if uint32(aX) <= uint32(g) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74]))) = g + n
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[76]))
	a0 = 254
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(g)>>4)))) = uint8(a0)
	if n == aY {
		h = g
		goto c
	}
	base.MemoryFill(m, f+g, int32(0), n)
	h = g
	goto c
G:
	a1 = Fn10019(m, n, 0)
	a = m.M
	h = a1
	goto c
z:
	o = h
	goto A
f:
	C = 0
	goto g
F:
	C = ai
	goto g
p:
	ap = c + a8 + D*24 + 8
	goto q
r:
	ar = 12
	goto s
}
func Fn9115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, T, t, U, V, W, X, Y, Z, aa, ab, u, o, v, w, ac int64
	var ad, x, ae, af, ag, ah, ai, l, aj, ak, al, am, y, an, ao, z int64
	var ap, aq, ar, f, A, as, at, au, av, aw, ax, B, ay, az, C, aA int64
	var aB, b, g, D, aC, aD, aE, e, aF, E, p, F, G, aG, c, i int32
	var H, aH, aI, I, aJ, aK, aL, J, K, q, L, h, r, aM, d, j int32
	var N, aN, aO int32
	var aP, aQ, O, P, aR, k, Q, aS, aT, aU, R, S, aV, n, aW float64
	_ = aO
	s = 0
	aB = m.G0
	b = aB - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	g = base.I32_wrap_i64(t)
	if 4294967283 < uint32(g+-92) {
		goto a
	}
	if 66 < g {
		goto h
	}
	D = g + -11
	if 27 < uint32(D) {
		goto c
	}
	if int32(1)<<(uint(D)%32)&134217731 == 0 {
		goto c
	}
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint32(aL+-11) {
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn9517(m, b+208, b+32, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aT = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aT))
e:
	m.G0 = b + 256
	return
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9290(m, b+224, b+160, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aD != 6 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn9881(m, b+208, b+128, b+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	o = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	e = base.I32_wrap_i64(o)
	if e&-129 == 67 {
		goto d
	}
	if e < 6 {
		goto d
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aP) == 0) != 0 {
		goto d
	}
	v = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	Fn9303(m, b+208, b+96, b+80, 1083501751)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	if base.B2i32(uint32(e+-92) < 4294967284)&(base.B2i32(e != 72)&base.B2i32(e != 38)&base.B2i32(uint32(e+-13) < 4294967294)) != 0 {
		goto k
	}
	if x&4294967295 != 6 {
		goto a
	}
k:
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	E = b + 208
	p = b + 16
	F = 1
	G = 0
	aG = m.G0
	c = aG - 128
	m.G0 = c
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = l
	i = Fn10106(m, G, 6)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ak
	Fn10112(m, i, G, c+64)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = am
	Fn10112(m, i, F, c+48)
	a = m.M
	y = 2
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	Fn10112(m, i, 2, c+32)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if H != 54 {
		goto l
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.I32_trunc_sat_f64_u(aQ) == 89768 {
		goto m
	}
	O = float64(0)
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == 6 {
		goto o
	}
	P = float64(0)
p:
	k = P
q:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto f
	}
	I = base.I32_trunc_sat_f64_s(k)
r:
	if I&1 != 0 {
		goto s
	}
	Q = base.F64_convert_i32_s(F)
t:
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = Q
	z = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	Fn10112(m, i, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(i)
	m.G0 = c + 128
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aS = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aS))
	goto e
h:
	if g == 67 {
		goto a
	}
	if g == 72 {
		goto a
	}
	if g == 195 {
		goto a
	}
	goto c
b:
	return
d:
	Fn10017(m, 42, 5304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 5200)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	Fn9024(m, c+80, H, c+16)
	a = m.M
	aR = *(*float64)(unsafe.Add(a, uint32(c)+80))
	k = aR
	goto q
m:
	O = float64(1)
	goto n
o:
	P = O
	goto p
f:
	aI = Fn10005(m, k)
	a = m.M
	I = aI
	goto r
s:
	Q = float64(4)
	goto t
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	J = b + 208
	K = 64
	q = b + K
	L = 48
	h = b + L
	r = 0
	aM = m.G0
	d = aM - 128
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = f
	j = Fn10106(m, r, 6)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = av
	Fn10112(m, j, r, d+K)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ax
	Fn10112(m, j, 1, d+L)
	a = m.M
	B = 2
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
	Fn10112(m, j, 2, d+32)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if N != 54 {
		goto u
	}
	aU = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.I32_trunc_sat_f64_u(aU) == 89768 {
		goto v
	}
	R = float64(0)
w:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aN == 6 {
		goto x
	}
	S = float64(0)
y:
	n = S
z:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
A:
	*(*float64)(unsafe.Add(a, uint32(d)+112)) = base.F64_convert_i32_s(r)
	C = 1
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	Fn10112(m, j, 3, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(j)
	m.G0 = d + 128
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aW = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
	goto e
u:
	ay = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az
	Fn9024(m, d+80, N, d+16)
	a = m.M
	aV = *(*float64)(unsafe.Add(a, uint32(d)+80))
	n = aV
	goto z
v:
	R = float64(1)
	goto w
x:
	S = R
	goto y
g:
	aO = Fn10005(m, n)
	a = m.M
	goto A
}
func Fn9498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, r, ac, ad, j, ae, B, k, C, D, E, af, d, g, ag int32
	var ah, ai, s, aj, F, t, l, ak, al, G, am, an, ao, ap, H, I int32
	var u, n, aq, ar, as, J, at, e, h, au, av, aw, v, ax, K, w int32
	var o, ay, az, L, aA, aB, aC, aD, p, N, O, x, y, P, aE, Q int32
	var aF, aG, i, R, aH, aI, aJ, q, S int32
	var aK, T, aL, z, aM, aN, f, A, U, V, c, W, X float64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, Y, aX, aY, aZ, a0, Z, a1 int64
	var a2, a3, a4, aa int64
	_, _, _, _, _, _ = ah, am, ap, av, aA, aD
	ab = m.G0
	b = ab - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 7 {
		goto l
	}
	if r == 67 {
		goto m
	}
	if r != 0 {
		goto f
	}
	Fn10017(m, 42, 20176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = base.I32_trunc_sat_f64_u(z)
	aH = *(*int32)(unsafe.Add(a, uint32(i+R)))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI != 1 {
		goto n
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = aM
o:
	A = float64(0)
	if base.F64_gt(f, A)|base.F64_lt(f, A) != 1 {
		c = A
		goto c
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto p
	}
	c = f
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto q
	}
	W = base.F64_convert_i32_s(aH)
	if base.F64_ge(c, W) == 0 {
		goto r
	}
q:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
d:
	m.G0 = b + 48
	return
s:
	Fn10017(m, 42, 20176)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aF
	z = aL
	goto b
f:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO&4294967167 != 67 {
		goto t
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
u:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aU
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 195 {
		i = j
		z = T
		goto b
	}
	B = j + base.I32_trunc_sat_f64_u(T)
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	C = k << 1
	D = C + 6
	if uint32(D) < 8193 {
		goto v
	}
	E = 67
	af = m.G0
	d = af - 32
	m.G0 = d
	g = D
g:
	ag = *(*int32)(unsafe.Add(a, _consts[79]))
	if ag != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto g
l:
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto s
	}
	goto f
a:
	return
t:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	Fn9072(m, b+32, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto u
e:
	N = j + p
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	if k == 0 {
		goto x
	}
	O = 4
	x = N + O
	y = B + O
	P = k
y:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aE)
	Q = P + -1
	if Q != 0 {
		x = x + 2
		y = y + 1
		P = Q
		goto y
	}
x:
	i = j
	z = base.F64_convert_i32_u(p)
	goto b
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+13)>>3))+uint32(_consts[72]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[73]))))
	u = H * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	if uint32(aq) <= uint32(n) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74]))) = n + I
	ar = *(*int32)(unsafe.Add(a, _consts[76]))
	as = 67
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(n)>>4)))) = uint8(as)
	p = n
	goto e
A:
	p = G
	goto e
B:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	aY = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	ap = Fn9991(m, ao, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))) = l + F
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(l)>>4)))) = uint8(E)
	G = l
	goto h
w:
	ah = 0
	aV = *(*int64)(unsafe.Add(a, _consts[83]))
	aW = *(*int64)(unsafe.Add(a, _consts[84]))
	Y = aV + aW
	aX = Fn10050(m)
	a = m.M
	if Y < aX {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn10051(m, Y)
	a = m.M
D:
	if !(uint32(g) < 8193) {
		ai = Fn10052(m, g, E)
		a = m.M
		G = ai
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[72]))))
	aj = Fn10048(m, s)
	a = m.M
	if aj == 0 {
		goto B
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[73]))))
	t = s * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	if uint32(ak) <= uint32(l) {
		g = F
		goto g
	}
	goto C
z:
	J = 67
	at = m.G0
	e = at - 32
	m.G0 = e
	h = I
i:
	au = *(*int32)(unsafe.Add(a, _consts[79]))
	if au != 0 {
		goto E
	}
	Fn10023(m)
	a = m.M
	goto i
F:
	p = L
	goto e
G:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aB
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a2 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a2) >> 20)
	aC = *(*int32)(unsafe.Add(a, _consts[82]))
	aD = Fn9991(m, aC, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74]))) = o + K
	az = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(o)>>4)))) = uint8(J)
	L = o
	goto j
E:
	av = 0
	aZ = *(*int64)(unsafe.Add(a, _consts[83]))
	a0 = *(*int64)(unsafe.Add(a, _consts[84]))
	Z = aZ + a0
	a1 = Fn10050(m)
	a = m.M
	if Z < a1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn10051(m, Z)
	a = m.M
I:
	if !(uint32(h) < 8193) {
		aw = Fn10052(m, h, J)
		a = m.M
		L = aw
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[72]))))
	ax = Fn10048(m, v)
	a = m.M
	if ax == 0 {
		goto G
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[73]))))
	w = v * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	if uint32(ay) <= uint32(o) {
		h = K
		goto i
	}
	goto H
n:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn9062(m, b+32, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+32))
	f = aN
	goto o
p:
	U = float64(0)
	V = base.F64_trunc(f)
	if base.F64_eq(V, U) != 0 {
		c = U
		goto c
	}
	c = V
	goto c
r:
	X = base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(R))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(X))+4)))
	if q&64512 != 55296 {
		goto k
	}
	if base.F64_ge(base.F64_add(c, float64(1)), W) == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto d
J:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(base.F64_add(X, float64(2))))+4)))
	if S&64512 != 56320 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q<<10 + S + -56613888)
	goto d
}
func Fn9506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, h, n, I, J, e, k, K, L, p, N, d, O, P, q int32
	var Q, i, R, S, r, s, t, u, T, v, w, U, x, l, V, y int32
	var W, z, A, X, Y int32
	var Z, aa, o, ab, c, ac float64
	var ad, ae, af, ag, B, f, C, ah, ai, j, D, g, E, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, F, G int64
	H = m.G0
	b = H - 160
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(Z))+160))
	if n == 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(n)
	I = *(*int32)(unsafe.Add(a, uint32(h+n)))
	if I == 0 {
		goto e
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn8737(m, b+128, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+128))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	e = h + base.I32_trunc_sat_f64_u(aa)
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K != 0 {
		goto i
	}
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	d = k
b:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	o = float64(0)
	if uint32(d) < 2 {
		i = d
		c = o
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(O) < 2 {
		i = d
		c = o
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int64)(unsafe.Add(a, uint32(h+P)+8))
	if j == 0 {
		i = d
		c = o
		goto a
	}
	if 18444492273895866367 < uint64(j) {
		goto j
	}
	i = d
	c = base.F64_reinterpret_i64(j)
a:
	if uint32(i) < 3 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(R) {
		goto l
	}
k:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
c:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	u = base.I32_trunc_sat_f64_s(c)
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn8767(m, b+80, b+48, b+32, u, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
n:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 160
	return
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	v = b + 128
	w = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)))
	x = U + base.I32_trunc_sat_f64_u(ac)
	*(*int32)(unsafe.Add(a, uint32(x)+160)) = w
	l = *(*int32)(unsafe.Add(a, uint32(x)+116))
	if l == w {
		goto d
	}
	V = 0
	y = *(*int32)(unsafe.Add(a, _consts[79]))
	if y == V {
		goto d
	}
	if uint32(l) < uint32(y) {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, _consts[86]))
	z = int32(uint32(l) >> 5)
	A = W + z&134217472 + z&224
	at = *(*int64)(unsafe.Add(a, uint32(A)))
	au = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(au^-1) == 0 {
		goto d
	}
o:
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(l)>>9)))) = uint8(Y)
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(v))) = F
	goto n
f:
	return
i:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+L)))
	if f == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
		d = k
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
		d = k
		goto b
	}
	if f&4398046511104 != 0 {
		p = b + 96
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		N = *(*int32)(unsafe.Add(a, uint32(e)))
		d = N
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	d = k
	goto b
j:
	if j&4398046511104 != 0 {
		q = b + 96
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		Q = *(*int32)(unsafe.Add(a, uint32(e)))
		ab = *(*float64)(unsafe.Add(a, uint32(b)+96))
		i = Q
		c = ab
		goto a
	}
	i = d
	c = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+S)+16))
	if g == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		r = b + 80
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto p
	}
	s = 2147483647
q:
	if base.F64_ne(c, c) != 0 {
		goto r
	}
	t = s
s:
	u = t
	goto m
p:
	s = -2147483648
	goto q
r:
	t = 0
	goto s
}
func Fn9569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, d, v, w, e, f, g, x, y, z, A int32
	var h, i, B, C, D, E, j, k, l, n, F, G, H, I, J, K int64
	var L, N, O, P, o, p, q, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa int64
	var c, ab, ac float64
	r = m.G0
	b = r - 336
	m.G0 = b
	h = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Fn9290(m, b+320, b+192, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn9570(m, b+304, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l4&33 == 0 {
		goto e
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ab))))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if base.F64_gt(c, base.F64_convert_i32_s(v)) == u {
		goto f
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	k = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn9292(m, b+304, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	switch l3 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 336
	return
a:
	return
c:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto b
e:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn8839(m, b+240, b+16, b, l3, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	goto c
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	g = base.I32_trunc_sat_f64_s(c)
i:
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn8839(m, b+240, b+144, b+128, l3, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	o = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ac))+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(y)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Fn9292(m, b+240, b+112, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto j
	}
	e = 2147483647
k:
	if base.F64_ne(c, c) != 0 {
		goto l
	}
	f = e
m:
	g = f
	goto i
j:
	e = -2147483648
	goto k
l:
	f = 0
	goto m
}
func Fn9780(m *base.Module, l0 int32, l1 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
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
	B = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9878(m, b+288, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	f = Fn10129(m, b+112, 6352, 1)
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
	e = Fn10149(m, b+176, b+160)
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
	Fn9872(m, b+2368, b+192)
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
	Fn9878(m, b+256, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	g = Fn10129(m, b+64, 1110520, 1)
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
	Fn9878(m, b+224, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4697866839324098560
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
	I = Fn10130(m, b+16, b)
	a = m.M
	c = base.F64_convert_i32_s(I)
	goto b
}
func Fn9907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, e, l, n, o, p, q, r, s, t, u, v, w int32
	var x int32
	var c, y, z, f, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d, ab int64
	var ac, ad, ae int64
	var g, h float64
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch e + -51 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
	if e != 38 {
		goto l
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn8778(m, b+272, b+144)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(f+-1) {
		goto m
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+272))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto c
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	Fn8905(m, b+304, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
b:
	m.G0 = b + 2368
	return
a:
	return
l:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn10157(m, b+304, b+32, 5336, 6360512)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	Fn9002(m, l0, b+240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
j:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	Fn9001(m, l0, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn9000(m, l0, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	Fn8991(m, l0, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	Fn9003(m, l0, b+176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	Fn8996(m, l0, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn10157(m, b+288, b+112, 5336, 6360440)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn9881(m, b+304, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto n
m:
	if f == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	l = Fn10003(m, b+128)
	a = m.M
	if l == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn9928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v int32
	var c, w, x, g, y, z, A, B, d, C, D, E, F, G, H, I int64
	var J, e, K, L, N, O, P, Q, h, i, f, R, S, T, U, V int64
	var W int64
	var j, k float64
	l = m.G0
	b = l - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 6 {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	Fn8778(m, b+304, b+160)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(g+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto b
	}
d:
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	i = 4680832105674964992
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9894(m, b+368, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
h:
	m.G0 = b + 2432
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	Fn10157(m, b+320, b+240, 1236664, 6361736)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	Fn9894(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn10157(m, b+336, b+128, 1236664, 6355904)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn9894(m, b+368, b+112, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
f:
	if g == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	q = Fn10003(m, b+144)
	a = m.M
	if q == 0 {
		goto d
	}
	goto b
	goto b
}
