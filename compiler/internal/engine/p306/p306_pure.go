package p306

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p305"
	"math"
	"unsafe"
)

func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, k, c, e, F, f, i, G, l int32
	var n, o, H, I, p, g, J, h, j, K, q, r, s, L, N int32
	var d, O, P, Q, R, t, u, S, T, U, V, v, w, W, X, Y int64
	var Z, aa, ab, ac, ad int64
	var x, ae, af, ag, ah float64
	y = m.G0
	b = y - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C != 0 {
		x = float64(87896)
		goto g
	}
	D = Fn9380(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	x = base.F64_convert_i32_u(D)
g:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l3))) = x
f:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto h
	}
	e = k
i:
	if e == 0 {
		f = k
		goto j
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = F
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[3])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + G
	n = i & 65535
	o = n << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	af = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = af
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+160, b+96, 434144, 4171344)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto l
	}
	g = p
m:
	if g == 0 {
		h = p
		goto n
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = J
n:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + K
	r = j & 65535
	s = r << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	ah = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ah
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(ae)
	goto i
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn9162(m, b+128, b+112, 430896, 4171272)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(ag)
	goto m
d:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn9162(m, b+128, b+80, 214592, 4171416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, i, e, y, g, c, z, j, f, A, k, B int32
	var C, D, E, F, G, H, I, J int32
	var l, K, L, n, N, O, P, o, p, Q, R, S, T, U, V, W int64
	var X, q, r, d, s, t, h int64
	var Y, Z float64
	u = m.G0
	b = u - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	x = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn10114(m, x, 3)
	a = m.M
	y = Fn10113(m, i+4690, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + g
	z = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(y)
	Fn10056(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	j = 2
	Fn9120(m, b+272, j)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = g + base.I32_trunc_sat_f64_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if k != 0 {
		goto c
	}
	B = Fn10115(m, 535272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn9394(m, b+224, b+144, 2325120, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9304(m, b+224, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn10113(m, i+4691, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(E)
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn9166(m, b+288, b+64, 6328, b+48, 4456392, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn8869(m, b+224, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+224))
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Z
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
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
func Fn706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, n, c, e, C, f, j, D, o, p, q, E, r int32
	var s, g, F, h, k, G, t, u, v, H, I, w, J, K, L, N int32
	var d, O, P, Q, R, i, S, T, U, V, W, x, y, X, Y, Z int64
	var aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, l float64
	z = m.G0
	b = z - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = C
j:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[7])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + D
	p = j & 65535
	q = p << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	af = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = af
k:
	i = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	if i == 0 {
		goto e
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = base.I32_trunc_sat_f64_u(ag)
	if i != 7 {
		goto l
	}
	if r == 0 {
		goto e
	}
l:
	s = 0
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto m
	}
	g = s
n:
	if g == 0 {
		h = s
		goto o
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = F
o:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[8])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + G
	u = k & 65535
	v = u << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	ai = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ai
p:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn9881(m, b+112, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if base.I32_wrap_i64(i) != 195 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if Z != 1 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ge(l, float64(0)) == 0 {
		goto b
	}
	w = c + r
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(l, base.F64_convert_i32_s(J)) == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(l))+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
g:
	m.G0 = b + 2208
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(ae)
	goto i
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn9162(m, b+96, b+80, 45304, 3013872)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
e:
	Fn10017(m, 42, 97192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = base.I32_trunc_sat_f64_u(ah)
	goto n
f:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn9162(m, b+96, b+64, 264848, 3013944)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
b:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9869(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn997(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r int32
	var c, e, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, f, g, d, Q, R, S, T int64
	var h int64
	var U float64
	i = m.G0
	a = i - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	U = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto c
	}
e:
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn10157(m, a+272, a+64, 149488, 2957208)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	Fn10157(m, a+256, a+48, 232800, 2957280)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if w&4294967167 != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = y
g:
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if D&4294967167 != 67 {
		goto h
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = F
i:
	I = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if K&4294967167 != 67 {
		goto j
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = N
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4687240059441643520
	Q = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4687241433831178240
	S = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	h = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	Fn10143(m, l0, 7, a+80)
	b = m.M
	m.G0 = a + 2336
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	Fn9072(m, a+192, a+32)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	G = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	Fn9072(m, a+192, a+16)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	O = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	Fn9072(m, a+192, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, C, j, c, d, D, e, h, E, k, l, n, F int32
	var G, o, f, H, g, i, I, p, q, r, J, K int32
	var s, L, N, O, P, Q, R, t, u, S, T, U, V, W, X, Y int64
	var Z, v, w, x, y, aa, ab, ac, ad int64
	var ae, af, ag, ah float64
	z = m.G0
	b = z - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn9907(m, b+192, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = D
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + E
	l = h & 65535
	n = l << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	af = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = H
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[10])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + I
	q = i & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	ah = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ah
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	x = 4681591318453944320
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9876(m, b+176, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ae)
	goto g
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn9162(m, b+176, b+128, 277736, 3132096)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ag)
	goto k
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	Fn9162(m, b+176, b+64, 244464, 3132168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, e, f, c, s, g, t, u, v, w, x, y, h int32
	var z, A, B, C, D, E int32
	var F, G, i, H, I, J, j, k, K, L, N, O, l, d, n, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, o int64
	var ab float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	e = 2
	Fn9120(m, b+256, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = f + base.I32_trunc_sat_f64_u(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(s)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	if g != 0 {
		goto c
	}
	t = Fn10115(m, 541712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(t)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn9394(m, b+224, b+160, 2331384, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	k = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9304(m, b+224, b+128, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 4689151835284439040
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	n = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9329(m, b+272, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn9166(m, b+224, b+48, 6328, b+32, 4479648, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	h = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = Fn10113(m, z+4872, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(A)
	B = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if B == h {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9166(m, b+224, b+16, 315416, b, 4479720, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2336
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
f:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, j, c, d, z, e, h, A, k, l, n, B, C int32
	var D, o, f, E, g, i, F, p, q, r, G, H, I int32
	var s, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, t, u, ae, af, ag, ah, v int64
	var ai, aj, ak, al float64
	w = m.G0
	b = w - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = z
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[12])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + A
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	aj = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aj
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn10157(m, b+144, b+96, 3152, 3968232)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn9870(m, b+128, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = E
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[13])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + F
	q = i & 65535
	r = q << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	al = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = al
l:
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9881(m, b+128, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
n:
	m.G0 = b + 2240
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn9162(m, b+128, b+112, 443768, 3968160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn9162(m, b+128, b+32, 268064, 3968304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto n
}
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, n, c, d, D, e, i, E, o, p, q, F, G int32
	var H, r, f, I, g, j, J, s, t, u, K, L int32
	var h, N, O, P, Q, v, w, R, S, T, U, V, W, X, Y, Z int64
	var aa, k, l, x, y, ab, ac, z int64
	var ad, ae, af, ag float64
	A = m.G0
	b = A - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = D
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[14])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + E
	p = i & 65535
	q = p << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	ae = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ae
i:
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn10157(m, b+176, b+112, 441984, 4007472)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn9870(m, b+160, b+96, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[15])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + J
	t = j & 65535
	u = t << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	ag = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ag
e:
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	x = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
		*(*int64)(unsafe.Add(a, uint32(l0))) = z
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ad)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn9162(m, b+160, b+128, 441472, 4007400)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(af)
	goto k
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9162(m, b+160, b+48, 444080, 4007544)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681945361198088192
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 184416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2170896, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 104904, 2788368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2788440)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, a, t, u, e, v, h, w, x, y, z, i, A, j, f, B int32
	var C, D int32
	var c, E, F, G, H, I, g, k, d, l, n, J, K, o, p, L int64
	var N, O, P, Q, R, S, T, U, V, q, W, X, r, Y, Z, aa int64
	var ab, ac int64
	var ad, ae float64
	s = m.G0
	a = s - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(t-(a+320)) < 131073 {
		goto c
	}
	Fn8678(m, a+320)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	e = base.I32_wrap_i64(E)
	if uint32(e+-80) < 12 {
		d = c
		goto b
	}
	if e == 72 {
		d = 0
		goto b
	}
	if e == 195 {
		d = 0
		goto b
	}
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	Fn9115(m, a+304, a+176)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	Fn10116(m, a+160)
	b = m.M
	ad = *(*float64)(unsafe.Add(b, uint32(a)+304))
	h = base.I32_trunc_sat_f64_u(ad)
	g = *(*int64)(unsafe.Add(b, uint32(a)+312))
	k = g & 4294967295
	if k != 0 {
		goto d
	}
	if h != 0 {
		goto d
	}
	d = g
b:
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	Fn9878(m, a+272, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	p = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	L = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = O
	Fn9878(m, a+256, a+80, a+64)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	q = d
e:
	if q != 0 {
		goto f
	}
	if i == 0 {
		goto g
	}
f:
	Fn10117(m)
	b = m.M
	W = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	Fn9116(m, a+192, a+48)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	f = j + l1
	ae = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = ae
	r = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = r
	B = *(*int32)(unsafe.Add(b, uint32(f)))
	C = *(*int32)(unsafe.Add(b, uint32(j+B)))
	Y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	Z = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	Fn2197(m, l0, C, a+32, a+16, a)
	b = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = a + 2368
		return
	}
a:
	return
d:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = R
	Fn9207(m, a+272, a+144)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn9207(m, a+256, a+128)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = base.B2i32(k == 0) | base.B2i32(h != 0)
	q = g
	goto e
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681833760767868928
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 186472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2172984, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 103280, 2796072)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2796144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn2219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, n, c, e, F, f, j, G, o, p, q, H int32
	var I, r, g, J, h, k, K, s, t, u, L, N, v, d, O, i int32
	var l, P, w, x, y, Q, R, S int32
	var T, U, V float64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, z, ag, ah, ai, aj, ak int64
	var A int64
	B = m.G0
	b = B - 2176
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = F
j:
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[18])))
	if int32(uint32(j)>>16) != f {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + G
	p = j & 65535
	q = p << 3
	*(*int64)(unsafe.Add(a, uint32(o+q+j&65528)+8)) = 0
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))) = uint8(H)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	r = 0
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto l
	}
	g = r
m:
	if g == 0 {
		h = r
		goto n
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = J
n:
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(k)>>16) != h {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + K
	t = k & 65535
	u = t << 3
	*(*int64)(unsafe.Add(a, uint32(s+u+k&65528)+8)) = 0
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))) = uint8(L)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = z
	v = 0
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag == z {
		goto p
	}
	d = v
q:
	if d == 0 {
		i = v
		goto r
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = O
r:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[20])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	w = c + P
	x = l & 65535
	y = x << 3
	*(*int64)(unsafe.Add(a, uint32(w+y+l&65528)+8)) = 0
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))) = uint8(Q)
	Fn10056(m, d)
	a = m.M
f:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2176
	return
a:
	return
g:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = base.I32_trunc_sat_f64_u(T)
	goto i
c:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn9166(m, b+2160, b+80, 431296, b+64, 3698664, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(U)
	goto m
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn9166(m, b+2160, b+48, 431336, b+32, 3698736, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto o
p:
	d = base.I32_trunc_sat_f64_u(V)
	goto q
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9166(m, b+2160, b+16, 3152, b, 3698808, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, f, A, d int32
	var c, B, C, g, D, E, F, G, H, I, J, K, L, N, O, P int64
	var h, Q, R, S, T, e, U, V, W, X, Y int64
	var i, j, Z, k, l, n, o float64
	p = m.G0
	b = p - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+256)) < 131073 {
		goto e
	}
	Fn8678(m, b+256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
f:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn10157(m, b+224, b+144, 428544, 4066872)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(g+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+224))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
h:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn10157(m, b+208, b+112, 430904, 4066944)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn8719(m, b+176, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn10157(m, b+192, b+80, 107328, 4067016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn9881(m, b+160, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(h+-1) {
		goto i
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+160))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	Fn10157(m, b+240, b+16, 428544, 4066800)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l2))) = U
	if 1 < uint64(e+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+240))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto f
	}
	d = b + 240
d:
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2304
	return
a:
	return
b:
	d = l2
	goto d
g:
	if g == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	t = Fn10003(m, b+128)
	a = m.M
	if t == 0 {
		goto b
	}
	goto h
i:
	if h == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	y = Fn10003(m, b+32)
	a = m.M
	if y != 0 {
		goto b
	}
	goto c
j:
	f = b + 240
	if e == 0 {
		d = f
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	A = Fn10003(m, b)
	a = m.M
	if A != 0 {
		goto f
	}
	d = f
	goto d
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, d, e, f, h, t, u, v, j, w, x, y, z int32
	var A, k, B, i, c, C, l, D, E, F int32
	var g, n, o, G, H, I, J, K, L, N, O, P, p, Q, R, S int64
	var T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae float64
	q = m.G0
	b = q - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	f = d + e
	Z = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = Z
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	t = Fn10113(m, h+4550, e)
	a = m.M
	u = Fn10113(m, h+4553, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	j = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(j)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aa
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn10157(m, b+144, b+112, 312776, 4424424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+144))
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn10157(m, b+176, b+96, 486416, 4424496)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+144))
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	z = Fn10113(m, h+4555, 0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	k = d + A
	ad = *(*float64)(unsafe.Add(a, uint32(k)+56))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	i = 6
	Fn9120(m, b+160, i)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = d + base.I32_trunc_sat_f64_u(ae)
	C = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+19)) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ac
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ad
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if l != 0 {
		goto d
	}
	D = Fn10115(m, 516680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn9394(m, b+144, b+48, 2313456, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2256
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto e
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto g
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, r, s, t, f, u, v, w, x, y int32
	var d, g, z, A, e, h, B, C, D, E, F, G, H, I, i, j int64
	var k, c, l, n, o, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W float64
	p = m.G0
	b = p - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if g == d {
		goto b
	}
	if g != 7 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto b
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn8719(m, b+384, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(V, float64(0)) != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	f = t + l1
	W = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = W
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn9870(m, b+368, b+160, b+144, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if E&4294967167 != 67 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
f:
	i = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4692462877112532992
	Fn10143(m, b+336, 3, b+256)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	o = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn9118(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10015(m, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2448
	return
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn9072(m, b+304, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto h
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681835959791124480
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 188720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2175288, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 103312, 2805936)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2806008)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn2448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681521499465580544
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 179384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2165424, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 98736, 2765976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2766048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, d, t, u, v, w, x, y int32
	var c, z, A, B, C, D, E, e, F, G, f, H, I, J, K, L int64
	var g, N, O, P, Q, R, S, T, U, V, W, X int64
	var h, i, Y, Z, j, k float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	Fn10157(m, b+304, b+192, 104176, 4597656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn9881(m, l0, b+176, b+160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto d
	}
b:
	m.G0 = b + 2368
	return
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	Y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Y
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn2489(m, b+208, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	u = Fn10129(m, b+96, 595240, 10)
	a = m.M
	if u != 0 {
		goto f
	}
	k = float64(1)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	goto b
e:
	if e == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	r = Fn10003(m, b+144)
	a = m.M
	if r == 0 {
		goto b
	}
	goto d
f:
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn10157(m, b+256, b+80, 593288, 4597728)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9870(m, b+240, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	Fn10157(m, b+224, b+16, 139696, 4597800)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	y = Fn10129(m, b, 102208, 10)
	a = m.M
	if y != 0 {
		goto h
	}
	j = float64(1)
i:
	k = j
	goto g
h:
	j = float64(0)
	goto i
}
func Fn2512(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, j, c, d, E, e, h, F, k, l, n, G, H int32
	var o, f, I, g, i, J, p, q, r, K, L, N int32
	var O, P, Q, R float64
	var S, T, U, V, s, t, u, v, W, X, Y, Z, aa, ab, w, x int64
	var y, z, ac, ad, ae, af, A int64
	B = m.G0
	b = B - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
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
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[24])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + F
	l = h & 65535
	n = l << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	P = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = P
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = 4630404104378646528
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9870(m, b+160, b+96, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[25])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + J
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	R = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = R
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto m
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
n:
	m.G0 = b + 2240
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(O)
	goto f
c:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	Fn9162(m, b+160, b+112, 444056, 3937776)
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
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn9162(m, b+160, b+48, 444072, 3937848)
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
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, h, x, y, i, c, e, z, j, A, B, f int32
	var C, k, D, E, l, d, F, n, G, H, I int32
	var g, o, J, K, L, N, p, O, P, Q, R, q, S, T, U, V int64
	var W, X, Y, Z, aa int64
	var r, s, ab float64
	_ = w
	t = m.G0
	b = t - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn10113(m, h+8606, l1)
	a = m.M
	y = Fn10113(m, h+8607, l1)
	a = m.M
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = c + base.I32_trunc_sat_f64_u(r)
	z = 1542
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(z)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_convert_i32_u(x)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if j != 0 {
		goto c
	}
	A = Fn10115(m, 713944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(A)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn9394(m, b+160, b+112, 2472432, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn9120(m, b+208, 2)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = c + base.I32_trunc_sat_f64_u(s)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = r
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if k != 0 {
		goto e
	}
	D = Fn10115(m, 713976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn9394(m, b+160, b+80, 2472504, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	l = 2
	Fn9120(m, b+192, l)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = c + base.I32_trunc_sat_f64_u(ab)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694365169667538944
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if n != 0 {
		goto g
	}
	G = Fn10115(m, 714000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(G)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9394(m, b+160, b+48, 2472576, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2288
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto h
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto j
}
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, d, c, h, C, D, k, l, f, E, g, i, F int32
	var n, o, p, G, H, I, J, K int32
	var e, L, N, q, O, P, Q, r, s, t, R, u, S, T, U, V int64
	var W, X, v, w int64
	var j, x, y, Y, Z, aa, ab float64
	z = m.G0
	b = z - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto g
	}
	x = float64(0)
	if base.F64_gt(j, x)|base.F64_lt(j, x) == 1 {
		goto d
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2256
	return
a:
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	k = d + D
	y = *(*float64)(unsafe.Add(a, uint32(k)+24))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = y
	l = 0
	if q == 7 {
		goto h
	}
	f = l
i:
	if f == 0 {
		g = l
		goto j
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = E
j:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[29])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	n = d + F
	o = i & 65535
	p = o << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Y = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Y
k:
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	Z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = Z
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn9900(m, b+176, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if u == 0 {
		goto l
	}
	if u != 7 {
		goto f
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto f
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
g:
	if h&255 == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	C = Fn10003(m, b+96)
	a = m.M
	if C == 0 {
		goto b
	}
	goto d
h:
	f = base.I32_trunc_sat_f64_u(y)
	goto i
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9162(m, b+112, b+80, 897424, 6144432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
f:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn10157(m, b+128, b+32, 111688, 6144504)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9900(m, b+2240, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	v = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ab
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto b
	}
	Fn10056(m, l1)
	a = m.M
	goto b
}
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var n, a, o, p, q, e, r, s, t, u, v, w, x int32
	var y, z, A, c, f, g, h, i, B, C, D, E, d, F, G, H int64
	var I, J, K, j, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, k, l float64
	n = m.G0
	a = n - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(o-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(l1)
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	y = int64(*(*uint8)(unsafe.Add(b, uint32(e)+112)))
	Y = *(*float64)(unsafe.Add(b, uint32(e)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = A
	Fn9918(m, a+320, a+208)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	g = 4691785028194009088
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	Fn9329(m, a+304, a+192, a+176)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = h
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn9898(m, a+288, a+160, a+144, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	F = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	Fn9876(m, a+368, a+112, a+96, a+80, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(j+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+368))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = 0
f:
	x = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if x == 0 {
		goto g
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	V = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	Fn10004(m, l0, a+16, a)
	b = m.M
h:
	m.G0 = a + 2432
	return
a:
	return
c:
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Fn10157(m, a+336, a+32, 312776, 4206984)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = R
	goto f
e:
	if j == 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	v = Fn10003(m, a+48)
	b = m.M
	if v == 0 {
		goto d
	}
	goto c
g:
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(l0))) = X
	goto h
}
func Fn2873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, d, w, e, x, y int32
	var z, A, B int32
	var c, C, D, f, E, F, G, H, I, J, g, K, L, N, O, P int64
	var Q, R, h, i, j, S, T, U, V, W, X, k int64
	var Y, Z float64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn10157(m, b+224, b+144, 721928, 5522208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if f == 0 {
		goto e
	}
	if f != 7 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		goto c
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9120(m, b+208, 2)
	a = m.M
	if q == 0 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn9166(m, b+192, b+128, 721928, b+112, 5522280, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn10157(m, b+160, b+96, 721928, 5522352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	if base.I32_wrap_i64(g) == 0 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9166(m, b+160, b+80, 722080, b+64, 5522424, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn10157(m, b+160, b+48, 721928, 5522496)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn10157(m, b+160, b+32, 747752, 5522568)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if j == 0 {
		goto h
	}
	if j != 7 {
		goto d
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(Z) != 0 {
		goto d
	}
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	d = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10106(m, d, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+e))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(e)
	x = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if x == d {
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+176, b+16, 747752, b, 5522640, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2288
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, k, d, g, F, c, l, G, H, I, J, K int32
	var L, N, O int32
	var h, n, P, Q, R, S, T, o, U, V, W, X, Y, Z, aa, ab int64
	var p, q, r, s, ac, i, t, u, v, w, ad, j, x, y, ae, af int64
	var ag, ah, z, A, e, f float64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	k = E + l1
	ag = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ag
	n = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	d = b + 160
	g = b + 112
	F = m.G0
	c = F - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l == 6 {
		goto j
	}
	if l != 33 {
		goto k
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
	Fn8779(m, d, c)
	a = m.M
e:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(o+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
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
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(ah))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	Fn9120(m, b+192, 2)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Fn10157(m, b+176, b+80, 376, 6045576)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn9306(m, b+144, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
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
	r = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(r) {
		goto n
	}
	s = r
o:
	i = s
h:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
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
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto q
	}
	w = v
r:
	j = w
i:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9895(m, l0, b+32, b+16, b, 2, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = b + 2272
	return
l:
	if o == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	J = Fn10003(m, b+96)
	a = m.M
	if J == 0 {
		goto g
	}
	goto f
b:
	i = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
m:
	if base.F64_ge(e, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	ac = Fn9997(m, e)
	a = m.M
	i = ac
	goto h
n:
	s = 9221120237041090560
	goto o
c:
	j = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
p:
	if base.F64_ge(f, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
t:
	ad = Fn9997(m, f)
	a = m.M
	j = ad
	goto i
q:
	w = 9221120237041090560
	goto r
}
func Fn3530(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u int32
	var c, e, v, w, f, g, x, y, z, A, B, C, D, E, F, h int64
	var i, G, H, I, J, K, L, N, j, k, d, O, P int64
	var Q float64
	l = m.G0
	a = l - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	o = m.ExcPending
	if o != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	Q = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto c
	}
e:
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	Fn10157(m, a+304, a+96, 298000, 3483600)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = y
	Fn9878(m, a+288, a+80, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if z&4294967167 != 67 {
		goto f
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = B
g:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = F
	h = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	Fn9878(m, a+256, a+32, a+16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if I&4294967167 != 67 {
		goto h
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = K
d:
	j = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4687006138342834176
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4688863488360054784
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4688864175554822144
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	Fn10143(m, l0, 5, a+112)
	b = m.M
	m.G0 = a + 2368
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = D
	Fn9072(m, a+208, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	L = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	Fn9072(m, a+208, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3631(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, z, A int32
	var c, B, C, D, E, F, G, H, I, J, K, f, L, N, O, P int64
	var e, Q, R, S, g, d, h, i, j, k, T, U int64
	var l, n, o, p float64
	q = m.G0
	a = q - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(r-(a+336)) < 131073 {
		goto d
	}
	Fn8678(m, a+336)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
e:
	D = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = E
	Fn10157(m, a+304, a+176, 430584, 3735528)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
	Fn10157(m, a+288, a+160, 98328, 3735600)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	Fn9881(m, a+272, a+144, a+128)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if 1 < uint64(f+-1) {
		goto f
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+272))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto b
	}
g:
	m.G0 = a + 2384
	return
a:
	return
h:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	i = 4691214656537100288
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	k = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9118(m, a+256, a+64, a+48, a+32, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	Fn10015(m, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	Fn10157(m, a+320, a+96, 317016, 3735456)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(l0))) = Q
	if 1 < uint64(e+-1) {
		goto i
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+320))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto e
	}
c:
	goto h
f:
	if f == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	w = Fn10003(m, a+112)
	b = m.M
	if w != 0 {
		goto g
	}
	goto b
i:
	if e == 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	y = Fn10003(m, a+80)
	b = m.M
	if y != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn3828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, s, t, u, v, w, g, c, x, y, z int32
	var h, A, B, d, C, D, i, E, F, j, G, H, I, J, e, k int64
	var K, L, N, O, P, Q, R, S, l, T, U, V int64
	var n, W, X, f, o, Y float64
	p = m.G0
	a = p - 2256
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+192)) < 131073 {
		goto d
	}
	Fn8678(m, a+192)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	Fn10157(m, a+2240, a+144, 207456, 4016904)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	n = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = n
	if d == 0 {
		goto a
	}
	if d != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto a
	}
e:
	C = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = D
	Fn10157(m, a+2240, a+128, 151256, 4016976)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if i == 0 {
		goto a
	}
	if i != 7 {
		goto f
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto a
	}
f:
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	Fn10157(m, a+2240, a+112, 211256, 4017048)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	if j == 0 {
		goto a
	}
	if j != 7 {
		goto g
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto a
	}
g:
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	Fn10157(m, a+2240, a+96, 3152, 4017120)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	f = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	e = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	Fn10157(m, a+160, a+80, 211256, 4017192)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = f
	k = *(*int64)(unsafe.Add(b, uint32(a)+168))
	o = *(*float64)(unsafe.Add(b, uint32(a)+160))
	if e != 1 {
		goto h
	}
	if k != 1 {
		goto a
	}
	if base.F64_eq(f, o) != 0 {
		goto c
	}
a:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
i:
	m.G0 = a + 2256
	return
b:
	return
c:
	T = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	Fn10157(m, a+2240, a, 151256, 4017264)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	V = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = V
	*(*float64)(unsafe.Add(b, uint32(l0))) = Y
	goto i
h:
	g = base.I32_wrap_i64(k)
	c = base.I32_wrap_i64(e)
	if c&-129 != 67 {
		goto j
	}
	if g&-129 == 67 {
		goto k
	}
j:
	if c != g {
		goto a
	}
	if c != 4 {
		goto l
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	x = Fn10146(m, a+64, a+48)
	b = m.M
	if x == 0 {
		goto c
	}
	goto a
l:
	if base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	goto a
k:
	P = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	y = Fn10130(m, a+32, a+16)
	b = m.M
	if y == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A int32
	var c, B, C, d, D, E, F, G, H, I, J, K, L, N, e, O int64
	var P, f, g, Q, R, S, T, h, i, j, k, U, V int64
	var l, n, o, p float64
	q = m.G0
	b = q - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
h:
	d = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(d+-1) {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+272))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto j
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2336
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 214592, 4035624)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn10157(m, b+240, b+128, 97528, 4035696)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn9889(m, b+224, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(e+-1) {
		goto k
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+224))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto f
	}
g:
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn10157(m, b+192, b+32, 428544, 4035768)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	goto h
i:
	if d == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	t = Fn10003(m, b+160)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto l
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn10004(m, l0, b+64, b+48)
	a = m.M
	goto b
k:
	if e == 0 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	x = Fn10003(m, b+80)
	a = m.M
	if x == 0 {
		goto g
	}
	goto f
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn4074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var d, N, O, P, e, f, Q, R, S, T, U, V, g int64
	var W, X, h float64
	i = m.G0
	b = i - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	Fn10157(m, b+224, b+160, 97528, 3468912)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	n = Fn10129(m, b+144, 101704, 15)
	a = m.M
	if n == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn10157(m, b+208, b+128, 147544, 3468984)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
c:
	d = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	if base.I32_wrap_i64(d) != 0 {
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto f
	}
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn10157(m, b+176, b+64, 97528, 3469200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = Fn10129(m, b+48, 102208, 10)
	a = m.M
	if t == 0 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn10157(m, b+192, b+32, 368, 3469272)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	w = Fn10129(m, b, 6328, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if w != 0 {
		goto i
	}
	h = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
k:
	m.G0 = b + 2304
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn10157(m, b+208, b+112, 97528, 3469056)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	q = Fn10129(m, b+96, 104712, 15)
	a = m.M
	if q == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn10157(m, b+176, b+80, 136616, 3469128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	W = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = W
	goto c
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	Fn10157(m, b+192, b+16, 3152, 3469344)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
i:
	h = float64(0)
	goto j
}
func Fn4181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, e, f, c, s, g, t, u, v, w, x, y, h int32
	var z, A, B, C, D, E int32
	var F, G, i, H, I, J, j, k, K, L, N, O, l, d, n, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, o int64
	var ab float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	e = 2
	Fn9120(m, b+256, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = f + base.I32_trunc_sat_f64_u(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(s)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if g != 0 {
		goto c
	}
	t = Fn10115(m, 314776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(t)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn9394(m, b+224, b+160, 2225616, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	k = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9304(m, b+224, b+128, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 4689151835284439040
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	n = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9329(m, b+272, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn9166(m, b+224, b+48, 6328, b+32, 3653880, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	h = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = Fn10113(m, z+2508, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(A)
	B = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if B == h {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9166(m, b+224, b+16, 315416, b, 3653952, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2336
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
f:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4182(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, z, A int32
	var c, B, C, D, E, F, G, H, I, J, K, f, L, N, O, P int64
	var e, Q, R, S, g, d, h, i, j, k, T, U int64
	var l, n, o, p float64
	q = m.G0
	a = q - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(r-(a+336)) < 131073 {
		goto d
	}
	Fn8678(m, a+336)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
e:
	D = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = E
	Fn10157(m, a+304, a+176, 430584, 3735096)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
	Fn10157(m, a+288, a+160, 106808, 3735168)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	Fn9881(m, a+272, a+144, a+128)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if 1 < uint64(f+-1) {
		goto f
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+272))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto b
	}
g:
	m.G0 = a + 2384
	return
a:
	return
h:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	i = 4691214106781286400
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	k = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9118(m, a+256, a+64, a+48, a+32, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	Fn10015(m, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	Fn10157(m, a+320, a+96, 317016, 3735024)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(l0))) = Q
	if 1 < uint64(e+-1) {
		goto i
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+320))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto e
	}
c:
	goto h
f:
	if f == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	w = Fn10003(m, a+112)
	b = m.M
	if w != 0 {
		goto g
	}
	goto b
i:
	if e == 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	y = Fn10003(m, a+80)
	b = m.M
	if y != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn4248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var r, a, s, t, g, c, u, h, v, w, x, y, z, A, i, B int32
	var j, k, C, D, E, F, G, d, H, I, J, K, L, N, e, l int64
	var O, P, Q, R, S, n, f, o, p, T, U, V, W, X int64
	var q, Y, Z, aa float64
	r = m.G0
	a = r - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+480)) < 131073 {
		goto b
	}
	Fn8678(m, a+480)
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
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	q = *(*float64)(unsafe.Add(b, uint32(h)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = q
	Fn9120(m, a+432, 2)
	b = m.M
	Y = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = Y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	C = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	Fn10157(m, a+400, a+240, 721928, 5516952)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	Fn10157(m, a+384, a+224, 722080, 5517024)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	Fn10157(m, a+368, a+208, 710072, 5517096)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	H = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	Fn9876(m, a+352, a+192, a+176, a+160, a+144)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = Z
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	O = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = l
	S = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	Fn9876(m, l0, a+128, a+112, a+96, a+80)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	i = g + A
	aa = *(*float64)(unsafe.Add(b, uint32(i)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = aa
	n = int64(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = n
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	o = 4694346684128296960
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	T = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	W = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a))) = X
	Fn9933(m, a+256, a+64, a+48, a+32, a+16, a)
	b = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = a + 2528
		return
	}
a:
	return
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var r, a, s, t, g, c, u, h, v, w, x, y, z, A, i, B int32
	var j, k, C, D, E, F, G, d, H, I, J, K, L, N, e, l int64
	var O, P, Q, R, S, n, f, o, p, T, U, V, W, X int64
	var q, Y, Z, aa float64
	r = m.G0
	a = r - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+480)) < 131073 {
		goto b
	}
	Fn8678(m, a+480)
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
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	q = *(*float64)(unsafe.Add(b, uint32(h)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = q
	Fn9120(m, a+432, 2)
	b = m.M
	Y = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = Y
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	C = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	Fn10157(m, a+400, a+240, 721928, 5510688)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	Fn10157(m, a+384, a+224, 722080, 5510760)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	Fn10157(m, a+368, a+208, 710072, 5510832)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	H = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	Fn9876(m, a+352, a+192, a+176, a+160, a+144)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = Z
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	O = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = l
	S = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	Fn9876(m, l0, a+128, a+112, a+96, a+80)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	i = g + A
	aa = *(*float64)(unsafe.Add(b, uint32(i)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = aa
	n = int64(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = n
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	o = 4694346684128296960
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	T = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	W = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a))) = X
	Fn9933(m, a+256, a+64, a+48, a+32, a+16, a)
	b = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = a + 2528
		return
	}
a:
	return
}
func Fn4422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, s, t, u, v, w int32
	var c, f, g, x, y, z, A, B, C, D, E, h, i, j, F, G int64
	var H, I, J, K, k, l, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z int64
	var aa float64
	n = m.G0
	b = n - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	e = base.B2i32(2 < uint32(d&-5)) & base.B2i32(d&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(e)
	if e == 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if f == 0 {
		goto e
	}
	if f != 7 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto d
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
f:
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	r = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if r == 0 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn10157(m, b+208, b+160, 368, 3673032)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l6))) = i
c:
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn4421(m, b+272, l1, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn10157(m, b+256, b+128, 427440, 3674472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2336
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	Fn10157(m, b+240, b+192, 97528, 3672960)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	goto f
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l6))) = j
	goto c
h:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto i
}
func Fn4449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, d, q, r, s, t, u, v, w, x, y int32
	var c, g, h, z, A, B, C, D, E, F, G, e, H, i, j, k int64
	var I, J, K, L, N, O, P, Q int64
	var R, S, f float64
	l = m.G0
	a = l - 4416
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	d = p + l1
	R = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = R
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	S = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = S
	h = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	Fn9876(m, a+304, a+160, a+144, a+128, a+112)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn10157(m, a+256, a+96, 210600, 5892792)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	Fn9067(m, a+2368, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	f = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = f
	H = int64(*(*uint32)(unsafe.Add(b, uint32(a)+312)))
	if base.I32_wrap_i64(e) != 4 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	j = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	Fn9085(m, a+224, a+64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = L
	Fn9558(m, a+208, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	if H == 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	Fn9166(m, a+2368, a+16, 210600, a, 5892864, 1)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 33030144 <= uint32(a+2368) {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(w-(a+2368)) < 131073 {
		goto c
	}
	Fn8678(m, a+2368)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 4416
	return
a:
	return
d:
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4607182418800017408
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = k
	if e != k {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_add(f, float64(1))
	goto f
g:
	Fn10017(m, 42, 96824)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4473(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w int32
	var c, x, d, e, f, y, z, A, g, B, C, h, D, E, F, G int64
	var i, j, H, I, k, J, K, L, N, O, P, Q, R, S int64
	var T, U, V float64
	l = m.G0
	a = l - 2368
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+304)) < 131073 {
		goto c
	}
	Fn8678(m, a+304)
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
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	if d == c {
		goto d
	}
	if d != 7 {
		goto e
	}
	T = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto d
	}
e:
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	f = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	Fn9883(m, a+272, a+176, a+160)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if A != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 1
	U = *(*float64)(unsafe.Add(b, uint32(a)+272))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_add(U, float64(1))
g:
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = G
	Fn9877(m, a+288, a+112, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	j = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	H = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	Fn9883(m, a+240, a+80, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 0
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = k
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if J != k {
		goto h
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+240))
	if base.F64_le(V, float64(0)) != 0 {
		goto b
	}
i:
	P = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = S
	Fn9877(m, l0, a+16, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	m.G0 = a + 2368
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	B = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	h = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn9558(m, a+256, a+144, a+128)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto j
h:
	K = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = O
	t = Fn10149(m, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < t {
		goto i
	}
	goto b
	goto b
}
func Fn4542(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q int32
	var c, e, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K, L, N, O, f, g, d, P, Q, R, S int64
	var T float64
	h = m.G0
	a = h - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto c
	}
e:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn10157(m, a+272, a+64, 227976, 3246936)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	Fn10157(m, a+256, a+48, 288336, 3247008)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if v&4294967167 != 67 {
		goto f
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = x
g:
	A = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if C&4294967167 != 67 {
		goto h
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
i:
	H = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if J&4294967167 != 67 {
		goto j
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = L
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4688697462104260608
	P = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4688697874421121024
	R = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4688698286737981440
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4688698561615888384
	Fn10143(m, l0, 7, a+80)
	b = m.M
	m.G0 = a + 2336
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	Fn9072(m, a+192, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = G
	Fn9072(m, a+192, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	N = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	Fn9072(m, a+192, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, e, w, x, y, z, A int32
	var d, f, g, h, B, C, D, E, F, G, H, I, J, K, L, i int64
	var j, k, l, n, c, o, N, O, P, Q, p int64
	var R, S, q, T float64
	r = m.G0
	b = r - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(f) != 4 {
		goto d
	}
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9070(m, b+256, 3, b+112, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+256))
	q = R
e:
	if base.F64_lt(q, float64(0)) != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if w != 1 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn8709(m, b+256, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ne(T, float64(0)) != 0 {
		goto f
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if H&4294967167 != 67 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
h:
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4683960766011801600
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4683963789668777984
	Fn10143(m, b+272, 3, b+192)
	a = m.M
	l = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn9118(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
j:
	m.G0 = b + 2352
	return
a:
	return
d:
	if f == 1 {
		e = l5
		goto k
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn9067(m, b+256, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = b + 256
k:
	S = *(*float64)(unsafe.Add(a, uint32(e)))
	q = base.F64_div(float64(1), S)
	goto e
g:
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn9072(m, b+256, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto j
}
func Fn4815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, v, w, x, y int32
	var z, A, B float64
	var g, C, d, D, E, F, G, H, I, h, J, i, j, e, K, L int64
	var N, O, k, P, l, n, f, Q, R, S, T, U, V, W, X, Y int64
	var Z int64
	o = m.G0
	b = o - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = z
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	Fn10157(m, b+336, b+256, 6328, 2905584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	Fn9876(m, b+304, b+240, b+224, b+208, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = A
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn10157(m, b+304, b+176, 6328, 2905656)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Fn9876(m, b+304, b+160, b+144, b+128, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = B
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Fn10157(m, b+304, b+96, 6328, 2905728)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+304, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2416
	return
a:
	return
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto d
}
func Fn4885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, s, t, d, u, v, w, x, y, z, A, B int32
	var C, D int32
	var e, E, F, G, H, f, I, J, c, g, h, i, K, j, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var k, l, ac, n, ad, ae float64
	o = m.G0
	b = o - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn9886(m, b+272, b+208, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(f+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v != 33 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	if w != 0 {
		n = float64(87944)
		goto h
	}
	x = Fn9392(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = base.F64_convert_i32_u(x)
h:
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = n
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn9164(m, b+288, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9887(m, b+288, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	ae = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(l0))) = ae
k:
	m.G0 = b + 2352
	return
a:
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t + l1
	ac = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	g = 4692887563478761472
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn9870(m, l0, b+160, b+144, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
f:
	if f == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	s = Fn10003(m, b+176)
	a = m.M
	if s == 0 {
		goto d
	}
	goto c
g:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9034(m, b+288, b+112, 30, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn9901(m, b+288, b+64, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, A, B, C, D, j, k, E, F, l, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, n int64
	var X, b, o, p, d, e, Y, f, h, Z, q, r, s, t, aa, u int32
	var ab, ac, c, ad, v, ae, w, x, af, ag, ah, ai, aj, ak, g, al int32
	var am, an int32
	var ao, ap, y, z float64
	_ = am
	i = 0
	X = m.G0
	b = X - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if o != 0 {
		goto f
	}
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if A == 7 {
		goto g
	}
	e = p
h:
	if e == 0 {
		f = p
		goto i
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = Y
i:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[40])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	q = d + Z
	r = h & 65535
	s = r << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	ap = *(*float64)(unsafe.Add(a, uint32(q+s+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = ap
j:
	j = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if u == 1 {
		goto k
	}
	if u != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(l+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+112))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto b
	}
a:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 128
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	V = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn10015(m, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ak = m.G0
	g = ak - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	am = Fn9991(m, al, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	if o != 1 {
		goto n
	}
	goto e
g:
	e = base.I32_trunc_sat_f64_u(ao)
	goto h
d:
	t = l1 + 16
	C = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn9162(m, b+80, b+64, 487888, 4348392)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto j
	}
c:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ah != 0 {
		goto m
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = ai
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn10157(m, b+96, b+32, 5336, 4348464)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	goto e
b:
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn10157(m, b+96, b, 3152, 4348536)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = O
	c = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if c == 0 {
		goto a
	}
	ad = 0
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	if v == ad {
		goto a
	}
	if uint32(c) < uint32(v) {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, _consts[44]))
	w = int32(uint32(c) >> 5)
	x = ae + w&134217472 + w&224
	P = *(*int64)(unsafe.Add(a, uint32(x)))
	Q = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if P&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Q^-1) == 0 {
		goto a
	}
o:
	af = *(*int32)(unsafe.Add(a, _consts[45]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(c)>>9)))) = uint8(ag)
	goto a
l:
	if l == 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	ab = Fn10003(m, b+16)
	a = m.M
	if ab == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5074(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, f, u, v, w, x, y, z, A, g, B, C int32
	var c, h, i, j, k, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X int64
	var e, Y, l, n, Z, o, aa, p, q, d float64
	r = m.G0
	a = r - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+272)) < 131073 {
		goto c
	}
	Fn8678(m, a+272)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	e = float64(0)
	h = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	f = base.I32_wrap_i64(h)
	if uint32(f&-5) < 3 {
		d = e
		goto b
	}
	if f&-129 == 67 {
		d = e
		goto b
	}
	if h&4294967295 != 7 {
		goto g
	}
	Y = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		d = e
		goto b
	}
g:
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	j = 4680891479302864896
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	Fn8778(m, a+192, a+160)
	b = m.M
	k = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(k+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+192))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
e:
	O = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = R
	Fn9881(m, a+240, a+64, a+48)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
i:
	S = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = T
	y = Fn10129(m, a+32, 211904, 15)
	b = m.M
	if y == 0 {
		d = e
		goto b
	}
	U = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	Fn8763(m, a+208, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if A != 7 {
		goto f
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+208))
	g = base.I32_trunc_sat_f64_u(Z)
	if g != 0 {
		goto f
	}
	if g != 0 {
		goto j
	}
	o = float64(1)
k:
	d = o
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2320
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn10157(m, a+224, a+128, 96720, 2927112)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = N
	Fn9870(m, a+240, a+112, a+96, a+80)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto i
h:
	if k == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	u = Fn10003(m, a+144)
	b = m.M
	if u == 0 {
		goto e
	}
	goto d
f:
	W = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = X
	Fn8763(m, a+176, a)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+176))
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto l
	}
	p = float64(1)
m:
	C = *(*int32)(unsafe.Add(b, uint32(a)+184))
	if C == 7 {
		goto n
	}
	q = float64(0)
o:
	d = q
	goto b
j:
	o = float64(0)
	goto k
l:
	p = float64(0)
	goto m
n:
	q = p
	goto o
}
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, t, f, u, v, w, x, y int32
	var d, z, A, e, g, B, C, D, E, F, G, H, I, h, i, j int64
	var c, k, l, n, J, K, L, N, O, P, Q, R, S, T int64
	var U, V float64
	o = m.G0
	b = o - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch r {
	case 0:
		goto d
	default:
	case 2:
		goto b
	}
e:
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	s = Fn10129(m, b+176, 452168, 4)
	a = m.M
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	f = t + l1
	V = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = V
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn9870(m, b+368, b+128, b+112, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if E&4294967167 != 67 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
g:
	h = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4692474284545671168
	Fn10143(m, b+336, 3, b+256)
	a = m.M
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	n = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn9118(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn10015(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn10004(m, l0, b+160, b+144)
	a = m.M
i:
	m.G0 = b + 2448
	return
d:
	U = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto b
	}
	goto e
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	Fn9072(m, b+304, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto i
}
func Fn5254(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, v, w, c, x, y, z, A, B, C, D, d int32
	var e, E, F, G, H, I, J, f, g, h, i, j, k, l, n, K int64
	var L, o, N, p, O, P, q, Q, R, S, T, U, V int64
	var W, X, Y float64
	r = m.G0
	a = r - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	Fn10157(m, a+272, a+160, 139696, 4907472)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	v = Fn10129(m, a+144, 102208, 10)
	b = m.M
	if v != 0 {
		c = l1
		goto d
	}
	I = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	Fn10157(m, a+240, a+128, 594416, 4907544)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = a + 240
d:
	f = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn10157(m, a+224, a+112, 183536, 4907616)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	Fn10157(m, a+256, a+96, 621704, 4907688)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	Fn10157(m, a+208, a+80, 128040, 4907760)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	K = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = L
	Fn10157(m, a+208, a+64, 128016, 4907832)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = o
	N = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = N
	if o != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 1
	W = *(*float64)(unsafe.Add(b, uint32(a)+240))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = base.F64_add(W, float64(1))
f:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if Q != 1 {
		goto c
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if R != 1 {
		goto c
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+272))
	Y = *(*float64)(unsafe.Add(b, uint32(a)+192))
	d = base.F64_gt(X, Y)
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = a + 2336
	return
a:
	return
e:
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	O = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = P
	q = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	Fn9558(m, a+192, a+48, a+32)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
c:
	S = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	C = Fn10149(m, a+16, a)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = base.B2i32(C == 1)
	goto g
}
func Fn5622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, h, f, g, y, c, i, z, A, B, C, D int32
	var E, F, G, H, I int32
	var d, j, J, K, L, N, O, k, P, Q, R, S, T, U, V, W int64
	var l, n, X, Y, o, e, p, q, Z, aa, ab, ac, ad, ae, r int64
	var af, ag, s, t float64
	u = m.G0
	b = u - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	h = x + l1
	af = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = af
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	f = b + 304
	g = b + 216
	y = m.G0
	c = y - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if i == 6 {
		goto e
	}
	if i != 33 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	Fn8721(m, c+32, c+16)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(k+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+304))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto b
	}
h:
	Fn9120(m, b+368, 4)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn10157(m, b+352, b+184, 376, 5266752)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	Fn9306(m, b+288, b+168, b+152)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -2251799813685248
	l = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	X = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	Fn9895(m, b+336, b+136, b+120, b+104, 0, b+280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	Fn8869(m, b+320, b+88, b+72, b+56)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	Fn5620(m, b+288, b+40, b+24, b+8)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2448
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(ag))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(B)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if k == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	C = Fn10003(m, b+200)
	a = m.M
	if C != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, h, f, g, x, c, i, y, z, A, B, C int32
	var D, E, F, G, H int32
	var d, j, I, J, K, L, N, k, O, P, Q, R, S, T, U, V int64
	var l, n, W, X, o, e, p, q, Y, Z, aa, ab, ac, ad int64
	var ae, af, r, s float64
	t = m.G0
	b = t - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	h = w + l1
	ae = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ae
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	f = b + 304
	g = b + 216
	x = m.G0
	c = x - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if i == 6 {
		goto e
	}
	if i != 33 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	Fn8721(m, c+32, c+16)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(k+-1) {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
h:
	Fn9120(m, b+336, 4)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	Fn10157(m, b+320, b+184, 376, 5269416)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn9306(m, b+288, b+168, b+152)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -2251799813685248
	l = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	Fn9895(m, b+368, b+136, b+120, b+104, 0, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	Fn8869(m, l0, b+88, b+72, b+56)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn5620(m, b+288, b+40, b+24, b+8)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(af))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(A)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if k == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	B = Fn10003(m, b+200)
	a = m.M
	if B != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, g, e, f, y, d, h, z, A, B, C int32
	var D, E, F, G, H int32
	var c, i, j, k, l, I, J, K, L, N, n, O, P, Q, R, S int64
	var T, U, V, o, p, W, X, Y, Z, aa, ab, ac, ad, q int64
	var ae, af, r, s float64
	t = m.G0
	b = t - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	i = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	Fn8869(m, b+384, b+216, b+200, b+184)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	g = x + l1
	ae = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ae
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	e = b + 256
	f = b + 168
	y = m.G0
	d = y - 48
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	Fn8721(m, d+32, d+16)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	Fn8779(m, e, d)
	a = m.M
d:
	m.G0 = d + 48
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(n+-1) {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+256))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
h:
	Fn9120(m, b+352, 4)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn10157(m, b+336, b+136, 376, 5266824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	Fn9306(m, b+240, b+120, b+104)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -2251799813685248
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn9895(m, b+320, b+88, b+72, b+56, 0, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn5620(m, b+240, b+40, b+24, b+8)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2448
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(af))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(B)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if n == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	C = Fn10003(m, b+152)
	a = m.M
	if C != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, d, V, W, X, Y, e, Z, aa, ab, ac, f int64
	var g, h, i, j float64
	k = m.G0
	b = k - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+288)) < 131073 {
		goto e
	}
	Fn8678(m, b+288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	Fn5834(m, b+2336, l1, b+208, b+192, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn10157(m, b+272, b+160, 455032, 5383824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn10157(m, b+256, b+144, 703840, 5383896)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	r = Fn10129(m, b+128, 703864, 10)
	a = m.M
	if r != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn10157(m, b+240, b+112, 455032, 5383968)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn10157(m, b+224, b+96, 703840, 5384040)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	u = Fn10129(m, b+80, 703880, 15)
	a = m.M
	if u == 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn5832(m, b+2336, l1, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(d+-1) {
		goto f
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto c
	}
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn10015(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2352
	return
c:
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn5833(m, b+2336, l1, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(e+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto b
	}
	goto d
f:
	if d == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	w = Fn10003(m, b+48)
	a = m.M
	if w != 0 {
		goto b
	}
	goto c
g:
	if e == 0 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	y = Fn10003(m, b+16)
	a = m.M
	if y == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, d, v, w, x, e, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac int64
	var f, g float64
	h = m.G0
	a = h - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+352)) < 131073 {
		goto c
	}
	Fn8678(m, a+352)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	k = Fn9364(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(k)
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = v
	Fn10157(m, a+320, a+240, 96544, 2469408)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if o != 6 {
		goto e
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn8778(m, a+256, a+144)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if 1 < uint64(e+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+256))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn9870(m, a+304, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
h:
	m.G0 = a + 2400
	return
a:
	return
e:
	K = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	Fn10157(m, a+272, a+224, 96720, 6289296)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = U
	Fn9876(m, l0, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	Fn10157(m, a+288, a+112, 96720, 5433000)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	Fn9876(m, a+304, a+96, a+80, a+64, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
f:
	if e == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	p = Fn10003(m, a+128)
	b = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, d, e, f int64
	g = m.G0
	b = g - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	i = m.ExcPending
	if i != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn10157(m, b+304, b+144, 139696, 6053712)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	k = Fn10129(m, b+128, 597280, 4)
	a = m.M
	if k == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2368
	return
a:
	return
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+288, b+112, 139696, 6053784)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	n = Fn10129(m, b+96, 102208, 10)
	a = m.M
	if n == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn10157(m, b+272, b+80, 183536, 6053856)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn10157(m, b+256, b+64, 111736, 6053928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto c
f:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn10157(m, b+272, b+48, 594416, 6054000)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn10157(m, b+256, b+32, 183536, 6054072)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	Fn10157(m, b+240, b+16, 111736, 6054144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if P&4294967167 != 67 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
d:
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	e = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	Fn10143(m, l0, 3, b+160)
	a = m.M
	goto c
g:
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn9072(m, b+208, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, r, d, e, s, t, u, v, w, x, y, z, A int32
	var f, c, B, C, D, E, F, g, G, H, I, J, K, L, h, N int64
	var O, P, Q, i, j, R, S, T, U, V, W int64
	var X, k, l, Y, n, o float64
	p = m.G0
	b = p - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	X = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = X
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn9876(m, b+240, b+160, b+144, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(g+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+240))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2304
	return
a:
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn10157(m, b+224, b+80, 466568, 4239240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if v != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	Y = *(*float64)(unsafe.Add(a, uint32(b)+224))
	w = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(Y))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(w)
j:
	h = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(h+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+208))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
l:
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn10157(m, b+176, b+32, 466568, 4239312)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	goto f
e:
	if g == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	t = Fn10003(m, b+96)
	a = m.M
	if t == 0 {
		goto b
	}
	goto d
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn9872(m, b+208, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
k:
	if h == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	y = Fn10003(m, b+48)
	a = m.M
	if y == 0 {
		goto b
	}
	goto l
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto h
}
func Fn6995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, h, c, d, F, e, f, G, i int32
	var j, k, H, I int32
	var l, n, o, J, K, p, L, N, q, r, O, P, Q, R, g, S int64
	var T, U, V, W, X, Y, s, t, Z, aa int64
	var u, v, w, x, ab, ac float64
	y = m.G0
	b = y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	l = 4639165013028765696
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn9906(m, b+208, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(p+-1) {
		goto i
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
e:
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	if 1 < uint64(g+-1) {
		goto j
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+208))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto c
	}
f:
	m.G0 = b + 2272
	return
a:
	return
b:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn9906(m, b+160, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	goto e
i:
	if p == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	C = Fn10003(m, b+96)
	a = m.M
	if C != 0 {
		goto e
	}
	goto b
c:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V == 7 {
		goto k
	}
	d = h
l:
	if d == 0 {
		e = h
		goto m
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
m:
	if e == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[52])))
	if int32(uint32(f)>>16) != e {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + G
	j = f & 65535
	k = j << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	ac = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ac
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9881(m, l0, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
j:
	if g == 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	E = Fn10003(m, b+48)
	a = m.M
	if E != 0 {
		goto f
	}
	goto c
k:
	d = base.I32_trunc_sat_f64_u(ab)
	goto l
g:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9162(m, b+160, b+32, 267976, 3080904)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681583072116736000
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 180600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2166648, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 99632, 2771880)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2771952)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn7225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, c, f, d, x, y, z, A, B, C, D, E int32
	var F int32
	var G float64
	var g, e, h, i, H, I, J, j, k, l, K, L, N, n, o, p int64
	var O, P, Q, q, r, s, R, S, T int64
	t = m.G0
	b = t - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	f = w + c
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = G
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn10113(m, d+4175, c)
	a = m.M
	e = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
	y = Fn10113(m, d+4177, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	h = 4692093303766646784
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(y)
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn9183(m, b+240, b+176, b+160, b+144, -773827130)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn10113(m, d+4178, c)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	k = 4689017694865850368
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(A)
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn9183(m, b+240, b+128, b+112, b+96, -1033563385)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn10113(m, d+4179, c)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = 4684172422000148480
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(C)
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn9183(m, b+240, b+80, b+64, b+48, 1652109005)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn10113(m, d+4181, c)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	r = 4692093990961414144
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(E)
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9183(m, b+240, b+32, b+16, b, 702652241)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2336
		return
	}
a:
	return
}
func Fn7261(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q int32
	var c, e, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K, L, N, O, f, g, d, P, Q, R, S int64
	var T float64
	h = m.G0
	a = h - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto c
	}
e:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn10157(m, a+272, a+64, 271056, 3116112)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	Fn10157(m, a+256, a+48, 271072, 3116184)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if v&4294967167 != 67 {
		goto f
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = x
g:
	A = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if C&4294967167 != 67 {
		goto h
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
i:
	H = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if J&4294967167 != 67 {
		goto j
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = L
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4688400868842668032
	P = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4688401968354295808
	R = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4688402380671156224
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4687509439790448640
	Fn10143(m, l0, 7, a+80)
	b = m.M
	m.G0 = a + 2336
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	Fn9072(m, a+192, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = G
	Fn9072(m, a+192, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	N = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	Fn9072(m, a+192, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681747998860902400
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 186408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2172912, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 102032, 2795856)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2795928)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn7743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B int32
	var c, d, e, C, D, E, F, G, H, I, J, f, K, L, N, O int64
	var g, h, i, P, Q, j, k, l, n, R, S, T, U, V, W, X int64
	var Y int64
	var o, p float64
	q = m.G0
	b = q - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	Fn9900(m, b+304, b+192, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn10157(m, b+288, b+160, 104176, 4046280)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn9881(m, b+240, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(f+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+240))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto b
	}
f:
	h = 4683475331628138496
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn9900(m, b+224, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn10157(m, b+224, b+64, 453800, 4046352)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn9881(m, b+272, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2368
	return
a:
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto c
e:
	if f == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	w = Fn10003(m, b+112)
	a = m.M
	if w != 0 {
		goto f
	}
	goto b
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto c
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto c
}
func Fn7811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, d, r, s, t, u, v, w, e, f, h, i int32
	var x, y, z int32
	var c, j, k, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, l, P, Q, R, S, T, U, V, W, X, Y, Z, n int64
	var aa, ab, ac float64
	o = m.G0
	b = o - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	aa = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aa
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	ab = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ab
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	Fn9876(m, b+320, b+224, b+208, b+192, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if s != 72 {
		goto d
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+320))
	t = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ac))+12))
	if t == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn10157(m, b+304, b+96, 111680, 6184680)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn9870(m, b+256, b+80, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2416
	return
a:
	return
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	Fn10157(m, b+288, b+160, 111680, 6328680)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	Fn9870(m, b+256, b+144, b+128, b+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	e = Fn10049(m, w, 72)
	a = m.M
	f = g + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	h = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + h
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn10109(m, e, i, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(e)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn9301(m, b+256, b+h, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, j, c, d, E, e, h, F, k, l, n, G int32
	var H, o, f, I, g, i, J, p, q, r, K, L int32
	var N, O, P, Q, R, S, s, t, u, v, T, U, V, W, X, Y int64
	var Z, aa, w, x, y, z, ab, ac, ad, ae int64
	var af, ag, ah, ai float64
	A = m.G0
	b = A - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn9907(m, b+224, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[58])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + F
	l = h & 65535
	n = l << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	ag = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ag
i:
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9876(m, b+208, b+128, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[59])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + J
	q = i & 65535
	r = q << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	ai = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ai
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = 4681589669186502656
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(af)
	goto g
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn9162(m, b+208, b+144, 277192, 3132384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ah)
	goto k
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn9162(m, b+208, b+64, 245008, 3132456)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, k, c, d, E, e, h, F, l, n, o, G, H int32
	var p, f, I, g, i, J, q, r, s, K, L int32
	var t, N, O, P, Q, j, R, S, T, U, V, W, X, u, v, w int64
	var x, Y, Z, aa, ab, ac, ad, y int64
	var ae, af, z, A, ag, ah float64
	B = m.G0
	b = B - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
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
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto h
	}
	d = k
i:
	if d == 0 {
		e = k
		goto j
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = E
j:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[60])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + F
	n = h & 65535
	o = n << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	af = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = af
k:
	j = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	if 1 < uint64(j+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+176))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2240
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ae)
	goto i
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn9162(m, b+144, b+112, 440760, 3782976)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
e:
	p = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 7 {
		goto m
	}
	f = p
n:
	if f == 0 {
		g = p
		goto o
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
o:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[61])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + J
	r = i & 65535
	s = r << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	ah = *(*float64)(unsafe.Add(a, uint32(q+s+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ah
g:
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9933(m, b+144, b+64, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	if j == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	H = Fn10003(m, b+96)
	a = m.M
	if H == 0 {
		goto b
	}
	goto e
m:
	f = base.I32_trunc_sat_f64_u(ag)
	goto n
f:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Fn9162(m, b+144, b+80, 442096, 3783048)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn7994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, c, v, w, x, d, i, y, z, e, A int32
	var B, j, k, C, h, l float64
	var f, n, D, E, F, o, G, H, g, p, I, J, K, q, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	r = m.G0
	b = r - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	c = u + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = B
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn9870(m, b+272, b+192, b+176, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(o+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+272))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto c
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2368
	return
b:
	return
c:
	C = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = C
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	Fn9870(m, b+224, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = h
	l = *(*float64)(unsafe.Add(a, uint32(b)+224))
	q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if q != 1 {
		goto i
	}
	e = base.B2i32(d == 1) & base.F64_eq(l, h)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(e)
	goto e
f:
	if o == 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	w = Fn10003(m, b+144)
	a = m.M
	if w != 0 {
		goto e
	}
	goto c
i:
	i = base.I32_wrap_i64(q)
	if i&-129 != 67 {
		goto j
	}
	if d&127 == 67 {
		L = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
		N = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
		O = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
		y = Fn10130(m, b+48, b+32)
		a = m.M
		e = y
		goto a
	}
j:
	if i != d {
		e = 0
		goto a
	}
	if d == 4 {
		Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
		R = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
		S = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
		z = Fn10146(m, b+80, b+64)
		a = m.M
		e = base.B2i32(z == 0)
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(h))
	goto a
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto h
}
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, h, d, g, v, e, w, x, y, z, A, B int32
	var C, i, c, D, E, j, F, G, H, I int32
	var f, k, l, J, K, L, n, o, p, q, N, O, P, Q, R, S int64
	var T, U, V, W int64
	var X, Y float64
	r = m.G0
	b = r - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	u = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, u, 2)
	a = m.M
	g = h + d
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = X
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	Fn9120(m, b+224, 2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	w = Fn10113(m, e+5922, d)
	a = m.M
	x = Fn10113(m, e+5923, d)
	a = m.M
	y = Fn10113(m, e+5924, d)
	a = m.M
	z = Fn10113(m, e+5925, d)
	a = m.M
	A = Fn10113(m, e+5926, d)
	a = m.M
	B = Fn10113(m, e+5927, d)
	a = m.M
	C = Fn10113(m, e+5928, d)
	a = m.M
	i = 7
	Fn9120(m, b+208, i)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = h + base.I32_trunc_sat_f64_u(Y)
	D = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	E = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(C)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	if j != 0 {
		goto d
	}
	F = Fn10115(m, 739952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(F)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn9394(m, b+160, b+112, 2488920, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = 4680772732047065088
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn8814(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2288
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto e
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto g
}
func Fn8184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, k, c, C, l, d, D, e, i, E, n, o, p int32
	var F, G, q, f, H, g, j, I, r, s, t, J, K int32
	var L, N, O, P, Q, u, v, h, R, S, T, U, V, W, X, Y int64
	var Z, aa, w, x, ab, ac, ad, ae, y int64
	var af, ag, ah, ai, aj float64
	z = m.G0
	b = z - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(l1)
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	l = c + C
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	af = *(*float64)(unsafe.Add(a, uint32(l)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if N == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = D
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[63])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + E
	o = i & 65535
	p = o << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	ah = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ah
i:
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn9933(m, b+176, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X == 7 {
		goto j
	}
	f = q
k:
	if f == 0 {
		g = q
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = H
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[64])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + I
	s = j & 65535
	t = s << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	aj = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aj
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9873(m, b+176, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2288
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ag)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn9162(m, b+176, b+144, 214592, 4171704)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ai)
	goto k
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9162(m, b+176, b+48, 214592, 4171776)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, k, d, g, F, c, l, G, H, I, J, K int32
	var L, N, O int32
	var h, n, P, Q, R, S, T, o, U, V, W, X, Y, Z, aa, ab int64
	var p, q, r, s, ac, i, t, u, v, w, ad, j, x, y, ae, af int64
	var ag, ah, z, A, e, f float64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	k = E + l1
	ag = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ag
	n = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	d = b + 160
	g = b + 112
	F = m.G0
	c = F - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l == 6 {
		goto j
	}
	if l != 33 {
		goto k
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
	Fn8779(m, d, c)
	a = m.M
e:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(o+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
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
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(ah))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(I)>>4) & 1)
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	Fn9120(m, b+192, 4)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Fn10157(m, b+176, b+80, 376, 6046080)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn9306(m, b+144, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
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
	r = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(r) {
		goto n
	}
	s = r
o:
	i = s
h:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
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
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto q
	}
	w = v
r:
	j = w
i:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9895(m, l0, b+32, b+16, b, 2, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = b + 2272
	return
l:
	if o == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	J = Fn10003(m, b+96)
	a = m.M
	if J == 0 {
		goto g
	}
	goto f
b:
	i = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
m:
	if base.F64_ge(e, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	ac = Fn9997(m, e)
	a = m.M
	i = ac
	goto h
n:
	s = 9221120237041090560
	goto o
c:
	j = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
p:
	if base.F64_ge(f, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
t:
	ad = Fn9997(m, f)
	a = m.M
	j = ad
	goto i
q:
	w = 9221120237041090560
	goto r
}
func Fn8326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, k, c, e, A, f, i, B, l, n, o, C, D int32
	var p, g, E, h, j, F, q, r, s, G, H, I int32
	var d, J, K, L, N, t, u, O, P, Q, R, v, w, S, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah float64
	x = m.G0
	b = x - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto e
	}
	e = k
f:
	if e == 0 {
		f = k
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = A
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[67])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + B
	n = i & 65535
	o = n << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	af = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = af
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn10157(m, b+192, b+112, 428672, 3680088)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto i
	}
	g = p
j:
	if g == 0 {
		h = p
		goto k
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = E
k:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[68])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + F
	r = j & 65535
	s = r << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	ah = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ah
l:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Fn9876(m, b+160, b+80, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto m
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2272
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(ae)
	goto f
c:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn9162(m, b+144, b+128, 268120, 3680016)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	g = base.I32_trunc_sat_f64_u(ag)
	goto j
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn9162(m, b+144, b+96, 214592, 3680160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto n
}
func Fn8335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, g, d, c, h, i, v, w, e, x, j, y, z int32
	var A, B int32
	var k, C, f, l, n, o, D, E, F, G, p, H, I, J, K, L int64
	var N, O, q int64
	var r, P float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	g = 14
	Fn9120(m, b+160, g)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = d + base.I32_trunc_sat_f64_u(r)
	f = 4692362134359638016
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4692180852380008448
	l = 4692198444566052864
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4692300974025342976
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4692286542935228416
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4692263315752091648
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4692249159539884032
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600381
	n = 4692249434417790976
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4692362271798591488
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4692234728449769472
	h = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if i != 0 {
		goto c
	}
	v = Fn10115(m, 501680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(v)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn9394(m, b+112, b+80, 2304816, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn9120(m, b+144, 2)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+144))
	e = d + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = r
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(x)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if j != 0 {
		goto e
	}
	y = Fn10115(m, 501824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(y)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn9394(m, b+112, b+48, 2304888, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	if C != 0 {
		goto g
	}
	Fn10017(m, 42, 96824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto f
g:
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9166(m, b+112, b+16, 96504, b, 4375608, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2224
	return
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, g, c, t, i, u, v, d, w, x, y, z int32
	var e, A, j, B, C, D, k, E, F, G, H, I, J, l, n, f int64
	var o, p, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa float64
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = 2
	Fn9120(m, b+272, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(Y)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681762292512063488
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	if i != 0 {
		goto c
	}
	u = Fn10115(m, 188656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	Fn9394(m, b+224, b+176, 2175216, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = g + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+256, b+144, 102240, 2805720)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+224, b+128, 3152, 2805792)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9924(m, b+224, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
}
func Fn8449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, d, B, C, D, E, F int32
	var G, H, e, I, J, K, L, f, N, O, P, Q, g, R, S, T int64
	var U, h, V, W, i, X, Y int64
	var j, k, l, n, o, p, q, r, s, t, c float64
	u = m.G0
	b = u - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+160)) < 131073 {
		goto g
	}
	Fn8678(m, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn8450(m, b+144, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(e+-1) {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto h
	}
c:
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(f+-1) {
		goto l
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+144))
	n = float64(0)
	d = base.F64_gt(l, n) | base.F64_lt(l, n) ^ 1
i:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn8451(m, b+144, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto m
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+144))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto d
	}
j:
	if d == 0 {
		goto n
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(h+-1) {
		goto o
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto e
	}
p:
	c = float64(896336)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2208
	return
a:
	return
h:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn8450(m, b+144, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
k:
	if e == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	y = Fn10003(m, b+112)
	a = m.M
	if y == 0 {
		goto c
	}
	goto h
l:
	if base.B2i32(f == 0) != 0 {
		d = 1
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	A = Fn10003(m, b+80)
	a = m.M
	d = base.B2i32(A == 0)
	goto i
d:
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn8451(m, b+144, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
m:
	if g == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	C = Fn10003(m, b+48)
	a = m.M
	if C != 0 {
		goto j
	}
	goto d
n:
	i = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(i+-1) {
		goto q
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+144))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto b
	}
r:
	c = float64(896312)
	goto f
e:
	c = float64(896232)
	goto f
o:
	if h == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	E = Fn10003(m, b)
	a = m.M
	if E != 0 {
		goto p
	}
	goto e
b:
	c = float64(896256)
	goto f
q:
	if i == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	F = Fn10003(m, b+16)
	a = m.M
	if F != 0 {
		goto r
	}
	goto b
	goto b
}
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, b, B, C, D, g, E, F, G, h, i, H, j, k, l, I int32
	var J, K, n, L int32
	var N, O, P, c, o, e, p, d, q, f, r, s, t float64
	var u, v, w, Q, R, S, x, T, U, V, W, X, Y, Z, aa, y int64
	var z, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	A = m.G0
	b = A - 2304
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	g = D + l1
	N = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = N
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	O = *(*float64)(unsafe.Add(a, uint32(l7)))
	v = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn10157(m, b+192, b+144, 442360, 3791760)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn10157(m, b+176, b+128, 442592, 3791832)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if base.I32_wrap_i64(v) == 4 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if x&4294967295 == 4 {
		goto c
	}
	if v == 1 {
		c = O
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn9067(m, b+2288, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	c = P
d:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if x == 1 {
		j = b + 176
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9067(m, b+2272, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = b + 2272
g:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	t = base.F64_convert_i32_s(l & i)
j:
	n = base.F64_gt(t, float64(0))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(n)
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto l
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn10004(m, l0, b+16, b)
	a = m.M
m:
	m.G0 = b + 2304
	return
a:
	return
n:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	J = Fn10149(m, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = base.B2i32(J == 1)
	goto k
c:
	X = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn9070(m, b+2288, 6, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = z
	if y != z {
		goto n
	}
	t = s
	goto j
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		h = 0
		goto o
	}
	o = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), o)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto p
	}
	p = e
q:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
o:
	i = h
	goto f
p:
	p = base.F64_add(e, o)
	goto q
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto r
	}
	q = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), q)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto s
	}
	r = f
t:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
r:
	l = k
	goto i
s:
	r = base.F64_add(f, q)
	goto t
l:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto m
}
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, h, d, e, z, f, g, A, i, j, k int32
	var B, l, C, D, E int32
	var c, n, o, F, G, p, H, I, J, K, L, N, O, P, q, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, r int64
	var s, t, ab, ac, ad float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	n = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn9906(m, b+192, b+144, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(p+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+192))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2320
	return
a:
	return
d:
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto h
	}
	e = h
i:
	if e == 0 {
		f = h
		goto j
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
j:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[72])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + A
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	ac = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ac
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	l = d + l1
	ad = *(*float64)(unsafe.Add(a, uint32(l)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ad
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn10157(m, b+224, b+80, 237840, 3293664)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn10157(m, b+208, b+64, 141216, 3293736)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	if p == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	y = Fn10003(m, b+112)
	a = m.M
	if y == 0 {
		goto b
	}
	goto d
h:
	e = base.I32_trunc_sat_f64_u(ab)
	goto i
e:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn9162(m, b+160, b+96, 245448, 3293592)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, b, ap, F, G, f, H, I, aq, g, k, ar, as, at, u, au int32
	var J, v, o, av, aw, K, ax, ay, az, aA, L, N, w, p, aB, aC int32
	var aD, O, aE, h, l, aF, aG, aH, x, aI, P, y, q, aJ, aK, Q int32
	var aL, aM, aN, aO, r, R, S, T, z, U, aP, V, W, A, X, Y int32
	var Z, aa, aQ, s, i, aR, c, ab, aS, B, ac, C, ad, aT, aU, aV int32
	var d, aW int32
	var aX, aY, aZ, a0, a1, ae, a2, a3, a4, af, a5, a6, a7, a8, ag, a9 int64
	var ba, ah, bb, bc, bd, be, bf, D, bg, ai, n, bh, bi, bj, aj, bk int64
	var bl int64
	var bm, E, j, e, ak, al, am, t, an, bn float64
	_, _, _, _, _, _, _ = as, ax, aA, aG, aL, aO, aS
	ao = m.G0
	b = ao - 176
	m.G0 = b
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX&4294967167 != 67 {
		goto n
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
o:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	if base.I32_wrap_i64(ae) != 67 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 67
	bm = *(*float64)(unsafe.Add(a, uint32(b)+160))
	F = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(F)
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(G+F)))
	H = f + 4
	if uint32(H) < 8193 {
		goto p
	}
	I = 195
	aq = m.G0
	g = aq - 32
	m.G0 = g
	k = H
e:
	ar = *(*int32)(unsafe.Add(a, _consts[43]))
	if ar != 0 {
		goto q
	}
	Fn10023(m)
	a = m.M
	goto e
n:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	Fn9072(m, b+144, b+80)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto o
	}
b:
	return
d:
	be = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	Fn9112(m, b+96, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ak
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	bg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	s = b + 96
	i = b + 16
	aR = m.G0
	c = aR - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if ai == D {
		goto r
	}
	al = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(s))) = al
	if ai != 1 {
		goto t
	}
	am = *(*float64)(unsafe.Add(a, uint32(i)))
	n = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	bh = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bj
	ab = Fn10151(m, c+16, c)
	a = m.M
	if ab != 2 {
		d = ab
		goto a
	}
	aS = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto u
	}
	t = am
v:
	if base.I32_wrap_i64(n) == 2 {
		goto w
	}
	aj = n
x:
	B = base.I32_wrap_i64(aj)
	ac = B & -129
	if ac != 67 {
		goto f
	}
	if B != 1 {
		goto f
	}
	if base.F64_eq(t, float64(0)) != 0 {
		goto g
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	if d != 0 {
		goto y
	}
	an = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(s))) = an
t:
	m.G0 = c + 32
	bn = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(bn, float64(0)) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
h:
	m.G0 = b + 176
	return
c:
	R = G + r
	S = 0
	if S < f {
		goto B
	}
	T = S
C:
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	if f < 1 {
		goto D
	}
	z = R + 4
	U = f
	E = float64(0)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = E
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	bb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	bd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	Fn8877(m, b+128, b+64, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto i
	}
	A = base.I32_trunc_sat_f64_s(j)
F:
	if 255 < A {
		goto G
	}
	e = base.F64_convert_i32_s(A)
H:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto j
	}
	Z = base.I32_trunc_sat_f64_s(e)
I:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(Z)
	aa = U + -1
	if aa != 0 {
		z = z + 1
		U = aa
		E = base.F64_add(E, float64(1))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
D:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(r)
	goto d
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+11)>>3))+uint32(_consts[73]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[74]))))
	w = L * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	if uint32(aB) <= uint32(p) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75]))) = p + N
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(p)>>4)))) = uint8(aD)
	r = p
	goto c
K:
	r = K
	goto c
L:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	a6 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a6) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[41]))
	aA = Fn9991(m, az, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = g + 32
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75]))) = o + J
	aw = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(o)>>4)))) = uint8(I)
	K = o
	goto k
q:
	as = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[80]))
	a4 = *(*int64)(unsafe.Add(a, _consts[81]))
	af = a3 + a4
	a5 = Fn10050(m)
	a = m.M
	if af < a5 {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, af)
	a = m.M
N:
	if !(uint32(k) < 8193) {
		at = Fn10052(m, k, I)
		a = m.M
		K = at
		goto k
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[73]))))
	au = Fn10048(m, u)
	a = m.M
	if au == 0 {
		goto L
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[74]))))
	v = u * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	if uint32(av) <= uint32(o) {
		k = J
		goto e
	}
	goto M
J:
	O = 195
	aE = m.G0
	h = aE - 32
	m.G0 = h
	l = N
l:
	aF = *(*int32)(unsafe.Add(a, _consts[43]))
	if aF != 0 {
		goto O
	}
	Fn10023(m)
	a = m.M
	goto l
P:
	r = Q
	goto c
Q:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	ba = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(ba) >> 20)
	aN = *(*int32)(unsafe.Add(a, _consts[41]))
	aO = Fn9991(m, aN, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75]))) = q + P
	aK = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(q)>>4)))) = uint8(O)
	Q = q
	goto m
O:
	aG = 0
	a7 = *(*int64)(unsafe.Add(a, _consts[80]))
	a8 = *(*int64)(unsafe.Add(a, _consts[81]))
	ag = a7 + a8
	a9 = Fn10050(m)
	a = m.M
	if ag < a9 {
		goto S
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ag)
	a = m.M
S:
	if !(uint32(l) < 8193) {
		aH = Fn10052(m, l, O)
		a = m.M
		Q = aH
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[73]))))
	aI = Fn10048(m, x)
	a = m.M
	if aI == 0 {
		goto Q
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[74]))))
	y = x * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	if uint32(aJ) <= uint32(q) {
		l = P
		goto l
	}
	goto R
B:
	T = f
	goto C
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto T
	}
	V = 2147483647
U:
	if base.F64_ne(j, j) != 0 {
		goto V
	}
	W = V
W:
	A = W
	goto F
T:
	V = -2147483648
	goto U
V:
	W = 0
	goto W
j:
	if base.F64_lt(e, float64(0)) != 0 {
		goto X
	}
	X = 2147483647
Y:
	if base.F64_ne(e, e) != 0 {
		goto Z
	}
	Y = X
aa:
	Z = Y
	goto I
G:
	e = float64(32)
	goto H
X:
	X = -2147483648
	goto Y
Z:
	Y = 0
	goto aa
r:
	al = float64(1)
	goto s
u:
	t = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(am))
	goto v
g:
	ad = base.I32_trunc_sat_f64_u(t)
	if ad != 0 {
		goto ab
	}
	d = 1
	goto a
f:
	C = 0
	if B != 1 {
		d = C
		goto a
	}
	if ac != 67 {
		d = C
		goto a
	}
	if base.F64_ne(t, float64(0)) != 0 {
		d = C
		goto a
	}
	goto g
w:
	aj = 1
	goto x
ab:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+ad)))
	d = base.B2i32(aV == aT)
	goto a
y:
	an = float64(0)
	goto z
A:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn9091(m, l0, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn8860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, w, x, o, y, z, A, B, C, p, D, E, F, G, H, q int64
	var I, J, K, d, r, s, L, N, O, P int64
	var Q, b, e, c, f, R, g, h, t, S, T, i, j, u, U, V int32
	var W, k, l, v, X, Y int32
	var Z, aa, ab float64
	n = 0
	Q = m.G0
	b = Q - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	Z = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Z
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(f)
	if f == 195 {
		goto c
	}
	if f == 72 {
		goto d
	}
	if f != 67 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	g = Fn10049(m, R, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10109(m, g, t, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(g)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9287(m, b+304, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	aa = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ab
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = b + 336
	return
d:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	k = Fn10049(m, W, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	Fn10109(m, k, v, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(k)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9289(m, b+304, b+128, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	Fn10017(m, 42, 50064)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	i = Fn10049(m, T, 72)
	a = m.M
	j = e + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	Fn10109(m, i, u, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(i)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn9232(m, b+304, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
}
func Fn9285(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, g, h, l, n, o, p, q, r, s, t, u, i, j, v, w int64
	var k, x, y, z, A, B, C, D, d, e, E, F, G, H, I, J int64
	var K, L int64
	var N, a, f, O, P, Q, R, S int32
	var T float64
	c = 0
	N = m.G0
	a = N - 336
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(T) == 0) != 0 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	h = 4676594587861516288
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	Fn8791(m, a+304, a+176, a+160)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if o&4294967167 != 67 {
		goto d
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
e:
	t = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	i = 4676596786884771840
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	Fn8791(m, a+240, a+128, a+112)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = x
	if k&4294967167 != 67 {
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	d = 4676938735001010176
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	Fn9234(m, a+304, a+80, a+64)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	Fn9234(m, a+272, a+48, a+32)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn9234(m, l0, a+16, a)
	b = m.M
	m.G0 = a + 336
	return
b:
	Fn10017(m, 42, 48736)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	r = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	Fn9072(m, a+240, a+144)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
f:
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	Fn9072(m, a+240, a+96)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, af, ag, z, A, ah, ai, B, aj, ak, al, am, an, ao int64
	var ap, b, C, d, c, D, aq, ar, i, E, F, G, H, p, q, I int32
	var as, J, at, au, K, L, N, r, av, O, aw, ax, s, P, ay, Q int32
	var az, aA, R, aB, aC, j, S, t, u, T, U, aD, V, aE, aF, W int32
	var X, Y, aG, aH, aI, aJ, Z, aa, ab, f, ac, k, v, w, x, ad int32
	var ae, aK, aL, y int32
	var l, aM, g, h, n, e, aN float64
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn8778(m, b+112, b+64)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if z == o {
		e = l
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = base.I32_trunc_sat_f64_u(aM)
	if z != 7 {
		goto g
	}
	if C == 0 {
		e = l
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + C
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if D != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aq
i:
	E = i + -1
	if E < 0 {
		n = l
		R = D
		goto j
	}
	F = 12
	G = c + F
	H = i
	g = l
	p = i*F + d + -4
	q = E
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if I != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	J = d + as + q*20
	L = J
	N = J + 18
m:
	r = H + -1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(av)
	if A == 5 {
		h = g
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	O = Fn9209(m, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if base.F64_le(g, base.F64_convert_i32_s(O)) == 0 {
		h = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[82]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if s != 0 {
		goto n
	}
	P = G
o:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if s != 0 {
		goto p
	}
	Q = 20
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay+r*Q+16))))
	if az&2 != 0 {
		h = g
		goto b
	}
	h = base.F64_convert_i32_s(O + 1)
b:
	if 0 < r {
		H = r
		g = h
		p = p + -12
		q = q + -1
		goto k
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	n = h
	R = aA
j:
	if R&65535 != 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aB
s:
	S = j + -1
	if S < 0 {
		e = n
		goto a
	}
	t = j*12 + d + -4
	u = S
	T = j
t:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if U != 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = d + aD + u*20
	X = V
	Y = V + 18
v:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(aG)
	if B == 5 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	aH = Fn9209(m, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if base.F64_le(n, base.F64_convert_i32_s(aH)) == 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9300(m, b+80, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
d:
	Z = -1
	aa = T + Z
	if 0 < aa {
		t = t + -12
		u = u + Z
		T = aa
		goto t
	}
	e = n
a:
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto e
	}
	f = base.I32_trunc_sat_f64_u(e)
w:
	ac = base.I32_trunc_sat_f64_u(aN)
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	v = k + ac
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(f) {
		y = k
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(f) {
		y = k
		goto f
	}
	if uint32(w) < uint32(x) {
		goto x
	}
	ad = x
y:
	ae = (ad - f) << 3
	if ae == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, k+aK+f<<3, int32(0), ae)
z:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aL
f:
	*(*int32)(unsafe.Add(a, uint32(y+ac))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 128
	return
h:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = ar
	goto i
l:
	at = *(*int32)(unsafe.Add(a, _consts[82]))
	au = *(*int32)(unsafe.Add(a, uint32(d+at+I*24)+8))
	K = p + au
	L = K
	N = K + 9
	goto m
c:
	return
n:
	P = d + ax + s*24 + 8
	goto o
p:
	Q = 12
	goto q
r:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = aC
	goto s
u:
	aE = *(*int32)(unsafe.Add(a, _consts[82]))
	aF = *(*int32)(unsafe.Add(a, uint32(d+aE+U*24)+8))
	W = t + aF
	X = W
	Y = W + 9
	goto v
e:
	if base.F64_gt(e, float64(0)) != 0 {
		goto A
	}
	ab = 0
B:
	f = ab
	goto w
A:
	ab = -1
	goto B
x:
	ad = w
	goto y
}
func Fn9403(m *base.Module) int32 {
	b := m.M
	var B, a, g, C, D, E, c, f, h, i, j, F, G, H, I, J int32
	var k int32
	var l, n, o, p, q, d, K, r, s, t, u, e, L, N, v, w int64
	var x, y, O, P, z, A, Q, R, S, T int64
	B = m.G0
	a = B - 400
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[83]))
	if g != 0 {
		k = g
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	E = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	c = Fn10049(m, E, 7)
	b = m.M
	f = D + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977169408
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[83])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(c)
	l = 4679420332744900608
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	n = 4681259265942355968
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q
	K = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	Fn9341(m, a+320, a+208, a+192, a+176, a+160, 3)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 4678645177047318528
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	t = 4681259815698169856
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	L = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	Fn9341(m, a+320, a+144, a+128, a+112, a+96, 3)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 4679350513756536832
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = w
	x = 4681260365453983744
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	O = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = P
	Fn9338(m, a+320, a+80, a+64, a+48, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	z = 4676882659907993600
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = A
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Q = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	S = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	Fn9338(m, a+320, a+32, a+16, a, 2)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[83]))
	k = J
b:
	m.G0 = a + 400
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, s, af, ag, k, ah, D, l, E, F, G, ai, c, f, aj int32
	var ak, al, t, am, H, u, n, an, ao, I, ap, aq, ar, as, J, K int32
	var v, o, at, au, av, L, aw, d, g, ax, ay, az, w, aA, N, x int32
	var p, aB, aC, O, aD, aE, aF, aG, q, P, Q, y, z, R, aH, S int32
	var aI, aJ, h, T, aK, aL, aM, aN, aO, U, V, aP int32
	var aQ, W, aR, A, aS, aT, e, i, X, Y, j, Z, aa, r, B float64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, ab, a3, a4, a5, a6, ac, a7 int64
	var a8, a9, ba, ad, C int64
	_, _, _, _, _, _ = ak, ap, as, ay, aD, aG
	ae = m.G0
	b = ae - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 7 {
		goto k
	}
	if s == 67 {
		goto l
	}
	if s != 0 {
		goto e
	}
	Fn10017(m, 42, 57800)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = base.I32_trunc_sat_f64_u(A)
	aK = *(*int32)(unsafe.Add(a, uint32(h+T)))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL != 1 {
		goto m
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = aS
n:
	i = float64(0)
	if base.F64_gt(e, i)|base.F64_lt(e, i) != 1 {
		j = i
		goto c
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
	j = e
c:
	ad = 0
	Z = base.F64_convert_i32_s(aK)
	if base.F64_lt(j, float64(0)) != 0 {
		goto p
	}
	aa = math.Float64frombits(uint64(0x8000000000000000))
q:
	r = base.F64_add(j, aa)
	if base.F64_lt(r, float64(0)) != 0 {
		B = i
		C = ad
		goto f
	}
	if base.F64_ge(r, Z) != 0 {
		B = i
		C = ad
		goto f
	}
	aN = 1
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	U = Fn10049(m, aO, 67)
	a = m.M
	V = h + U
	*(*int32)(unsafe.Add(a, uint32(V))) = aN
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(r, r), base.F64_convert_i32_u(T))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(aP)
	B = base.F64_convert_i32_u(U)
	C = 67
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 48
	return
r:
	Fn10017(m, 42, 57800)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aI
	A = aR
	goto b
e:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU&4294967167 != 67 {
		goto s
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah != 195 {
		h = k
		A = W
		goto b
	}
	D = k + base.I32_trunc_sat_f64_u(W)
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = l << 1
	F = E + 6
	if uint32(F) < 8193 {
		goto u
	}
	G = 67
	ai = m.G0
	c = ai - 32
	m.G0 = c
	f = F
g:
	aj = *(*int32)(unsafe.Add(a, _consts[43]))
	if aj != 0 {
		goto v
	}
	Fn10023(m)
	a = m.M
	goto g
k:
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto r
	}
	goto e
a:
	return
s:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	Fn9072(m, b+32, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto t
d:
	P = k + q
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	if l == 0 {
		goto w
	}
	Q = 4
	y = P + Q
	z = D + Q
	R = l
x:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aH)
	S = R + -1
	if S != 0 {
		y = y + 2
		z = z + 1
		R = S
		goto x
	}
w:
	h = k
	A = base.F64_convert_i32_u(q)
	goto b
u:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+13)>>3))+uint32(_consts[73]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[74]))))
	v = J * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	if uint32(at) <= uint32(o) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75]))) = o + K
	au = *(*int32)(unsafe.Add(a, _consts[77]))
	av = 67
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(o)>>4)))) = uint8(av)
	q = o
	goto d
z:
	q = I
	goto d
A:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	a4 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(a4) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[41]))
	as = Fn9991(m, ar, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = c + 32
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75]))) = n + H
	ao = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(n)>>4)))) = uint8(G)
	I = n
	goto h
v:
	ak = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[80]))
	a2 = *(*int64)(unsafe.Add(a, _consts[81]))
	ab = a1 + a2
	a3 = Fn10050(m)
	a = m.M
	if ab < a3 {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ab)
	a = m.M
C:
	if !(uint32(f) < 8193) {
		al = Fn10052(m, f, G)
		a = m.M
		I = al
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[73]))))
	am = Fn10048(m, t)
	a = m.M
	if am == 0 {
		goto A
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[74]))))
	u = t * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	if uint32(an) <= uint32(n) {
		f = H
		goto g
	}
	goto B
y:
	L = 67
	aw = m.G0
	d = aw - 32
	m.G0 = d
	g = K
i:
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	if ax != 0 {
		goto D
	}
	Fn10023(m)
	a = m.M
	goto i
E:
	q = O
	goto d
F:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	a8 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a8) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[41]))
	aG = Fn9991(m, aF, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = d + 32
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75]))) = p + N
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(p)>>4)))) = uint8(L)
	O = p
	goto j
D:
	ay = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[80]))
	a6 = *(*int64)(unsafe.Add(a, _consts[81]))
	ac = a5 + a6
	a7 = Fn10050(m)
	a = m.M
	if ac < a7 {
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ac)
	a = m.M
H:
	if !(uint32(g) < 8193) {
		az = Fn10052(m, g, L)
		a = m.M
		O = az
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[73]))))
	aA = Fn10048(m, w)
	a = m.M
	if aA == 0 {
		goto F
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[74]))))
	x = w * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	if uint32(aB) <= uint32(p) {
		g = N
		goto i
	}
	goto G
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn9062(m, b+32, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+32))
	e = aT
	goto n
o:
	X = float64(0)
	Y = base.F64_trunc(e)
	if base.F64_eq(Y, X) != 0 {
		j = X
		goto c
	}
	j = Y
	goto c
p:
	aa = Z
	goto q
}
func Fn9663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, e, f, g, w, x, y, z, A, B, C, h int32
	var D int32
	var d, i, j, E, F, G, H, I, J, K, k, l, L, N, O, P int64
	var n, Q, R, S, o, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, c, p, q, ad, r float64
	s = m.G0
	b = s - 2304
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = 4665007934328012800
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn9884(m, b+2288, b+160, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
	e = 0
	f = Fn10106(m, e, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f+g))) = e
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	c = float64(0)
d:
	if I != 72 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ac))))
	q = base.F64_convert_i32_u(w)
f:
	if base.F64_lt(c, q) != 0 {
		goto c
	}
g:
	m.G0 = b + 2304
	return
a:
	return
c:
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn9885(m, b+208, b+80, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4679239875398991872
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if T != o {
		goto h
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+208))
	h = base.F64_gt(ad, float64(65535))
i:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	if h != 0 {
		goto j
	}
	r = c
k:
	Fn9643(m, b+2288, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = base.F64_add(r, float64(1))
	goto d
l:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	y = Fn10149(m, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto g
	}
	goto c
e:
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9872(m, b+2288, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = p
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = l
	if k != l {
		goto l
	}
	q = p
	goto f
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	B = Fn10149(m, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = base.B2i32(B == 1)
	goto i
j:
	r = base.F64_add(c, float64(1))
	goto k
}
func Fn10092(m *base.Module) int32 {
	a := m.M
	var aK, aL, b, U, V, i, z, A, aM, j, aN, W, aO, aP, X, B int32
	var C, Y, aQ, D, Z, aa, E, r, aR, F, G, ab, aS, H, ac, ad int32
	var I, s, aT, J, K, ae, af, k, aU, aV, aW, ag, ah, t, ai, aX int32
	var l, L, N, aj, n, aY, ak, al, am, an, ao, aZ, a0, ap, aq, f int32
	var O, g, a1, a2, a3, P, ar, a4, a5, o, Q, as, at, a6, au, u int32
	var h, a7, a8, a9, R, av, ba, bb, p, S, aw, q, v, ax, ay, az int32
	var bc, w, x, aA, aB int32
	var bd, c, be, bf, e, aC, bg, aD, T, bh, aE, bi, bj, bk, bl, bm int64
	var bn, bo, aF, bp, bq int64
	var y, aG, br, aH, d, aI, bs, aJ float64
	_, _, _ = aR, aT, aY
	aK = 0
	aL = m.G0
	b = aL - 112
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, _consts[88]))
	if U < 1 {
		aB = aK
		goto o
	}
	V = 0
	i = V
	z = U
	A = V
p:
	aM = *(*int32)(unsafe.Add(a, _consts[89]))
	j = *(*int32)(unsafe.Add(a, uint32(aM+A<<2)))
	if j < 1 {
		w = i
		x = z
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[44]))
	W = int32(uint32(j) >> 5)
	bd = *(*int64)(unsafe.Add(a, uint32(aN+W&67108608+W&224)))
	if int64(uint64(bd)>>(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&1 == 0 {
		w = i
		x = z
		goto d
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aP + j
	B = *(*int32)(unsafe.Add(a, uint32(X)+4))
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	if C != 0 {
		goto q
	}
	Y = 0
	F = Y
	G = Y
e:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = F
	if B != 0 {
		goto r
	}
	ab = 0
	J = ab
	K = ab
f:
	*(*int32)(unsafe.Add(a, uint32(b+104))) = J
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(ae) < uint32(af) {
		goto s
	}
	k = af
t:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[90]))
	if aV == aU {
		t = aO
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(aW+j)+20))
	if uint32(ag) < uint32(k) {
		goto v
	}
	ah = k
w:
	t = ah
u:
	if uint32(k) <= uint32(t) {
		az = i
		goto x
	}
	ai = t << 3
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	l = i
	L = G + ai
	N = K + ai
	aj = k - t
	n = aX
y:
	c = *(*int64)(unsafe.Add(a, uint32(n+L)))
	if c == -1 {
		q = l
		v = n
		goto c
	}
	aY = base.B2i32(18444492273895866367 < uint64(c))
	if 18444492273895866367 < uint64(c) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
g:
	be = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	al = b + 40
	y = *(*float64)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am != 4 {
		aG = y
		goto A
	}
	if base.F64_lt(y, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aG = base.F64_add(y, float64(-2.251799813685248e+15))
A:
	an = 1
	ao = base.I32_trunc_sat_f64_s(aG)
	if ao < an {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(ao) < uint32(aZ) {
		ap = an
		goto B
	}
h:
	a0 = Fn10066(m, y, am)
	a = m.M
	ap = a0
B:
	if ap == 0 {
		q = l
		v = n
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(n+N)))
	if 18444492273895866367 < uint64(e) {
		goto C
	}
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	T = aC
	d = base.F64_reinterpret_i64(e)
i:
	f = base.I32_wrap_i64(T)
	O = 1
	if uint32(f) < 3 {
		o = O
		goto a
	}
	if f != 4 {
		aI = d
		goto D
	}
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		o = O
		goto a
	}
	aI = base.F64_add(d, float64(-2.251799813685248e+15))
D:
	g = base.I32_trunc_sat_f64_s(aI)
	if g == 0 {
		o = O
		goto a
	}
	if g < 1 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(a1) <= uint32(g) {
		goto j
	}
	a2 = Fn10063(m, g, f)
	a = m.M
	Q = a2
k:
	if 18444492273895866367 < uint64(c) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
l:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	at = b + 8
	bs = *(*float64)(unsafe.Add(a, uint32(at)))
	a6 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	Fn10067(m, bs, a6)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q != 0 {
		q = l
		v = au
		goto c
	}
	u = 1
	if uint32(f) < 3 {
		p = u
		goto b
	}
	if f != 4 {
		aJ = d
		goto F
	}
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		p = u
		goto b
	}
	aJ = base.F64_add(d, float64(-2.251799813685248e+15))
F:
	h = base.I32_trunc_sat_f64_s(aJ)
	if h == 0 {
		p = u
		goto b
	}
	if h < 1 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(a7) <= uint32(h) {
		goto m
	}
	a8 = Fn10063(m, h, f)
	a = m.M
	S = a8
n:
	if S != 0 {
		goto G
	}
	aw = l
H:
	q = aw
	v = au
c:
	ax = 8
	ay = aj + -1
	if ay != 0 {
		l = q
		L = L + ax
		N = N + ax
		aj = ay
		n = v
		goto y
	}
	az = q
x:
	bc = *(*int32)(unsafe.Add(a, _consts[88]))
	w = az
	x = bc
d:
	aA = A + 1
	if aA < x {
		i = w
		z = x
		A = aA
		goto p
	}
	aB = w
o:
	m.G0 = b + 112
	return aB
q:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aQ + C
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(Z) < uint32(aa) {
		goto I
	}
	E = aa
J:
	r = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if r == C+16 {
		F = E
		G = r
		goto e
	}
	aR = Fn10061(m, r)
	a = m.M
	F = E
	G = r
	goto e
I:
	E = Z
	goto J
r:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aS + B
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(ac) < uint32(ad) {
		goto K
	}
	I = ad
L:
	s = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if s == B+16 {
		J = I
		K = s
		goto f
	}
	aT = Fn10061(m, s)
	a = m.M
	J = I
	K = s
	goto f
K:
	I = ac
	goto L
s:
	k = ae
	goto t
v:
	ah = ag
	goto w
z:
	if c&4398046511104 != 0 {
		ak = b + 88
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
C:
	if e&4398046511104 != 0 {
		aq = b + 72
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		bg = *(*int64)(unsafe.Add(a, uint32(b)+80))
		br = *(*float64)(unsafe.Add(a, uint32(b)+72))
		T = bg
		d = br
		goto i
	}
	aD = int64(uint64(e)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = aH
	T = aD
	d = aH
	goto i
a:
	Q = o
	goto k
j:
	a3 = *(*int32)(unsafe.Add(a, _consts[44]))
	P = a3 + int32(uint32(g)>>5)&134217696
	bh = *(*int64)(unsafe.Add(a, uint32(P)))
	ar = int32(uint32(g) >> 4)
	aE = int64(1) << (uint(base.I64_extend_i32_u(ar)) % 64)
	if bh&aE == 0 {
		o = 0
		goto a
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[90]))
	if a5 == a4 {
		goto M
	}
	bi = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if base.B2i32(bi&aE == 0) != 0 {
		Q = 1
		goto k
	}
M:
	bj = *(*int64)(unsafe.Add(a, uint32(P)+8))
	o = base.I32_wrap_i64(int64(uint64(bj)>>(uint(base.I64_extend_i32_u(ar&63))%64))) & 1
	goto a
E:
	if c&4398046511104 != 0 {
		as = b + 56
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto l
b:
	S = p
	goto n
m:
	a9 = *(*int32)(unsafe.Add(a, _consts[44]))
	R = a9 + int32(uint32(h)>>5)&134217696
	bo = *(*int64)(unsafe.Add(a, uint32(R)))
	av = int32(uint32(h) >> 4)
	aF = int64(1) << (uint(base.I64_extend_i32_u(av)) % 64)
	if bo&aF == 0 {
		p = 0
		goto b
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[90]))
	if bb == ba {
		goto N
	}
	bp = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(bp&aF == 0) != 0 {
		S = 1
		goto n
	}
N:
	bq = *(*int64)(unsafe.Add(a, uint32(R)+8))
	p = base.I32_wrap_i64(int64(uint64(bq)>>(uint(base.I64_extend_i32_u(av&63))%64))) & 1
	goto b
G:
	aw = u
	goto H
}
