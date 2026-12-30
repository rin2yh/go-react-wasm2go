package p88

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p87"
	"math"
	"unsafe"
)

func Fn35(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, d, r, s, t int32
	var e, u, v, c, w, x, y, z, A, B, C, D, E, F, f int64
	var G, g float64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn3806(m, b+144, b+96, 86328, 1263176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if l != 1 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn3674(m, n, 6)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	d = p + q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 233
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn36(m, l0, b+48, l1, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn3806(m, b+144, b+80, 368, 1263248)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if C&4294967167 == 67 {
		goto e
	}
	f = 7
	g = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto d
e:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn3806(m, b+144, b+64, 368, 1263320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	f = F
	g = G
	goto f
}
func Fn98(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c, d, o, p, q int32
	var e, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K int64
	var L, f, g, N float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn1559(m, b+160, b+96, 158224, b+80, 1418840, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	c = n + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = L
	d = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if d != 33 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn1896(m, b+112, b+64)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	o = Fn3786(m, b+48, 26696, 8)
	a = m.M
	g = base.F64_convert_i32_s(o)
e:
	if base.F64_eq(g, float64(0)) != 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
g:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1255(m, l0, l1, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2224
		return
	}
a:
	return
c:
	Fn3694(m, 42, 85048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if d == 6 {
		goto h
	}
	f = float64(0)
i:
	g = f
	goto e
h:
	f = float64(1)
	goto i
f:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	N = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = N
	goto g
}
func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, f, i, j, g, d, v, w, x, y, c, z, k int32
	var A, l, B, h, C, D, e, E, n, F, G, H, I, J, K, L int32
	var o, N, p int32
	var O, P, Q float64
	var R, q, S, T, U, r, V, W, X, Y int64
	s = m.G0
	b = s - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[8]))))
	g = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(v) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + j
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(d)>>4)))) = uint8(x)
	c = d
d:
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(z+c))) = l1
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	l = A + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B+c)+4)) = 1
	h = f + c
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn1334(m, b+112, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn1511(m, b+96, 2)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+96))
	e = f + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = O
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(E)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	if n != 0 {
		goto e
	}
	F = Fn3774(m, 191312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn2020(m, b+64, b+48, 1074824, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+96))
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = Q
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn3723(m, c)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H != 0 {
		goto h
	}
	Fn3694(m, 42, 85048)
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
c:
	y = Fn3696(m, j, 37)
	a = m.M
	c = y
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(n)
	goto f
h:
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1559(m, b+64, b+16, 149152, b, 1409624, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn3674(m, K, 6)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	p = o + N
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 648
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	m.G0 = b + 2176
	return
}
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, g, k, l, h, e, z, A, B, C, c, D, n int32
	var E, o, F, f, G, H, I, i, p, d, q, J, K, L, N, O int32
	var P, r, Q, s int32
	var t, R, S, u, T, v, U, V, W, X, Y int64
	var j, Z, aa float64
	w = m.G0
	b = w - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[8]))))
	h = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(z) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = e + l
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(e)>>4)))) = uint8(B)
	c = e
d:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = l1
	n = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	o = E + c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(n)
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	f = g + c
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn914(m, b+112, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn3806(m, b+80, b+48, 149152, 1418984)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+80))
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	i = base.I32_wrap_i64(u)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = j
	if uint32(i) < 3 {
		goto e
	}
	Fn3723(m, c)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = j
	Z = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = 2
	Fn1511(m, b+96, p)
	a = m.M
	aa = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = g + base.I32_trunc_sat_f64_u(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if q != 0 {
		goto f
	}
	J = Fn3774(m, 193240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(J)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	Fn2020(m, b+80, b+32, 1075472, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1346(m, b+80, L, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[1]))
		r = Fn3674(m, O, 6)
		a = m.M
		Q = *(*int32)(unsafe.Add(a, _consts[2]))
		s = r + Q
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(s))) = P + 650
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
		m.G0 = b + 2176
		return
	}
a:
	return
c:
	C = Fn3696(m, l, 37)
	a = m.M
	c = C
	goto d
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto g
}
func Fn112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, g, s, t, u, v, w, h, i, f, d, x int32
	var y, z, A, c, j, B, e, C, D int32
	var k, E, l, n, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T int64
	var U float64
	o = m.G0
	b = o - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+208)) < 131073 {
		goto b
	}
	Fn1427(m, b+208)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l1)
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	g = r + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
	U = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	Fn915(m, b+144, l1, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn2471(m, b+192, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn914(m, b+176, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	Fn3806(m, b+160, b+48, 149152, 1421504)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 2
	h = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	f = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if uint32(x) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = d + i
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = 72
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(d)>>4)))) = uint8(z)
	c = d
d:
	j = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	e = B + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C != 2 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn3771(m, c, 0, b+16)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn3771(m, c, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2256
	return
a:
	return
c:
	A = Fn3696(m, i, 72)
	a = m.M
	c = A
	goto d
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn1068(m, b+112, l1, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	goto f
}
func Fn146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, g, j, k, l, c, n, o, p, q, r, s, t, u, d int32
	var e, f int32
	var v, w float64
	var h, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O int64
	i = m.G0
	b = i - 4272
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+128) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l1)
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = 4681160309895856128
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+2224, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if uint32(g) <= uint32(b+2224) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2224)) < 131073 {
		goto c
	}
	Fn1427(m, b+2224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	Fn914(m, b+2208, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = v
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn3806(m, b+2176, b+96, 149152, 1417328)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn978(m, b+112, l1, b+80, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
g:
	m.G0 = b + 4272
	return
a:
	return
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto g
}
func Fn169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q float64
	j = m.G0
	b = j - 4288
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681197143535386624
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2240)) < 131073 {
		goto c
	}
	Fn1427(m, b+2240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn3806(m, b+2224, b+112, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn3806(m, b+2208, b+96, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2464(m, b+2176, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2240, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn102(m, b+2240, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 4288
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N int64
	var O float64
	j = m.G0
	b = j - 4288
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681200991826083840
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2240)) < 131073 {
		goto c
	}
	Fn1427(m, b+2240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn3806(m, b+2224, b+96, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn3806(m, b+2208, b+80, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn2464(m, b+2176, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2240, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn1349(m, b+112, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(O) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
g:
	m.G0 = b + 4288
	return
a:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto g
}
func Fn175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N int64
	var O float64
	j = m.G0
	b = j - 4288
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681171854767947776
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2240)) < 131073 {
		goto c
	}
	Fn1427(m, b+2240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn3806(m, b+2224, b+96, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn3806(m, b+2208, b+80, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn2464(m, b+2176, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn93(m, b+2240, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn1350(m, b+112, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(O) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
g:
	m.G0 = b + 4288
	return
a:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto g
}
func Fn195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N int64
	var O float64
	j = m.G0
	b = j - 4272
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+112) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+112)) < 131073 {
		goto b
	}
	Fn1427(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681200991826083840
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2224) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2224)) < 131073 {
		goto c
	}
	Fn1427(m, b+2224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn3806(m, b+2208, b+96, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn3806(m, b+2192, b+80, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn2464(m, b+2160, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2224, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn111(m, b+2224, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(O) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
g:
	m.G0 = b + 4272
	return
a:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto g
}
func Fn202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q float64
	j = m.G0
	b = j - 4288
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681170205500506112
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2240)) < 131073 {
		goto c
	}
	Fn1427(m, b+2240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn3806(m, b+2224, b+112, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn3806(m, b+2208, b+96, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2464(m, b+2176, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2240, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn104(m, b+2240, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 4288
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N int64
	var O float64
	j = m.G0
	b = j - 4272
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+112) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+112)) < 131073 {
		goto b
	}
	Fn1427(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681200991826083840
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2224) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2224)) < 131073 {
		goto c
	}
	Fn1427(m, b+2224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn3806(m, b+2208, b+96, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn3806(m, b+2192, b+80, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn2464(m, b+2160, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2224, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn112(m, b+2224, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(O) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
g:
	m.G0 = b + 4272
	return
a:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto g
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, f, k, l, n, g, o, p, q, r, s, t, u, v, w int32
	var c, d, e int32
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q float64
	j = m.G0
	b = j - 4288
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	g = n + l1
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681170205500506112
	Fn3723(m, l1)
	a = m.M
	if uint32(f) <= uint32(b+2240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2240)) < 131073 {
		goto c
	}
	Fn1427(m, b+2240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn3806(m, b+2224, b+112, 84560, 1422368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn3806(m, b+2208, b+96, 84576, 1422440)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	i = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2464(m, b+2176, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn913(m, b+2240, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn104(m, b+2240, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 4288
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, d, j, k, h, e, z, A, B, C, c, D, l int32
	var E, n, F, i, G, o, H, I, J, p, K, q, f, L, N, r int32
	var O, P, Q int32
	var g, s, t, R, u, S, T, U, V, W, X, Y, Z, aa, v int64
	var ab, ac, ad float64
	w = m.G0
	b = w - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[8]))))
	h = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(z) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = e + k
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(e)>>4)))) = uint8(B)
	c = e
d:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = l1
	l = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	n = E + c + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(l)
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	i = d + c
	ab = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = ab
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto e
	}
	Fn3723(m, c)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	o = d + G
	ac = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ac
	t = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn3806(m, b+144, b+80, 376, 1088576)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn3674(m, I, 6)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	q = p + K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 10
	Fn1511(m, b+128, 2)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = d + base.I32_trunc_sat_f64_u(ad)
	L = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(p)
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(N)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if r != 0 {
		goto f
	}
	O = Fn3774(m, 85656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(O)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn2020(m, b+96, b+64, 1052720, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Fn1778(m, b+96, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2224
		return
	}
a:
	return
c:
	C = Fn3696(m, k, 37)
	a = m.M
	c = C
	goto d
f:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(r)
	goto g
}
func Fn289(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, d, p, e, q, r, s, t, u, c int32
	var f, v, w, g, h, x, y, z, A, B, i, j, C, D, E, F int64
	var G, H, I, J float64
	k = m.G0
	a = k - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+160)) < 131073 {
		goto c
	}
	Fn1427(m, a+160)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	d = o + l1
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1200)))
	G = *(*float64)(unsafe.Add(b, uint32(d)+1192))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	Fn3806(m, a+112, a+64, 96528, 1236896)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = a + 112
	w = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if w != 1 {
		c = e
		goto b
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.F64_ne(H, float64(0)) != 0 {
		c = e
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4680691917942423552
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	Fn1978(m, a+144, a+48, -199021106)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn3806(m, a+128, a+32, 141552, 1236968)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+136))
	if s != 0 {
		goto d
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.I32_trunc_sat_f64_u(I) != 0 {
		goto d
	}
	z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1168)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	J = *(*float64)(unsafe.Add(b, uint32(d)+1160))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = J
	c = a + 144
b:
	E = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = F
	m.G0 = a + 2208
	return
a:
	return
d:
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	Fn3806(m, a+80, a+16, 86568, 1237040)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn52(m, a+80, l1, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	c = a + 144
	goto b
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, e, f, n, g, c, o, h, p, q, r int32
	var s, t, u, v, i, w, x, y, z, d, A, B, C, D, E, F int64
	var G int64
	var H, I, J float64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+224)) < 131073 {
		goto b
	}
	Fn1427(m, b+224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	f = e + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	H = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = H
	Fn1511(m, b+192, 2)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn3806(m, b+176, b+112, 99472, 1275128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	g = 2
	Fn1511(m, b+176, g)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+176))
	c = e + base.I32_trunc_sat_f64_u(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	o = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = I
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if h != 0 {
		goto c
	}
	p = Fn3774(m, 171176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn2020(m, b+144, b+96, 1069208, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn3633(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, d, e, q, r, s int32
	var t, u, f, g, v, w, x, y, c, h, i, z, A, j int64
	var k, B, C float64
	l = m.G0
	a = l - 2272
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+208)) < 131073 {
		goto d
	}
	Fn1427(m, a+208)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	Fn364(m, a+2256, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l2)))
	g = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if g != 1 {
		goto e
	}
	if f != 1 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	if base.F64_eq(B, k) != 0 {
		goto c
	}
a:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	h = 4686160613901074432
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1509(m, a+192, a+64, a+48, a+32, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	Fn3692(m, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = a + 2272
	return
e:
	d = base.I32_wrap_i64(f)
	e = base.I32_wrap_i64(g)
	if e&-129 != 67 {
		goto f
	}
	if d&-129 == 67 {
		goto g
	}
f:
	if e != d {
		goto a
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	if base.I32_trunc_sat_f64_u(C) != base.I32_trunc_sat_f64_u(k) {
		goto a
	}
	goto c
g:
	v = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = y
	q = Fn3787(m, a+96, a+80)
	b = m.M
	if q != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p int32
	var d, q, r, e, s, t, u, v, f, g, w, x, y, z, A, B int64
	var C, h, D float64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn3806(m, b+128, b+80, 135800, 1208024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l1))) = C
	c = base.I32_wrap_i64(e)
	if c != 33 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn1896(m, b+112, b+64)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	n = Fn3786(m, b+48, 26712, 6)
	a = m.M
	h = base.F64_convert_i32_s(n)
e:
	if base.F64_eq(h, float64(0)) != 0 {
		goto c
	}
	f = 4681699070593466368
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1878(m, b+128, b+32, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(D, float64(0)) != 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn3806(m, b+144, b, 101320, 1208096)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	h = base.F64_convert_i32_u(base.B2i32(2 < uint32(c&-5)) & base.B2i32(c&-129 != 67))
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, c, d, j, u, e, k, v, f, g int32
	var h, l, i, n, w float64
	var o, x, y, z, A, p, B, C, D, E, F int64
	q = m.G0
	b = q - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+64)) < 131073 {
		goto c
	}
	Fn1427(m, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	c = t + l1
	h = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = h
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o != 1 {
		goto h
	}
	if d != 1 {
		goto b
	}
	if base.F64_ne(l, h) != 0 {
		goto b
	}
d:
	f = 624
	g = 616
e:
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	w = *(*float64)(unsafe.Add(a, uint32(c+g)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2128
	return
g:
	return
b:
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = i
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto i
	}
	if e != 1 {
		goto a
	}
	if base.F64_ne(n, i) != 0 {
		goto a
	}
f:
	f = 640
	g = 632
	goto e
h:
	j = base.I32_wrap_i64(o)
	if j&-129 != 67 {
		goto j
	}
	if d&127 == 67 {
		goto k
	}
j:
	if j != d {
		goto b
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(h) {
		goto d
	}
	goto b
k:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	u = Fn3787(m, b+48, b+32)
	a = m.M
	if u != 0 {
		goto d
	}
	goto b
a:
	f = 608
	g = 600
	goto e
i:
	k = base.I32_wrap_i64(p)
	if k&-129 != 67 {
		goto l
	}
	if e&127 == 67 {
		goto m
	}
l:
	if k != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(n) == base.I32_trunc_sat_f64_u(i) {
		goto f
	}
	goto a
m:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	v = Fn3787(m, b+16, b)
	a = m.M
	if v != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn407(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, f, d, p, q, r, s int32
	var c, t, u, v, w, x, y, g, h, z, A, B, C, i int64
	var e, j float64
	k = m.G0
	a = k - 2208
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+144)) < 131073 {
		goto c
	}
	Fn1427(m, a+144)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	f = o + l1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	e = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto e
	}
	j = float64(0)
	if base.F64_gt(e, j)|base.F64_lt(e, j) != 1 {
		goto b
	}
d:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 2208
	return
a:
	return
b:
	v = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	Fn3806(m, a+128, a+64, 84560, 1386080)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y
	Fn3806(m, a+112, a+48, 84576, 1386152)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4685651540017414144
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	z = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	Fn2464(m, a+2192, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	if d&255 == 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	p = Fn3680(m, a+80)
	b = m.M
	if p != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, e, o, p, q, f, r, s int32
	var c, d, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, g int64
	var J, h, K float64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn1427(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l != 7 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	e = n + l1
	h = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = h
	d = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn3806(m, b+144, b+48, 91560, 1604744)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn401(m, b+128, l1, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2256
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	f = q + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	K = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = K
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn3806(m, b+176, b+112, 176384, 1604816)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn401(m, b+160, l1, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, c, r, d, g, s, e, t, u int32
	var v, f, h, w float64
	var i, x, y, z, j, A, B, C, D, k, E, F, G, l int64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+112)) < 131073 {
		goto a
	}
	Fn1427(m, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	c = q + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = v
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn400(m, b+2160, l1, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 1 {
		goto e
	}
	e = base.B2i32(j != 1) | base.F64_ne(f, h)
c:
	if e != 0 {
		goto d
	}
	t = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	Fn3723(m, l1)
	a = m.M
d:
	w = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn400(m, b+2160, l1, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	g = base.I32_wrap_i64(j)
	if d&127 != 67 {
		goto f
	}
	if g&-129 == 67 {
		A = *(*int64)(unsafe.Add(a, uint32(b)+2168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
		C = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
		D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
		s = Fn3787(m, b+48, b+32)
		a = m.M
		e = base.B2i32(s == 0)
		goto c
	}
f:
	if d != g {
		goto d
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(h))
	goto c
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, d, g, t, e, u int32
	var v, w, f, h float64
	var i, x, y, z, j, A, B, C, k, D, E, F, G, l int64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+112)) < 131073 {
		goto b
	}
	Fn1427(m, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	c = q + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = v
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn400(m, b+2160, l1, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn400(m, b+2160, l1, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 1 {
		goto e
	}
	e = base.B2i32(k != 1) | base.F64_ne(f, h)
c:
	if e != 0 {
		goto d
	}
	u = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	Fn3723(m, l1)
	a = m.M
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2176
	return
a:
	return
e:
	g = base.I32_wrap_i64(k)
	if d&127 != 67 {
		goto f
	}
	if g&-129 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+2168))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2160))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = F
		G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
		t = Fn3787(m, b+16, b)
		a = m.M
		e = base.B2i32(t == 0)
		goto c
	}
f:
	if d != g {
		goto d
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(h))
	goto c
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, q, d, c, r, s, t int32
	var e, u, v, f, g, w, x, y, z, h, i, A, B, j, C, D int64
	var k int64
	var E, F float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+144)) < 131073 {
		goto c
	}
	Fn1427(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn451(m, b+112, b, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	d = q + l1
	c = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if c < 6 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(E) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn1765(m, b+128, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1710(m, b+112, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = F
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn3723(m, l1)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
g:
	m.G0 = b + 2192
	return
a:
	return
b:
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	goto d
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto g
}
func Fn507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s int32
	var g, e, t, u, v, w, x, c, y, z, A, B int64
	var d, h, C, f, i, j, D float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto e
	}
	Fn1427(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = d
	if 1 < uint64(e+-1) {
		goto g
	}
	h = float64(0)
	if base.F64_gt(d, h)|base.F64_lt(d, h) == 1 {
		goto f
	}
	f = d
	c = e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	if 1 < uint64(c+-1) {
		goto h
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
f:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn3806(m, l0, b+32, 86328, 1174040)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = base.F64_convert_i32_u(base.B2i32(x == 1) & base.F64_eq(C, float64(7)))
	c = 2
	goto b
g:
	if e == 0 {
		f = d
		c = 0
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	o = Fn3680(m, b+48)
	a = m.M
	if o == 0 {
		f = d
		c = e
		goto b
	}
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn3806(m, b+2112, b, 147208, 1174112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	s = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(s != 7) | base.B2i32(base.I32_trunc_sat_f64_u(D) != 0))
	goto d
h:
	if c == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	q = Fn3680(m, b+16)
	a = m.M
	if q == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o int32
	var p, q, c, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var d int64
	var e, E, F, G, f float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto d
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn3806(m, b+80, b+64, 5712, 1430648)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	if base.I32_wrap_i64(c) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto c
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn3806(m, b+80, b+48, 86328, 1430720)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if t != 1 {
		goto g
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(E, float64(3)) != 0 {
		goto e
	}
g:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn3806(m, b+80, b+32, 86328, 1430792)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if w != 1 {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(F, float64(5)) != 0 {
		goto e
	}
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn3806(m, b+80, b+16, 86328, 1430864)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if z != 1 {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(G, float64(27)) != 0 {
		goto f
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
i:
	m.G0 = b + 2144
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
f:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn3806(m, b+80, b, 5712, 1430936)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+80))
	d = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	if base.I32_wrap_i64(d) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, c, d, e, r, s, t, f, g, h int32
	var u, v, w, i, j, x, y, z, A, B, C, D, k, E, F, G int64
	var H, I, J, K, L, N, O, P int64
	var Q, R, S float64
	l = m.G0
	b = l - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+176)) < 131073 {
		goto c
	}
	Fn1427(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn3806(m, b+160, b+112, 86328, 1432592)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if w != 1 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ne(Q, float64(6)) != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto g
	}
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	c = b + 96
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(R) != 0) != 0 {
		e = c
		goto h
	}
e:
	e = b + 80
h:
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
b:
	m.G0 = b + 2224
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn533(m, b+128, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = D
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l4))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn551(m, b+160, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	S = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		h = f
		goto j
	}
f:
	h = b
j:
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto b
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, s, t, c, d, e int32
	var u, h, i, v float64
	var j, w, x, y, z, A, f, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O int64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+176)) < 131073 {
		goto c
	}
	Fn1427(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	g = o + l1
	u = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn3806(m, b+112, b+80, 96368, 1445192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn2475(m, b+160, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn526(m, b+96, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	if 1 < uint64(f+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto h
	}
e:
	e = b
h:
	K = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2224
	return
a:
	return
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	goto d
f:
	if f == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	s = Fn3680(m, b+32)
	a = m.M
	if s != 0 {
		goto d
	}
	goto b
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto i
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, c, f, s, t, u, v int32
	var g, w, x, y, z, h, e, A, i, d, j, B, C, D, k int64
	var E, l, n, F, G float64
	o = m.G0
	b = o - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+224)) < 131073 {
		goto b
	}
	Fn1427(m, b+224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	c = r + l1
	E = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = E
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(f)
	if f != 33 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn1896(m, b+176, b+96)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	s = Fn3786(m, b+80, 26696, 8)
	a = m.M
	n = base.F64_convert_i32_s(s)
d:
	if base.F64_eq(n, float64(0)) != 0 {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = F
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn2475(m, b+160, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
h:
	m.G0 = b + 2272
	return
a:
	return
c:
	if f == 6 {
		goto i
	}
	l = float64(0)
j:
	n = l
	goto d
i:
	l = float64(1)
	goto j
e:
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn2464(m, b+160, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto h
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, d, e, f, g, c, w, x, y, z, A int64
	var B, C, D int64
	h = m.G0
	a = h - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+240)) < 131073 {
		goto b
	}
	Fn1427(m, a+240)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	Fn3806(m, a+208, a+144, 197968, 1480832)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = v
	Fn2475(m, a+224, a+128, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 4686003108860395520
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn1978(m, a+192, a+96, -1907177079)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn2464(m, a+192, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn629(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s int32
	var t, u float64
	var d, v, w, x, e, f, g, y, z, A, B, C, D, E, F, h int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	c = l + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = t
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn3806(m, b+144, b+80, 88696, 1382624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	o = Fn3786(m, b+64, 88760, 7)
	a = m.M
	if o == 0 {
		goto c
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	u = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	if e == 0 {
		goto d
	}
	f = 4680833754942406656
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1559(m, b+112, b+48, 88696, b+32, 1382696, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1559(m, b+112, b+16, 88744, b, 1382768, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	Fn3694(m, 42, 85048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, k, l, n, B, o, C, p, D, E, q, r, g int32
	var d, F, G, H, I, c, J, s, e, t, K, h, i, j int32
	var L, f, u, N, O, P, Q, R, v, S, T, U, V, W, X, Y int64
	var Z, aa, ab int64
	var ac, w, x, ad float64
	y = m.G0
	b = y - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = l + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(n)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	ac = *(*float64)(unsafe.Add(a, uint32(n)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ac
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn3674(m, k, 6)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	p = o + C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 73
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(o)
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn2469(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(v+-1) {
		goto f
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+128))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto e
	}
	if i&2147483519 == 67 {
		goto e
	}
	ad = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0) != 0 {
		j = h
		goto h
	}
e:
	j = b
h:
	Y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2224
	return
c:
	return
a:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[8]))))
	g = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(F) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + r
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = 72
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(H)
	c = d
k:
	J = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	e = s + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	t = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, s+t, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(l+c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(c)
	goto d
f:
	if v == 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	E = Fn3680(m, b+32)
	a = m.M
	if E != 0 {
		goto d
	}
	goto a
j:
	I = Fn3696(m, r, 72)
	a = m.M
	c = I
	goto k
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto i
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, d, p, q int32
	var r, s, t, u, e, c, f, g, v, w, x, y, z, A, B, h int64
	var C float64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn1427(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn3806(m, b+192, b+96, 84560, 1542320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn3806(m, b+176, b+80, 84576, 1542392)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 4686533348342890496
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	f = 4686555338575446016
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	d = o + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = C
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn3633(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s int32
	var t, u float64
	var d, v, w, x, e, f, g, y, z, A, B, C, D, E, F, h int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	c = l + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = t
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn3806(m, b+144, b+80, 88696, 1382408)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	o = Fn3786(m, b+64, 88760, 7)
	a = m.M
	if o == 0 {
		goto c
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	u = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	if e == 0 {
		goto d
	}
	f = 4680832655430778880
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1559(m, b+112, b+48, 88696, b+32, 1382480, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1559(m, b+112, b+16, 3152, b, 1382552, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	Fn3694(m, 42, 85048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn752(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, d, l, n, o, e, p, q, r, s, t, u int32
	var v, f float64
	var g, w, h, c, x, y, z, A, i, j, B, C, D, E int64
	k = m.G0
	a = k - 4272
	m.G0 = a
	d = 33030144
	if uint32(d) <= uint32(a+112) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+112)) < 131073 {
		goto b
	}
	Fn1427(m, a+112)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	e = o + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+584))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = v
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+592)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	Fn3806(m, a+2224, a+80, 91560, 1361384)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	f = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	if uint32(d) <= uint32(a+2224) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(q-(a+2224)) < 131073 {
		goto c
	}
	Fn1427(m, a+2224)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	if base.I32_wrap_i64(h) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	y = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	Fn3806(m, a+2208, a+64, 84560, 1361240)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	Fn3806(m, a+2192, a+48, 84576, 1361312)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = i
	j = 4685425315499999232
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	B = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	Fn2464(m, a+2160, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 4272
	return
a:
	return
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, c, d, x, y, z, A, B, C int64
	var D, E, F, G, e int64
	f = m.G0
	b = f - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+240)) < 131073 {
		goto b
	}
	Fn1427(m, b+240)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Fn3806(m, b+224, b+128, 84560, 1483640)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn3806(m, b+208, b+112, 84576, 1483712)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn2504(m, b+192, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn2504(m, b+176, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	d = 4686341483563843584
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn3633(m, b+144, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
d:
	m.G0 = b + 2288
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, u int32
	var v, w, x float64
	var d, y, z, A, e, f, g, B, C, h, D, E, F, G, H, I int64
	var i int64
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	c = n + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn3806(m, b+160, b+80, 88696, 1097360)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	p = Fn3786(m, b+64, 88760, 7)
	a = m.M
	if p == 0 {
		goto c
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	if e == 0 {
		goto d
	}
	f = 4680833754942406656
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1559(m, b+128, b+48, 88696, b+32, 1097432, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = x
	if h == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1559(m, b+96, b+16, 88744, b, 1097504, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
g:
	m.G0 = b + 2240
	return
a:
	return
e:
	Fn3694(m, 42, 85048)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3694(m, 42, 85048)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, h, r, s, t, e, f int32
	var g int32
	var u, v, w, c, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N int64
	var O, P, Q, R float64
	i = m.G0
	b = i - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+240)) < 131073 {
		goto a
	}
	Fn1427(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	d = n + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	O = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = O
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	P = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = P
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Q = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn3674(m, l, 6)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	h = p + q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 53
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn845(m, b+160, b+112, r, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(R) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2288
	return
b:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, e, f, p, d, q, r, s, t, j, u, v int32
	var w, g, h, i int32
	var x, y, z, c, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q int64
	var R, S, T, U float64
	k = m.G0
	b = k - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+240)) < 131073 {
		goto a
	}
	Fn1427(m, b+240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	f = e + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	R = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	d = e + p
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	S = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	T = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = T
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn3674(m, o, 6)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	j = s + t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 53
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	u = *(*int32)(unsafe.Add(a, uint32(e+q)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn845(m, b+160, b+112, u, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto c
	}
	if h&2147483519 == 67 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(U) != 0) != 0 {
		i = g
		goto e
	}
c:
	i = b
e:
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
f:
	m.G0 = b + 2288
	return
b:
	return
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto f
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, i, d, p, e, q, r, s, j, t, u, v int32
	var f, g, h int32
	var w, x, y, c, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P int64
	var Q, R, S, T float64
	k = m.G0
	b = k - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+240)) < 131073 {
		goto a
	}
	Fn1427(m, b+240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	d = i + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	Q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Q
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	R = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i + p
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	S = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = S
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Fn3674(m, o, 6)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	j = r + s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 53
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn845(m, b+160, b+112, t, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		h = f
		goto e
	}
c:
	h = b
e:
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
f:
	m.G0 = b + 2288
	return
b:
	return
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto f
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q int32
	var c, r, s, t, u, e, f, v, w, x, y, g, z, A, h, B int64
	var C, D, E, i int64
	var F float64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+208)) < 131073 {
		goto c
	}
	Fn1427(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn881(m, b+160, l1, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(F) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	f = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn1765(m, b+192, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	h = 4684611402017538048
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1710(m, b+176, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn881(m, b+160, l1, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2256
		return
	}
a:
	return
b:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	goto d
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, e, t, u, f, v, w int32
	var c, g, x, y, h, z, i, A, j, k, d, B, C, D, E, F int64
	var G int64
	var l, n, H, I float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+192)) < 131073 {
		goto c
	}
	Fn1427(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	f = u + l1
	I = *(*float64)(unsafe.Add(a, uint32(f)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = I
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn3806(m, b+144, b+80, 94312, 1470968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	j = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn3633(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	e = s + l1
	H = *(*float64)(unsafe.Add(a, uint32(e)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = H
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn3806(m, b+144, b+96, 95152, 1470896)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
e:
	if g == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	r = Fn3680(m, b+112)
	a = m.M
	if r == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, g, s, h, t, u, d, e, f int32
	var v, i, w, x, j, y float64
	var k, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+224)) < 131073 {
		goto b
	}
	Fn1427(m, b+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	c = p + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn3806(m, b+192, b+96, 92360, 1124144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn2475(m, b+176, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(g) & 255
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if E == 1 {
		h = b + 176
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn1523(m, b+128, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = b + 128
d:
	w = *(*float64)(unsafe.Add(a, uint32(h)))
	if g&255 == 1 {
		j = i
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn1523(m, b+112, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = x
e:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_sub(w, j)
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(y) != 0) != 0 {
		f = d
		goto g
	}
c:
	f = b
g:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
h:
	m.G0 = b + 2272
	return
a:
	return
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto h
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s int32
	var t, u, v float64
	var d, e, w, f, x, g, h, i, y, z, A, B, C, D, E, j int64
	k = m.G0
	b = k - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+208)) < 131073 {
		goto b
	}
	Fn1427(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	c = o + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn2475(m, b+176, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn3806(m, b+176, b+64, 135336, 1313720)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = v
	g = 4685269184848855040
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn2469(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto d
}
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, d, e, f int32
	var c, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	var K float64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Fn3806(m, b+144, b+96, 86568, 1145600)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	k = Fn3786(m, b+80, 137952, 7)
	a = m.M
	if k != 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Fn3806(m, b+128, b+64, 86568, 1145672)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	n = Fn3786(m, b+48, 137968, 5)
	a = m.M
	if n == 0 {
		goto e
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn3806(m, b+112, b+32, 137920, 1145744)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(K) != 0) != 0 {
		f = d
		goto h
	}
c:
	f = b
h:
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2208
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	goto f
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto i
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, x, i, j, h, e, y, z, A, B, c int32
	var C, k, f, l, D, E int32
	var d, n, o, F, G, H, I, p, J, K, L, g, q, N, O, P int64
	var Q, R int64
	var S, r float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+208)) < 131073 {
		goto b
	}
	Fn1427(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == d {
		goto d
	}
	if n != 7 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
e:
	m.G0 = b + 2256
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn2471(m, b+192, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[8]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(y) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = e + j
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = 72
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(e)>>4)))) = uint8(A)
	c = e
g:
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	f = k + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	base.MemoryFill(m, k+l, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(x+c))) = 0
	r = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = r
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn1678(m, b+160, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn3639(m, l0, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
f:
	B = Fn3696(m, j, 72)
	a = m.M
	c = B
	goto g
}
func Fn1057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, k, l, i, e, D, E, F, G, c, H, n, f int32
	var o, I, p, q, r, s, J, K, L, t, u, j, g, N, O, P int32
	var d, h, v, w, Q, x int32
	var y, R, S, T, U, V, W, X, Y, Z, aa, z, ab, ac, ad int64
	A = m.G0
	b = A - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	k = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[8]))))
	i = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if uint32(D) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = e + l
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = 72
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(e)>>4)))) = uint8(F)
	c = e
d:
	H = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	f = n + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	o = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, n+o, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	I = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = c + p
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	r = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	s = 31
e:
	J = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if J == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn3806(m, b+144, b+96, 88560, 1463840)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn2464(m, b+128, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = s + -1
	if x != 0 {
		s = x
		goto e
	}
	m.G0 = b + 2208
	return
a:
	return
c:
	G = Fn3696(m, l, 72)
	a = m.M
	c = G
	goto d
f:
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[8]))))
	j = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if uint32(N) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = g + u
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(g)>>4)))) = uint8(t)
	d = g
i:
	h = p + d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	v = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn3768(m, d, w, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	Fn1774(m, b+128, b+v, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
h:
	P = Fn3696(m, u, t)
	a = m.M
	d = P
	goto i
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, u int32
	var v, w, x float64
	var d, y, z, A, e, f, g, B, C, h, D, E, F, G, H, I int64
	var i int64
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	c = n + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn3806(m, b+160, b+80, 88696, 1097144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	p = Fn3786(m, b+64, 88760, 7)
	a = m.M
	if p == 0 {
		goto c
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	if e == 0 {
		goto d
	}
	f = 4680832655430778880
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1559(m, b+128, b+48, 88696, b+32, 1097216, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = x
	if h == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1559(m, b+96, b+16, 3152, b, 1097288, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
g:
	m.G0 = b + 2240
	return
a:
	return
e:
	Fn3694(m, 42, 85048)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3694(m, 42, 85048)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, d, e, f int32
	var c, t, u, g, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O int64
	var h, i, P float64
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+192)) < 131073 {
		goto c
	}
	Fn1427(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn3806(m, b+176, b+112, 135360, 1141640)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	if 1 < uint64(g+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+176))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(P) != 0) != 0 {
		f = d
		goto h
	}
e:
	f = b
h:
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2240
	return
a:
	return
b:
	y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn3806(m, b+144, b+80, 47992, 1141712)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn3806(m, b+128, b+64, 92360, 1141784)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn2475(m, b+160, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
f:
	if g == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	o = Fn3680(m, b+96)
	a = m.M
	if o != 0 {
		goto d
	}
	goto b
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto i
}
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, c, u, v, w, x, y, z, A, d, e, B, C int64
	var D, E, F, G int64
	var H, I, J float64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+96)) < 131073 {
		goto c
	}
	Fn1427(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn3806(m, b+80, b+64, 149152, 1449800)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 7 {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(H) == 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u != c {
		goto g
	}
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(I, float64(0)) != 0 {
		goto b
	}
d:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2160
	return
a:
	return
b:
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn3806(m, b+2144, b+16, 5336, 1449872)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	e = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l1))) = e
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 1 {
		goto h
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1523(m, b+2144, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_add(J, float64(-1))
	goto e
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	k = Fn3800(m, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
	goto b
	goto b
}
func Fn1157(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, f, d, p, q, r, s int32
	var c, t, u, v, w, x, y, g, h, z, A, B, C, i int64
	var e, j float64
	k = m.G0
	a = k - 2208
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+144)) < 131073 {
		goto d
	}
	Fn1427(m, a+144)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	f = o + l1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	e = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto e
	}
	j = float64(0)
	if base.F64_gt(e, j)|base.F64_lt(e, j) == 1 {
		goto b
	}
c:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 2208
	return
a:
	return
b:
	v = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	Fn3806(m, a+128, a+64, 84560, 1592432)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y
	Fn3806(m, a+112, a+48, 84576, 1592504)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4686718890930077696
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	z = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	Fn2464(m, a+2192, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
e:
	if d&255 == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	p = Fn3680(m, a+80)
	b = m.M
	if p == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q, r, s int32
	var f, g float64
	var d, t, u, v, w, x, y, z, e, A, h, i, B, C, D, E int64
	var j int64
	k = m.G0
	a = k - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+192)) < 131073 {
		goto b
	}
	Fn1427(m, a+192)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	c = o + l1
	f = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = f
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	Fn3806(m, a+144, a+112, 91560, 1587680)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	Fn401(m, a+128, l1, a+96, a+80, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = g
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	A = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	Fn3806(m, a+128, a+48, 91560, 1587752)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = i
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn401(m, a+128, l1, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(b, uint32(l0))) = j
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, d, F, G int64
	var H, I, J, K, e int64
	var f, g float64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+144)) < 131073 {
		goto c
	}
	Fn1427(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if k == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	Fn1559(m, b+128, b+96, 3152, b+80, 1401128, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn1559(m, b+112, b+64, 189040, b+48, 1401200, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn1165(m, b+128, l1, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(d+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
h:
	m.G0 = b + 2192
	return
a:
	return
e:
	Fn3694(m, 42, 85048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1166(m, b+112, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	if d == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	p = Fn3680(m, b+16)
	a = m.M
	if p == 0 {
		goto b
	}
	goto d
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto h
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, e, k, l, n, o, p, q, r, s int32
	var f, c, d, t, u, v, w, x, y, g, h, z, A, B, C, i int64
	var D float64
	j = m.G0
	a = j - 4320
	m.G0 = a
	e = 33030144
	if uint32(e) <= uint32(a+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+160)) < 131073 {
		goto b
	}
	Fn1427(m, a+160)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4611686018427387904
	if uint32(e) <= uint32(a+2272) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+2272)) < 131073 {
		goto c
	}
	Fn1427(m, a+2272)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	v = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	Fn1101(m, a+2224, l1, a+112, a+96, a+80, a+64)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn492(m, a+144, l1, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+152))
	if r != 7 {
		goto d
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+144))
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto e
	}
d:
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	h = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	Fn300(m, a+2272, l1, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 4320
	return
a:
	return
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, e, k, l, n, o, p, q, r, s, t int32
	var f, c, d, u, v, w, x, y, z, g, h, A, B, C, D, E int64
	var F, i int64
	var G float64
	j = m.G0
	b = j - 4320
	m.G0 = b
	e = 33030144
	if uint32(e) <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4611686018427387904
	if uint32(e) <= uint32(b+2272) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+2272)) < 131073 {
		goto c
	}
	Fn1427(m, b+2272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn1101(m, b+2224, l1, b+112, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn492(m, b+144, l1, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r != 7 {
		goto d
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(G) == 0 {
		goto e
	}
d:
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn300(m, b+2272, l1, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
g:
	m.G0 = b + 4320
	return
a:
	return
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
}
func Fn1227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, d, t, e, f, g int32
	var c, h, i, u, v, w, x, j, k, y, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	var K, L float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+192)) < 131073 {
		goto b
	}
	Fn1427(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	h = 4683929429930409984
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn1878(m, b+176, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(K, float64(0)) != 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn3806(m, b+160, b+32, 136480, 1144736)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = b + 160
e:
	A = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	L = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(L) != 0) != 0 {
		g = e
		goto g
	}
c:
	g = b
g:
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
h:
	m.G0 = b + 2240
	return
a:
	return
d:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn1978(m, b+160, b+64, -199021106)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn3806(m, b+144, b+48, 136480, 1144808)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = b + 144
	goto e
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto h
}
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, e, f, t, u, v, g, h, w, x int32
	var y, z, i, j, A, B, C, c, D, E, k, F, G, H, I, J int64
	var l int64
	var n, K, d, o, L float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+144)) < 131073 {
		goto c
	}
	Fn1427(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn3806(m, b+2192, b+80, 147936, 1518704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	n = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	if base.I32_wrap_i64(i) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto b
	}
f:
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	f = e + l1
	K = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = K
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn2483(m, b+2192, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	c = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = d
	if 1 < uint64(c+-1) {
		goto g
	}
	o = float64(0)
	if base.F64_gt(d, o)|base.F64_lt(d, o) != 1 {
		goto b
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
i:
	m.G0 = b + 2208
	return
a:
	return
e:
	h = g + l1
	L = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = L
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn2492(m, b+96, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
b:
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	g = v
	goto e
g:
	if c == 0 {
		g = e
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	u = Fn3680(m, b+32)
	a = m.M
	if u != 0 {
		goto d
	}
	goto b
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn1370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, f, e, n, g, c, o, p, h, q, r, s, t int32
	var u int32
	var d, v, i, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L float64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	e = f + l1
	I = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = 5
	Fn1511(m, b+64, g)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+64))
	c = f + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(n)
	o = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(o)
	p = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+19)) = uint16(p)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if h != 0 {
		goto c
	}
	q = Fn3774(m, 147040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(q)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn2020(m, b+2144, b+48, 1064744, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = A
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	L = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = L
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s != 0 {
		goto e
	}
	Fn3694(m, 42, 85048)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
e:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn1559(m, b+2160, b+16, 86328, b, 1356128, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2176
	return
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, c, d, t, l, n, b, u, e, v, o, h, w, x, y, z int32
	var i, f, W, g, X, A, B, Y, C, Z, D, E, aa, F, ab, G int32
	var H, ac, I, ad, p, J, j, K, L, ae, N, af, O int32
	var k, P, Q, R, q, r, ag, s, S, T, U int64
	V = m.G0
	c = V - 16
	m.G0 = c
	d = l1 - l0
	if uint32(d) <= 7 {
		goto a
	}
	t = 1
	l = int32(uint32(d)>>(uint(t)%32))&2147483646 + l0
	n = l + -1
	if uint32(l+t) < uint32(n) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 1
	P = 0
	Q = base.I64_extend_i32_u(d)
	e = (64 - base.I32_wrap_i64(base.I64_clz(Q+-1))) & 65535
	if e <= 63 {
		goto c
	}
	q = 0
	r = k << (uint(base.I64_extend_i32_u(e)) % 64)
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	if b == 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	v = b & 3
	o = n
	s = Q
	h = u + b*n
d:
	w = 0
	S = s<<13 ^ s
	T = int64(uint64(S)>>7) ^ S
	U = T<<17 ^ T
	x = base.I32_wrap_i64(U & (ag + 4294967295))
	if uint32(x) < uint32(d) {
		goto e
	}
	y = d
f:
	z = u + (l0+x-y)*b
	if uint32(b) < 4 {
		J = w
		goto g
	}
	i = 0
h:
	f = h + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = z + i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	A = 1
	B = f + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = g + A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(Y)
	D = 2
	E = f + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = g + D
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	G = 3
	H = f + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = g + G
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ac)
	p = i + 4
	if b&-4 != p {
		i = p
		goto h
	}
	if v == 0 {
		goto i
	}
	J = p
g:
	j = J
	K = v
j:
	L = h + j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = z + j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ae)
	O = K + -1
	if O != 0 {
		j = j + 1
		K = O
		goto j
	}
i:
	if base.B2i32(uint32(l) < uint32(o)) == 0 {
		o = o + 1
		s = U
		h = h + b
		goto d
	}
a:
	m.G0 = c + 16
	return
c:
	if e == 0 {
		q = k
		r = P
		goto b
	}
	R = base.I64_extend_i32_u(e)
	q = k << (uint(R) % 64)
	r = int64(uint64(k)>>(uint(base.I64_extend_i32_u(0-e))%64)) | P<<(uint(R)%64)
	goto b
e:
	y = w
	goto f
}
func Fn1419(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var A, b, j, k, l, n, o, p, c, d, B, e int32
	var q, r, s, t, u, v, w, x, h, i, C, y, D, z, f, g int64
	_ = B
	A = m.G0
	b = A - 16
	m.G0 = b
	q = l2 & 9223372036854775807
	r = 9223090561878065152
	if q == r {
		j = base.B2i32(l1 != 0)
	} else {
		j = base.B2i32(uint64(r) < uint64(q))
	}
	s = l2 & 9223372036854775807
	t = 9223090561878065152
	if s == t {
		k = base.B2i32(l1 != 0)
	} else {
		k = base.B2i32(uint64(t) < uint64(s))
	}
	if j|k == 0 {
		l = 0
		n = base.I32_wrap_i64(int64(uint64(l2) >> 48))
		o = 32767
		p = n & o
		if p == o {
			f = l1
			g = l2
			e = l
		} else {
			if p != 0 {
				f = l1
				g = l2&-9223090561878065153 | 4611123068473966592
				e = n&32767 + -16382
			} else {
				if l1|l2&281474976710655 == 0 {
					f = l1
					g = l2
					e = l
				} else {
					u = 16
					v = l2<<(uint(u)%64) | int64(uint64(l1)>>48)
					if v != 0 {
						w = base.I64_clz(v)
					} else {
						w = base.I64_clz(l1<<(uint(u)%64)) + 64
					}
					c = base.I32_wrap_i64(w)
					d = (c + 1) & 127
					if d <= 63 {
						if d == 0 {
							h = l1
							i = l2
						} else {
							x = base.I64_extend_i32_u(d)
							h = l1 << (uint(x) % 64)
							i = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-d))%64)) | l2<<(uint(x)%64)
						}
					} else {
						h = 0
						i = l1 << (uint(base.I64_extend_i32_u(d)) % 64)
					}
					*(*int64)(unsafe.Add(a, uint32(b))) = h
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
					C = *(*int64)(unsafe.Add(a, uint32(b)))
					B = base.B2i32(uint32(c&127) < 111)
					if uint32(c&127) < 111 {
						y = C
					} else {
						y = 0
					}
					D = *(*int64)(unsafe.Add(a, uint32(b)+8))
					if uint32(c&127) < 111 {
						z = D & 281474976710655
					} else {
						z = 0
					}
					f = y
					g = l2&int64(-9223372036854775807-1) | z | 4611123068473966592
					e = -16382 - c
				}
			}
		}
	} else {
		f = l1
		g = l2
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 16
	return
}
func Fn1439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, d, s, e, t, f, u, v, w, g, x int32
	var y int32
	var z, A, B, C, D, E, F, G, h, c, H, I, J, i, K, L int64
	var j int64
	var N, k, l float64
	n = m.G0
	b = n - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+176)) < 131073 {
		goto c
	}
	Fn1427(m, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn1759(m, b+160, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+160))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn2040(m, b+144, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	d = 0
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	e = Fn3674(m, d, 6)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	f = e + t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 20
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(e)
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn1931(m, b+128, b+48, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(i+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2224
	return
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	g = w + base.I32_trunc_sat_f64_u(N)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = x & 254
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	goto d
e:
	if i == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	v = Fn3680(m, b)
	a = m.M
	if v != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, k, l, n, o, g, d, w, x, y, z, c int32
	var A, p, e, q, B, C, D, h, i, j int32
	var E, F, G, r, H, I, J, K, L, f, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y int64
	var Z, aa float64
	s = m.G0
	b = s - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+224)) < 131073 {
		goto b
	}
	Fn1427(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = 0
	E = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = k + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Z = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Z
	n = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	g = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(w) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + o
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = 72
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
e:
	A = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	e = p + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = 0
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn2068(m, b+160, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn2464(m, b+144, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto c
	}
	if i&2147483519 == 67 {
		goto c
	}
	aa = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0) != 0 {
		j = h
		goto g
	}
c:
	j = b
g:
	V = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
h:
	m.G0 = b + 2272
	return
a:
	return
d:
	z = Fn3696(m, o, 72)
	a = m.M
	c = z
	goto e
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
}
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w int32
	var c, x, y, e, z, A, B, C int64
	var D, E, f, g float64
	_ = p
	h = m.G0
	b = h - 4160
	m.G0 = b
	d = 33030144
	if uint32(d) <= uint32(b+64) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+64)) < 131073 {
		goto c
	}
	Fn1427(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	k = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = k
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1469(m, b+2112, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(b+2112) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+2112)) < 131073 {
		goto d
	}
	Fn1427(m, b+2112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, _consts[48])) = D
	p = 0
	*(*int64)(unsafe.Add(a, _consts[49])) = 3
	E = *(*float64)(unsafe.Add(a, _consts[50]))
	if 33030144 <= uint32(b+2112) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+2112)) < 131073 {
		goto e
	}
	Fn1427(m, b+2112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(E), int32(1))
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = s
	Fn1470(m, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn1470(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(e+-1) {
		goto g
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+48))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
f:
	m.G0 = b + 4160
	return
a:
	return
b:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn3692(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e == 0 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	v = Fn3680(m, b+16)
	a = m.M
	if v == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1480(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s, t int32
	var c, f, d, u, e, v, w, x, y, z, A, B, C, D, E, F int64
	var G, g int64
	var h float64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(j-(a+240)) < 131073 {
		goto b
	}
	Fn1427(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[52]))
	if l != 0 {
		h = float64(73768)
		goto d
	}
	n = Fn1831(m)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = base.F64_convert_i32_u(n)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = h
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn1575(m, a+224, a+128, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if q != 32 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	Fn1899(m, a+160, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2288
	return
a:
	return
e:
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	Fn3806(m, a+208, a+96, 81152, 1052136)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	Fn2464(m, a+160, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, k, l, n, f, o, p, q, r, s, t, g, u, v, w int64
	var x, y, z int64
	var A, b, c, B, C, D, d, E, F, G int32
	var H, I, h, i float64
	e = 0
	A = m.G0
	b = A - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 6 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(H) == 0) != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn1759(m, b+144, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto c
	}
	if f != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn2464(m, b+128, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(g+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = float64(0)
	d = base.F64_gt(h, i) | base.F64_lt(h, i)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
g:
	m.G0 = b + 160
	return
h:
	Fn3694(m, 42, 25648)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3694(m, 42, 25600)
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
c:
	if c != 6 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1557(m, l0, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
f:
	if base.B2i32(g == 0) != 0 {
		d = 0
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	D = Fn3680(m, b+32)
	a = m.M
	d = D
	goto d
}
func Fn1573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, g, h, i, c, n, o, p, q int32
	var r, s, d, j, k, e float64
	var t, u, v, w, f, x, y, z, A, B, C, D, E, F int64
	l = m.G0
	b = l - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = g & -129
	if h == 67 {
		goto a
	}
	if g < 6 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != i) == i {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(s) == 0) != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1802(m, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if base.I32_wrap_i64(f) != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	if 1 < uint64(f+-1) {
		goto g
	}
	j = float64(0)
	e = base.F64_convert_i32_s(base.F64_gt(d, j) | base.F64_lt(d, j))
c:
	if base.F64_ne(e, float64(0)) != 0 {
		goto h
	}
a:
	if h != 67 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 80
	return
h:
	Fn3694(m, 42, 25528)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	if c == 9 {
		goto j
	}
	k = float64(0)
k:
	e = k
	goto c
g:
	if base.B2i32(f == 0) != 0 {
		e = base.F64_convert_i32_s(int32(0))
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	o = Fn3680(m, b+16)
	a = m.M
	e = base.F64_convert_i32_s(o)
	goto c
j:
	k = float64(1)
	goto k
i:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B&4294967167 == 67 {
		C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		D = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn1506(m, l0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, ar, as, n, I, J, t, K, L, N, b, at, d, i, au, av int32
	var aw, u, ax, o, v, e, ay, az, aA, aB, aC, w, aD, aE, aF, aG int32
	var O, p, x, f, aH, aI, aJ, aK, aL, aM, aN, g, j, aO, aP, aQ int32
	var y, aR, q, z, h, aS, aT, aU, aV, aW, A, aX, aY, aZ, a0, k int32
	var P, B, Q, R, a1, a2, a3, S, T, U, l int32
	var a4, c, V, W, X float64
	var a5, a6, Y, C, a7, a8, Z, aa, D, ab, E, ac, ad, r, ae, af int64
	var ag, a9, ba, bb, ah, F, bc, bd, ai, aj, G, ak, H, al, am, s int64
	var an, ao, ap, be int64
	_, _, _, _, _, _, _, _, _ = as, av, aD, aG, aP, aX, a0, a1, a2
	aq = l0
	ar = l1
	as = 0
	n = *(*int32)(unsafe.Add(a, _consts[57]))
	I = n + 1
	J = I * 24
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	if t < J {
		goto h
	}
	a4 = *(*float64)(unsafe.Add(a, _consts[59]))
	X = a4
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = I
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	S = n*24 + base.I32_trunc_sat_f64_u(X)
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto j
	}
	U = T
k:
	l = a3 + U
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aq)
	return n
h:
	if t != 0 {
		goto l
	}
	c = float64(8192)
m:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	N = base.I32_trunc_sat_f64_s(c)
n:
	b = N
o:
	if b < J {
		b = b << 1
		goto o
	}
	if uint32(b) < 8193 {
		goto p
	}
	at = m.G0
	d = at - 32
	m.G0 = d
	i = b
e:
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	if au != 0 {
		goto q
	}
	Fn3698(m)
	a = m.M
	goto e
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto r
	}
	K = 2147483647
s:
	if base.F64_ne(c, c) != 0 {
		goto t
	}
	L = K
u:
	N = L
	goto n
l:
	c = base.F64_convert_i32_s(t)
	goto m
r:
	K = -2147483648
	goto s
t:
	L = 0
	goto u
a:
	P = 2147483647
	if uint32(k) < uint32(P) {
		goto v
	}
	B = P
w:
	V = base.F64_convert_i32_u(B)
	W = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(W, float64(0)) != 0 {
		goto f
	}
	Q = n * 24
	if Q == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, R+B, R+base.I32_trunc_sat_f64_u(W), Q)
f:
	*(*int64)(unsafe.Add(a, _consts[61])) = 195
	a1 = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = V
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	X = V
	goto i
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[62]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[8]))))
	x = O * 12
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aH) <= uint32(f) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = f + p
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = 254
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(f)>>4)))) = uint8(aK)
	if p == aI {
		k = f
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aM+f, aL, p)
	k = f
	goto a
y:
	k = w
	goto a
z:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a9) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	aG = Fn3668(m, aF, 33562026, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = e + o
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(e)>>4)))) = uint8(aA)
	if o == 0 {
		w = e
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aC+e, aB, o)
	w = e
	goto b
q:
	av = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[66]))
	a6 = *(*int64)(unsafe.Add(a, _consts[67]))
	Y = a5 + a6
	C = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	a7 = *(*int64)(unsafe.Add(a, _consts[69]))
	if a7 < 51 {
		E = C
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[70]))
	Z = a8 << 1
	aa = 134217728
	if Z < aa {
		goto C
	}
	D = aa
D:
	if C < D {
		goto E
	}
	ab = C
F:
	E = ab
B:
	ac = 134217728
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ad) < uint64(ac) {
		goto G
	}
	r = 0
H:
	ae = 1048576
	if uint64(ae) < uint64(r) {
		goto I
	}
	af = ae
J:
	if uint64(r) < uint64(E) {
		goto K
	}
	ag = E
L:
	if Y < ag {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, Y)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	aw = Fn3718(m, i, 0)
	a = m.M
	w = aw
	goto b
C:
	D = Z
	goto D
E:
	ab = D
	goto F
G:
	r = int64(uint64(ac-ad) >> 2)
	goto H
I:
	af = r
	goto J
K:
	ag = af
	goto L
N:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[62]))))
	ax = Fn3716(m, u)
	a = m.M
	if ax == 0 {
		goto z
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[8]))))
	v = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(ay) <= uint32(e) {
		i = o
		goto e
	}
	goto A
x:
	aN = m.G0
	g = aN - 32
	m.G0 = g
	j = p
g:
	aO = *(*int32)(unsafe.Add(a, _consts[60]))
	if aO != 0 {
		goto O
	}
	Fn3698(m)
	a = m.M
	goto g
P:
	k = A
	goto a
Q:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	be = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(be) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[65]))
	a0 = Fn3668(m, aZ, 33562026, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = h + q
	aT = *(*int32)(unsafe.Add(a, _consts[11]))
	aU = -2
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(h)>>4)))) = uint8(aU)
	if q == 0 {
		A = h
		goto c
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aW+h, aV, q)
	A = h
	goto c
O:
	aP = 0
	ba = *(*int64)(unsafe.Add(a, _consts[66]))
	bb = *(*int64)(unsafe.Add(a, _consts[67]))
	ah = ba + bb
	F = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bc = *(*int64)(unsafe.Add(a, _consts[69]))
	if bc < 51 {
		H = F
		goto S
	}
	bd = *(*int64)(unsafe.Add(a, _consts[70]))
	ai = bd << 1
	aj = 134217728
	if ai < aj {
		goto T
	}
	G = aj
U:
	if F < G {
		goto V
	}
	ak = F
W:
	H = ak
S:
	al = 134217728
	am = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(am) < uint64(al) {
		goto X
	}
	s = 0
Y:
	an = 1048576
	if uint64(an) < uint64(s) {
		goto Z
	}
	ao = an
aa:
	if uint64(s) < uint64(H) {
		goto ab
	}
	ap = H
ac:
	if ah < ap {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, ah)
	a = m.M
ad:
	if uint32(j) < 8193 {
		goto ae
	}
	aQ = Fn3718(m, j, 0)
	a = m.M
	A = aQ
	goto c
T:
	G = ai
	goto U
V:
	ak = G
	goto W
X:
	s = int64(uint64(al-am) >> 2)
	goto Y
Z:
	ao = s
	goto aa
ab:
	ap = ao
	goto ac
ae:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[62]))))
	aR = Fn3716(m, y)
	a = m.M
	if aR == 0 {
		goto Q
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[8]))))
	z = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aS) <= uint32(h) {
		j = q
		goto g
	}
	goto R
v:
	B = k
	goto w
j:
	U = S
	goto k
}
func Fn1615(m *base.Module, l0 int32) {
	a := m.M
	var aw float64
	var k, s, t, u, Q, v, R, b, S, w, ax, c, h, ay, az, aA int32
	var x, aB, l, y, d, aC, aD, aE, aF, aG, z, aH, aI, aJ, aK, T int32
	var n, A, e, aL, aM, aN, aO, aP, f, i, aQ, aR, aS, B, aT, o int32
	var C, g, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, j, U, E, V int32
	var W, p, F, X, a3, G, H, Y, Z, aa, I, a4, a5, a6, ab, ac int32
	var a7 int32
	var a8, a9, ad, J, ba, bb, ae, af, K, ag, L, ah, ai, q, aj, ak int64
	var al, bc, bd, be, am, N, bf, bg, an, ao, O, ap, P, aq, ar, r int64
	var as, at, au, bh, av int64
	_, _, _, _, _, _, _, _ = az, aH, aK, aR, aZ, a2, a4, a7
	aw = *(*float64)(unsafe.Add(a, _consts[71]))
	if base.F64_ne(aw, float64(0)) != 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = k
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = s + 30068
	u = k
	Q = k
	v = k
g:
	R = int32(*(*int8)(unsafe.Add(a, uint32(t+u))))
	b = int32(int64(R&127<<(uint(v)%32)) | int64(Q))
	S = u + 1
	if R < 0 {
		u = S
		Q = b
		v = v + 7
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = S
	w = b * 5
	if uint32(w) < 8193 {
		goto h
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	h = w
e:
	ay = *(*int32)(unsafe.Add(a, _consts[60]))
	if ay != 0 {
		goto i
	}
	Fn3698(m)
	a = m.M
	goto e
d:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	return
a:
	U = 2147483647
	if uint32(j) < uint32(U) {
		goto j
	}
	E = U
k:
	if b < 1 {
		goto l
	}
	V = s + E
	W = 0
	p = W
	F = W
m:
	*(*int32)(unsafe.Add(a, uint32(V+p<<2))) = F
	X = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[72]))
	G = a3
	H = X
	Y = X
n:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(t+G))))
	aa = int32(int64(Z&127<<(uint(H)%32)) | int64(Y))
	I = G + 1
	if Z < 0 {
		G = I
		H = H + 7
		Y = aa
		goto n
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+I))))
	*(*uint8)(unsafe.Add(a, uint32(V+b<<2+p))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = 1
	*(*int32)(unsafe.Add(a, _consts[72])) = a6 + ab
	ac = p + ab
	if ac != b {
		p = ac
		F = aa + F
		goto m
	}
l:
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	a7 = 0
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(E)
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	goto d
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[62]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[8]))))
	A = T * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if uint32(aL) <= uint32(e) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = e + n
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = 254
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(e)>>4)))) = uint8(aO)
	if n == aM {
		j = e
		goto a
	}
	base.MemoryFill(m, s+e, int32(0), n)
	j = e
	goto a
p:
	j = z
	goto a
q:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	bc = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[65]))
	aK = Fn3668(m, aJ, 33562026, c)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = d + l
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = -2
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(d)>>4)))) = uint8(aE)
	if l == 0 {
		z = d
		goto b
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aG+d, aF, l)
	z = d
	goto b
i:
	az = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[66]))
	a9 = *(*int64)(unsafe.Add(a, _consts[67]))
	ad = a8 + a9
	J = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	ba = *(*int64)(unsafe.Add(a, _consts[69]))
	if ba < 51 {
		L = J
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, _consts[70]))
	ae = bb << 1
	af = 134217728
	if ae < af {
		goto t
	}
	K = af
u:
	if J < K {
		goto v
	}
	ag = J
w:
	L = ag
s:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ai) < uint64(ah) {
		goto x
	}
	q = 0
y:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto z
	}
	ak = aj
A:
	if uint64(q) < uint64(L) {
		goto B
	}
	al = L
C:
	if ad < al {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, ad)
	a = m.M
D:
	if uint32(h) < 8193 {
		goto E
	}
	aA = Fn3718(m, h, 0)
	a = m.M
	z = aA
	goto b
t:
	K = ae
	goto u
v:
	ag = K
	goto w
x:
	q = int64(uint64(ah-ai) >> 2)
	goto y
z:
	ak = q
	goto A
B:
	al = ak
	goto C
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[62]))))
	aB = Fn3716(m, x)
	a = m.M
	if aB == 0 {
		goto q
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	y = x * 12
	d = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aC) <= uint32(d) {
		h = l
		goto e
	}
	goto r
o:
	aP = m.G0
	f = aP - 32
	m.G0 = f
	i = n
f:
	aQ = *(*int32)(unsafe.Add(a, _consts[60]))
	if aQ != 0 {
		goto F
	}
	Fn3698(m)
	a = m.M
	goto f
G:
	j = D
	goto a
H:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = a0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bh = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	a1 = *(*int32)(unsafe.Add(a, _consts[65]))
	a2 = Fn3668(m, a1, 33562026, f)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9]))) = g + o
	aV = *(*int32)(unsafe.Add(a, _consts[11]))
	aW = -2
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(g)>>4)))) = uint8(aW)
	if o == 0 {
		D = g
		goto c
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aY+g, aX, o)
	D = g
	goto c
F:
	aR = 0
	bd = *(*int64)(unsafe.Add(a, _consts[66]))
	be = *(*int64)(unsafe.Add(a, _consts[67]))
	am = bd + be
	N = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bf = *(*int64)(unsafe.Add(a, _consts[69]))
	if bf < 51 {
		P = N
		goto J
	}
	bg = *(*int64)(unsafe.Add(a, _consts[70]))
	an = bg << 1
	ao = 134217728
	if an < ao {
		goto K
	}
	O = ao
L:
	if N < O {
		goto M
	}
	ap = N
N:
	P = ap
J:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ar) < uint64(aq) {
		goto O
	}
	r = 0
P:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto Q
	}
	at = as
R:
	if uint64(r) < uint64(P) {
		goto S
	}
	au = P
T:
	if am < au {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, am)
	a = m.M
U:
	if uint32(i) < 8193 {
		goto V
	}
	aS = Fn3718(m, i, 0)
	a = m.M
	D = aS
	goto c
K:
	O = an
	goto L
M:
	ap = O
	goto N
O:
	r = int64(uint64(aq-ar) >> 2)
	goto P
Q:
	at = r
	goto R
S:
	au = at
	goto T
V:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[62]))))
	aT = Fn3716(m, B)
	a = m.M
	if aT == 0 {
		goto H
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[8]))))
	C = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if uint32(aU) <= uint32(g) {
		i = o
		goto f
	}
	goto I
j:
	E = j
	goto k
}
func Fn1619(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, c, A, B, C, D, ah, ai, aj, E, d, ak, al, F, i, p int32
	var e, am, an, ao, ap, aq, ar, G, q, H, r, b, j, I, J, as int32
	var s, at, K, au, L, N, O, P, Q, R, S, T, av, U, t, u int32
	var V, v, w, aw, k, x, ax, ay, W, X, l, Y, y, az, z, aA int32
	var aB, f, Z, aa int32
	var n, ab, ac, aC int64
	var g, aD, ad, ae, aE, af, o, h float64
	_, _, _ = at, au, aw
	ag = m.G0
	c = ag - 64
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	A = 34166944
f:
	n = *(*int64)(unsafe.Add(a, uint32(A)))
	if l0 != 0 {
		goto g
	}
	B = 34166936
h:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = g
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ab
	aC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	C = Fn3801(m, c+16, c)
	a = m.M
	if C != 2 {
		E = C
		goto i
	}
	if base.I32_wrap_i64(n) == 2 {
		h = g
		goto a
	}
	if n&4294967167 != 67 {
		h = g
		goto a
	}
	D = base.I32_trunc_sat_f64_u(g)
	if D == 0 {
		goto j
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+D)))
	E = base.B2i32(aj == ah)
i:
	if E == 0 {
		h = g
		goto a
	}
j:
	if l0 != 0 {
		goto k
	}
	d = 3
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[8]))))
	p = F * 12
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(am) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = e + i
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = -2
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(e)>>4)))) = uint8(ao)
	if i == 0 {
		G = e
		goto c
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aq+e, ap, i)
	q = e
n:
	H = 2147483647
	if uint32(q) < uint32(H) {
		goto o
	}
	r = H
p:
	b = 0
	j = al + r
q:
	if 127 < uint32(b) {
		goto r
	}
	if l0 != 0 {
		goto s
	}
	if uint32(b+-65) < 26 {
		goto t
	}
	I = b
u:
	aa = I
v:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aa)
w:
	b = b + 1
	j = j + 2
	goto q
e:
	A = 34166928
	goto f
g:
	B = 34166920
	goto h
a:
	m.G0 = c + 64
	return base.I32_trunc_sat_f64_u(h)
k:
	d = 2
	goto l
c:
	q = G
	goto n
m:
	ar = Fn3696(m, i, ak)
	a = m.M
	G = ar
	goto c
o:
	r = q
	goto p
r:
	as = m.G0
	s = as - 16
	m.G0 = s
	Fn1616(m, s, d)
	a = m.M
	at = base.B2i32(d == 2)
	if d == 2 {
		goto x
	}
	K = 34167000
y:
	au = base.B2i32(d == 1)
	if d == 1 {
		goto z
	}
	L = K
A:
	if d != 0 {
		goto B
	}
	N = 34166952
C:
	aD = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.I32_trunc_sat_f64_u(aD)
	if d == 2 {
		goto D
	}
	P = 34169416
E:
	if d == 1 {
		goto F
	}
	Q = P
G:
	if d != 0 {
		goto H
	}
	R = 34169404
I:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = S + -1
	if T < 1 {
		goto J
	}
	av = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	t = av
	u = T
K:
	V = 1
	v = int32(uint32(u+t+V) >> (uint(V) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(U+O+v<<4)))
	aw = base.B2i32(b < w)
	if b < w {
		goto L
	}
	k = v
M:
	if b < w {
		goto N
	}
	x = u
O:
	if k < x {
		t = k
		u = x
		goto K
	}
	W = k << 4
	X = U
P:
	l = X + O + W
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if b < Y {
		f = b
		goto b
	}
	y = b - Y
	ad = base.F64_convert_i32_s(y)
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ae = base.F64_convert_i32_s(z)
	if y < 1 {
		goto d
	}
	if z < 1 {
		goto d
	}
	aA = base.I32_rem_u_s(y, z)
	af = base.F64_convert_i32_u(aA)
Q:
	if base.F64_ne(af, float64(0)) != 0 {
		f = b
		goto b
	}
	if base.F64_ge(base.F64_div(ad, ae), base.F64_convert_i32_s(az)) != 0 {
		f = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f = aB + b
b:
	m.G0 = s + 16
	if 1114111 < f {
		goto R
	}
	Z = f
S:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Z)
	if b != 1535 {
		goto w
	}
	o = base.F64_convert_i32_u(r)
	if l0 == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	*(*float64)(unsafe.Add(a, _consts[77])) = o
	h = o
	goto a
s:
	if uint32(b+-97) < 26 {
		goto U
	}
	J = b
V:
	aa = J
	goto v
t:
	I = b + 32
	goto u
U:
	J = b + -32
	goto V
x:
	K = 34166984
	goto y
z:
	L = 34166968
	goto A
B:
	N = L
	goto C
J:
	if S == 0 {
		f = b
		goto b
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	W = ax
	X = ay
	goto P
D:
	P = 34169412
	goto E
F:
	Q = 34169408
	goto G
H:
	R = Q
	goto I
L:
	k = t
	goto M
N:
	x = v + -1
	goto O
d:
	aE = Fn3843(m, ad, ae)
	a = m.M
	af = aE
	goto Q
R:
	Z = 0
	goto S
T:
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	*(*float64)(unsafe.Add(a, _consts[79])) = o
	h = o
	goto a
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, k, as, at, r, s, c, n, d, au, t, u, av, v int32
	var w, aw, ax, ay, az, aA, x, y, aB, z, A, aC, aD, aE, B, C int32
	var D, e, o, f, aF, E, F, aG, G, H, aH, aI, aJ, aK, aL, I int32
	var J, aM, K, L, aN, aO, aP, N, O, P, Q, aQ, aR, aS, R, S int32
	var aT, T, U, aU, aV, aW, aX, V, W, aY, aZ, a0, X, Y, a1, Z int32
	var aa, a2, a3, a4, a5 int32
	var a6, a7, a8, i, j float64
	var a9, ba, bb, bc, bd, be, ab, bf, bg, bh, bi, bj, bk, ac, g, ad int64
	var ae, af, ag, ah, ai, bl, p, bm, bn, aj, h, l, ak, al, am, an int64
	var bo, q, bp, bq, ao, ap int64
	aq = m.G0
	b = aq - 96
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = ar + base.I32_trunc_sat_f64_u(a6)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+34)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	switch at {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	h = *(*int64)(unsafe.Add(a, uint32(k)))
	if 18444492273895866367 < uint64(h) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	W = b + 64
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	al = l + -1
	if 3 < uint64(al) {
		goto c
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	am = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(am) {
		goto r
	}
	an = am
s:
	q = an
j:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(aZ+l3)+16)) = q
	if l3 == aY {
		goto d
	}
	a0 = 0
	X = *(*int32)(unsafe.Add(a, _consts[60]))
	if X == a0 {
		goto d
	}
	Y = int32(uint32(l3) >> 4)
	if uint32(l3) < uint32(X) {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[81]))
	Z = int32(uint32(l3) >> 5)
	aa = a1 + Z&134217472 + Z&224
	bp = *(*int64)(unsafe.Add(a, uint32(aa)))
	bq = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bp&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bq^-1) == 0 {
		goto u
	}
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(l3)>>9)))) = uint8(a3)
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+Y))))
	switch a5 + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn3719(m, l3, 248)
	a = m.M
d:
	Fn3677(m, l3)
	a = m.M
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(W))) = ao
k:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 96
	return
o:
	g = *(*int64)(unsafe.Add(a, uint32(k)))
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
l:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	P = b + 64
	Q = b + 48
	i = *(*float64)(unsafe.Add(a, uint32(Q)))
	af = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto w
	}
	ah = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ah) {
		goto x
	}
	ai = ah
y:
	p = ai
m:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(aR+l2)+16)) = p
	if l2 == aQ {
		goto f
	}
	aS = 0
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	if R == aS {
		goto f
	}
	S = int32(uint32(l2) >> 4)
	if uint32(l2) < uint32(R) {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, _consts[81]))
	T = int32(uint32(l2) >> 5)
	U = aT + T&134217472 + T&224
	bm = *(*int64)(unsafe.Add(a, uint32(U)))
	bn = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if bm&(int64(1)<<(uint(base.I64_extend_i32_u(S))%64))&(bn^-1) == 0 {
		goto A
	}
z:
	aU = *(*int32)(unsafe.Add(a, _consts[80]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l2)>>9)))) = uint8(aV)
A:
	aW = *(*int32)(unsafe.Add(a, _consts[11]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+S))))
	switch aX + -246 {
	case 0, 2:
		goto f
	default:
	}
	Fn3719(m, l2, 248)
	a = m.M
f:
	Fn3677(m, l2)
	a = m.M
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(P))) = aj
	goto k
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	r = b + 80
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b+32)))
	c = base.I32_trunc_sat_f64_u(a7)
	n = s + c
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l2
	if c == 0 {
		goto a
	}
	aA = 0
	x = *(*int32)(unsafe.Add(a, _consts[60]))
	if x == aA {
		goto a
	}
	y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(x) {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, _consts[81]))
	z = int32(uint32(c) >> 5)
	A = aB + z&134217472 + z&224
	bd = *(*int64)(unsafe.Add(a, uint32(A)))
	be = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(y))%64))&(be^-1) == 0 {
		goto D
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[80]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
D:
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aE+y))))
	if B == 32 {
		goto a
	}
	if B == 246 {
		goto a
	}
	Fn3719(m, c, 32)
	a = m.M
a:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(r))) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	C = b + 80
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = *(*float64)(unsafe.Add(a, uint32(b+16)))
	e = base.I32_trunc_sat_f64_u(a8)
	o = D + e
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l3
h:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l3
	if e == 0 {
		goto b
	}
	aL = 0
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	if I == aL {
		goto b
	}
	J = int32(uint32(e) >> 4)
	if uint32(e) < uint32(I) {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, _consts[81]))
	K = int32(uint32(e) >> 5)
	L = aM + K&134217472 + K&224
	bj = *(*int64)(unsafe.Add(a, uint32(L)))
	bk = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bj&(int64(1)<<(uint(base.I64_extend_i32_u(J))%64))&(bk^-1) == 0 {
		goto G
	}
F:
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(e)>>9)))) = uint8(aO)
G:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aP+J))))
	if N == 32 {
		goto b
	}
	if N == 246 {
		goto b
	}
	Fn3719(m, e, 32)
	a = m.M
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(C))) = ac
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(s+d)+24)) = l2
	au = 0
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	if t == au {
		goto g
	}
	u = int32(uint32(d) >> 4)
	if uint32(d) < uint32(t) {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[81]))
	v = int32(uint32(d) >> 5)
	w = av + v&134217472 + v&224
	bb = *(*int64)(unsafe.Add(a, uint32(w)))
	bc = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if bb&(int64(1)<<(uint(base.I64_extend_i32_u(u))%64))&(bc^-1) == 0 {
		goto I
	}
H:
	aw = *(*int32)(unsafe.Add(a, _consts[80]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>9)))) = uint8(ax)
I:
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+u))))
	switch az + -246 {
	case 0, 2:
		goto g
	default:
	}
	Fn3719(m, d, 248)
	a = m.M
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(D+f)+24)) = l3
	aF = 0
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	if E == aF {
		goto h
	}
	F = int32(uint32(f) >> 4)
	if uint32(f) < uint32(E) {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, _consts[81]))
	G = int32(uint32(f) >> 5)
	H = aG + G&134217472 + G&224
	bh = *(*int64)(unsafe.Add(a, uint32(H)))
	bi = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bh&(int64(1)<<(uint(base.I64_extend_i32_u(F))%64))&(bi^-1) == 0 {
		goto K
	}
J:
	aH = *(*int32)(unsafe.Add(a, _consts[80]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(f)>>9)))) = uint8(aI)
K:
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+F))))
	switch aK + -246 {
	case 0, 2:
		goto h
	default:
	}
	Fn3719(m, f, 248)
	a = m.M
	goto h
v:
	if g&4398046511104 != 0 {
		O = b + 64
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
e:
	p = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto m
w:
	if base.F64_ge(i, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	bl = Fn3797(m, i)
	a = m.M
	p = bl
	goto m
x:
	ai = 9221120237041090560
	goto y
p:
	if h&4398046511104 != 0 {
		V = b + 64
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
c:
	q = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto j
q:
	if base.F64_ge(j, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	bo = Fn3797(m, j)
	a = m.M
	q = bo
	goto j
r:
	an = 9221120237041090560
	goto s
}
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, e, o, b, f, U, p, q, V, r, W, h, s, t, X, Y int32
	var u, v, Z, w, x, aa, ab, ac, y, ad, ae, i, af, ag, ah, j int32
	var ai, aj, z, ak, al, am, c, A, B, C, an, ao, ap, D, E, aq int32
	var F, G, ar, as, at, au int32
	var av, d, g float64
	var H, I, J, K, L, k, N, aw, ax, ay, l, O, P, Q, az, n int64
	var aA, aB, R, S int64
	T = m.G0
	e = T - 32
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(av)
	f = o + b
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if U != 0 {
		goto e
	}
	p = f + 8
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto k
	}
	K = J
l:
	k = K
f:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = N
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = N
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	if b == 0 {
		goto a
	}
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	if u == Y {
		goto a
	}
	v = int32(uint32(b) >> 4)
	if uint32(b) < uint32(u) {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, _consts[81]))
	w = int32(uint32(b) >> 5)
	x = Z + w&134217472 + w&224
	aw = *(*int64)(unsafe.Add(a, uint32(x)))
	ax = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(ax^-1) == 0 {
		goto n
	}
m:
	aa = *(*int32)(unsafe.Add(a, _consts[80]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(b)>>9)))) = uint8(ab)
n:
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ac+v))))
	if y == 32 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ad = 32
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	i = int32(uint32(b) >> 13)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+i))))
	switch af + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	if q == 0 {
		goto e
	}
	c = q
q:
	A = o + c
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ay
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	C = e + 16
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	O = l + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto s
	}
	Q = P
t:
	n = Q
g:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ao+c)+16)) = n
	if c == an {
		goto d
	}
	ap = 0
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	if D == ap {
		goto d
	}
	E = int32(uint32(c) >> 4)
	if uint32(c) < uint32(D) {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, _consts[81]))
	F = int32(uint32(c) >> 5)
	G = aq + F&134217472 + F&224
	aA = *(*int64)(unsafe.Add(a, uint32(G)))
	aB = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(E))%64))&(aB^-1) == 0 {
		goto v
	}
u:
	ar = *(*int32)(unsafe.Add(a, _consts[80]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>9)))) = uint8(as)
v:
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+E))))
	switch au + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn3719(m, c, 248)
	a = m.M
d:
	Fn3677(m, c)
	a = m.M
	R = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(C))) = R
	if B != 0 {
		c = B
		goto q
	}
e:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = e + 32
	return
b:
	k = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
j:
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
	t = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
x:
	k = base.I64_extend_i32_u(t) | -2212217395085312
	goto f
k:
	K = 9221120237041090560
	goto l
h:
	V = 0
	r = Fn3674(m, V, 4)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	h = r + W
	L = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(d, float64(0))
	if uint64(L) < 4294967296 {
		goto y
	}
	s = 2
z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	t = r
	goto x
y:
	s = 1
	goto z
i:
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(b)>>4)))) = uint8(ad)
	goto a
p:
	if b&8191 != 0 {
		goto a
	}
	goto i
o:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	j = ah + i*12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ai&8 == ag {
		z = i
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = aj
A:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	al = base.I32_rem_u_s(b-z<<13, ak)
	if al == 0 {
		goto i
	}
	goto a
c:
	n = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	az = Fn3797(m, g)
	a = m.M
	n = az
	goto g
s:
	Q = 9221120237041090560
	goto t
}
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, o, c, f, T, p, U, q, V, h, r, s, W, X, t int32
	var u, Y, v, w, Z, aa, ab, x, ac, ad, i, ae, af, ag, j, ah int32
	var ai, y, aj, ak, al, am, d, z, A, B, an, ao, ap, C, D, aq int32
	var E, F, ar, as, at, au int32
	var av, e, aw, g float64
	var G, H, I, J, K, k, L, ax, ay, az, aA, aB, l, N, O, P int64
	var aC, n, aD, aE, Q, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(av)
	f = o + c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if T != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	I = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(I) {
		goto k
	}
	J = I
l:
	k = J
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	if c == 0 {
		goto a
	}
	X = 0
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	if t == X {
		goto a
	}
	u = int32(uint32(c) >> 4)
	if uint32(c) < uint32(t) {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	v = int32(uint32(c) >> 5)
	w = Y + v&134217472 + v&224
	ax = *(*int64)(unsafe.Add(a, uint32(w)))
	ay = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(u))%64))&(ay^-1) == 0 {
		goto n
	}
m:
	Z = *(*int32)(unsafe.Add(a, _consts[80]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c)>>9)))) = uint8(aa)
n:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ab+u))))
	if x == 32 {
		goto a
	}
	if x == 246 {
		goto a
	}
	ac = 32
	ad = *(*int32)(unsafe.Add(a, _consts[82]))
	i = int32(uint32(c) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+i))))
	switch ae + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	if am != 0 {
		goto q
	}
	aw = *(*float64)(unsafe.Add(a, _consts[84]))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	Fn3779(m, b+32, base.I32_trunc_sat_f64_u(aw), b+16)
	a = m.M
q:
	if p == 0 {
		goto e
	}
	d = p
r:
	z = o + d
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	B = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	N = l + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	O = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(O) {
		goto t
	}
	P = O
u:
	n = P
g:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(ao+d)+16)) = n
	if d == an {
		goto d
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	if C == ap {
		goto d
	}
	D = int32(uint32(d) >> 4)
	if uint32(d) < uint32(C) {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, _consts[81]))
	E = int32(uint32(d) >> 5)
	F = aq + E&134217472 + E&224
	aD = *(*int64)(unsafe.Add(a, uint32(F)))
	aE = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aD&(int64(1)<<(uint(base.I64_extend_i32_u(D))%64))&(aE^-1) == 0 {
		goto w
	}
v:
	ar = *(*int32)(unsafe.Add(a, _consts[80]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(d)>>9)))) = uint8(as)
w:
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+D))))
	switch au + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn3719(m, d, 248)
	a = m.M
d:
	Fn3677(m, d)
	a = m.M
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(B))) = Q
	if A != 0 {
		d = A
		goto r
	}
e:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 48
	return
b:
	k = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
j:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
y:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto f
k:
	J = 9221120237041090560
	goto l
h:
	U = 0
	q = Fn3674(m, U, 4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	h = q + V
	K = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(e, float64(0))
	if uint64(K) < 4294967296 {
		goto z
	}
	r = 2
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto y
z:
	r = 1
	goto A
i:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(c)>>4)))) = uint8(ac)
	goto a
p:
	if c&8191 != 0 {
		goto a
	}
	goto i
o:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	j = ag + i*12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ah&8 == af {
		y = i
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	y = ai
B:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ak = base.I32_rem_u_s(c-y<<13, aj)
	if ak == 0 {
		goto i
	}
	goto a
c:
	n = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
s:
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	aC = Fn3797(m, g)
	a = m.M
	n = aC
	goto g
t:
	P = 9221120237041090560
	goto u
}
func Fn1686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, u, p, v, w, N, x, h, O, i, j, y, e, z, A int32
	var f, q, P, r, s, Q, B, t, C, g, R, S, T, D, E, U int32
	var F, G, V int32
	var W, k, X, l, c, H, Y, n, o float64
	var Z, aa, ab, I, J, ac, ad, ae, af, d, K, ag, ah int64
	L = m.G0
	b = L - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = u + base.I32_trunc_sat_f64_u(W)
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v != -1 {
		t = v
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	w = b + 64
	k = float64(0)
	N = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*float64)(unsafe.Add(a, uint32(w)))
	h = x + base.I32_trunc_sat_f64_u(X)
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(x+(O-i)+-4)))
	if j < N {
		c = k
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < y {
		s = y
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(w)+8))
	e = base.I32_wrap_i64(ab)
	if 83 <= e {
		goto k
	}
	f = 1
c:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < q {
		goto l
	}
	if j < i {
		c = k
		goto a
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(l)
m:
	if r < 0 {
		c = k
		goto a
	}
	s = r
e:
	c = base.F64_convert_i32_u(s)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	B = base.I32_trunc_sat_f64_s(c)
n:
	t = B
j:
	H = float64(0)
	if t < 1 {
		o = H
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C|128 != 195 {
		goto o
	}
	g = 0
p:
	if C != 195 {
		goto q
	}
	I = 1
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R <= g {
		n = math.Float64frombits(uint64(0x7ff8000000000000))
		d = I
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p+4+g))))
	n = base.F64_convert_i32_u(S)
	d = I
h:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	D = Fn3801(m, b+16, b)
	a = m.M
	if D != 2 {
		F = D
		goto i
	}
	if base.I32_wrap_i64(d) == 2 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if d&4294967167 != 67 {
		goto b
	}
	E = base.I32_trunc_sat_f64_u(n)
	if E != 0 {
		goto r
	}
	o = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 128
	return
k:
	if !(85 <= uint32(e)) {
		f = 2
		goto c
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto c
	}
	if e == 90 {
		goto s
	}
	z = 8
t:
	if e == 89 {
		goto u
	}
	A = z
v:
	f = A
	goto c
s:
	z = 4
	goto t
u:
	A = 2
	goto v
f:
	P = Fn3683(m, l)
	a = m.M
	r = P
	goto m
l:
	if q*f+i <= j {
		s = q
		goto e
	}
	c = k
	goto a
g:
	Q = Fn3683(m, c)
	a = m.M
	B = Q
	goto n
o:
	Fn3694(m, 42, 6536)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	o = H
	goto d
q:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(g)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn1654(m, b+112, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		af = *(*int64)(unsafe.Add(a, uint32(b)+120))
		Y = *(*float64)(unsafe.Add(a, uint32(b)+112))
		n = Y
		d = af
		goto h
	}
w:
	return
b:
	G = g + 1
	if t != G {
		g = G
		goto p
	}
	goto x
i:
	if F == 0 {
		goto b
	}
	o = float64(1)
	goto d
r:
	U = *(*int32)(unsafe.Add(a, uint32(u+E)))
	F = base.B2i32(U == 0)
	goto i
}
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, aC, A, d, e, S, T, aD, U, V, B, n, aE, aF, aG int32
	var aH, f, W, X, C, D, o, p, q, aI, Y, aJ, Z, aK, aL, E int32
	var F, aa, G, H, ab, aM, ac, I, r, J, ad, aN, ae, s, aO, t int32
	var u, af, j, ag, ah, k, K, aP, L, N, aQ, ai, aj, l, ak, al int32
	var v, aR, am, an, O, ao, ap, P, aq, ar, as, Q, R, w, aS, aT int32
	var at, au, av, aw, ax, ay, x int32
	var aU, aV, aW, y, aX, z, b, az, g, aA, h, i float64
	var aY, aZ, a0 int64
	aB = m.G0
	c = aB - 16
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 195 {
		goto l
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(aU)
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(d+A)))
	S = e << 1
	T = S + 6
	if uint32(T) < 8193 {
		goto m
	}
	aD = Fn3696(m, T, 67)
	a = m.M
	f = aD
d:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto e
	}
	W = e & 3
	if uint32(e) < 4 {
		F = 0
		goto n
	}
	X = 0
	C = f
	D = A
o:
	o = d + C
	p = 4
	q = d + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(aI)
	Y = 6
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(o+Y))) = uint16(aJ)
	Z = 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q+Y))))
	*(*uint16)(unsafe.Add(a, uint32(o+Z))) = uint16(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(o+10))) = uint16(aL)
	E = X + p
	if e&-4 != E {
		X = E
		C = C + Z
		D = D + p
		goto o
	}
	if W == 0 {
		goto e
	}
	F = E
n:
	aa = 4
	G = F + A + d + aa
	H = f + F<<1 + d + aa
	ab = W
p:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aM)
	ac = ab + -1
	if ac != 0 {
		G = G + 1
		H = H + 2
		ab = ac
		goto p
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
l:
	aV = *(*float64)(unsafe.Add(a, uint32(l0)))
	I = base.I32_trunc_sat_f64_u(aV)
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(aW)
	ad = *(*int32)(unsafe.Add(a, uint32(r+J)))
	if ad != -1 {
		aj = ad
		goto q
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	y = float64(0)
	aN = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = *(*float64)(unsafe.Add(a, uint32(c)))
	s = ae + base.I32_trunc_sat_f64_u(aX)
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ae+(aO-t)+-4)))
	if u < aN {
		b = y
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < af {
		N = af
		goto f
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = base.I32_wrap_i64(a0)
	if 83 <= j {
		goto r
	}
	k = 1
b:
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < K {
		goto s
	}
	if u < t {
		b = y
		goto a
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto g
	}
	L = base.I32_trunc_sat_f64_s(z)
t:
	if L < 0 {
		b = y
		goto a
	}
	N = L
f:
	b = base.F64_convert_i32_u(N)
a:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ai = base.I32_trunc_sat_f64_s(b)
u:
	aj = ai
q:
	if uint32(I) < 2147483647 {
		goto v
	}
	l = 2147483647
w:
	az = base.F64_convert_i32_s(aj)
	g = base.F64_add(az, az)
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	v = base.I32_trunc_sat_f64_s(g)
x:
	aR = *(*int32)(unsafe.Add(a, uint32(r+I)))
	aA = base.F64_convert_i32_s(aR)
	h = base.F64_sub(base.F64_add(base.F64_add(aA, aA), base.F64_convert_i32_u(l)), base.F64_convert_i32_s(v))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	O = base.I32_trunc_sat_f64_s(h)
y:
	ao = -1
	ap = l2 << 1
	P = l + ap
	if O < P {
		x = ao
		goto c
	}
	aq = 2147483647
	if uint32(J) < uint32(aq) {
		goto z
	}
	ar = aq
A:
	as = 4
	Q = l + ap + r + as
	R = P
B:
	if v < 1 {
		au = P
		goto C
	}
	w = 0
D:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(Q+w))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ar+r+as+w))))
	if aS != aT {
		goto E
	}
	at = w + 2
	if at < v {
		w = at
		goto D
	}
	au = R
C:
	i = base.F64_mul(base.F64_convert_i32_s(au-l), float64(0.5))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_s(i)
c:
	m.G0 = c + 16
	return x
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+13)>>3))+uint32(_consts[62]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[8]))))
	B = U * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if !(uint32(aE) <= uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = n + V
		aF = *(*int32)(unsafe.Add(a, _consts[11]))
		aG = 67
		*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(n)>>4)))) = uint8(aG)
		f = n
		goto d
	}
	aH = Fn3696(m, V, 67)
	a = m.M
	f = aH
	goto d
r:
	if !(85 <= uint32(j)) {
		k = 2
		goto b
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto b
	}
	if j == 90 {
		goto F
	}
	ag = 8
G:
	if j == 89 {
		goto H
	}
	ah = ag
I:
	k = ah
	goto b
F:
	ag = 4
	goto G
H:
	ah = 2
	goto I
g:
	aP = Fn3683(m, z)
	a = m.M
	L = aP
	goto t
s:
	if K*k+t <= u {
		N = K
		goto f
	}
	b = y
	goto a
h:
	aQ = Fn3683(m, b)
	a = m.M
	ai = aQ
	goto u
v:
	l = I
	goto w
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto J
	}
	ak = 2147483647
K:
	if base.F64_ne(g, g) != 0 {
		goto L
	}
	al = ak
M:
	v = al
	goto x
J:
	ak = -2147483648
	goto K
L:
	al = 0
	goto M
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto N
	}
	am = 2147483647
O:
	if base.F64_ne(h, h) != 0 {
		goto P
	}
	an = am
Q:
	O = an
	goto y
N:
	am = -2147483648
	goto O
P:
	an = 0
	goto Q
z:
	ar = J
	goto A
R:
	x = ao
	goto c
E:
	ax = 2
	ay = R + ax
	if ay <= O {
		Q = Q + ax
		R = ay
		goto B
	}
	goto R
k:
	if base.F64_lt(i, float64(0)) != 0 {
		goto S
	}
	av = 2147483647
T:
	if base.F64_ne(i, i) != 0 {
		goto U
	}
	aw = av
V:
	x = aw
	goto c
S:
	av = -2147483648
	goto T
U:
	aw = 0
	goto V
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, B, X, Y, Z, aa, o, d, e, C, D, ab, E, F, p int32
	var i, ac, ad, ae, af, f, G, H, q, r, j, k, l, ag, I, ah int32
	var J, ai, aj, s, t, K, u, v, L, ak, N, w, O, al, am, an int32
	var ao, P, Q, R, x, n, ap, aq, ar, y, S, as int32
	var at, au, av, aw, ax, g, h, T, U, c, z float64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, V, A int64
	W = m.G0
	b = W - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch B {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto i
	default:
	}
	if B == 67 {
		goto d
	}
c:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay&4294967167 != 67 {
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
k:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aE
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa != 195 {
		goto d
	}
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(au)
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(d+o)))
	C = e << 1
	D = C + 6
	if uint32(D) < 8193 {
		goto l
	}
	ab = Fn3696(m, D, 67)
	a = m.M
	f = ab
e:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto f
	}
	G = e & 3
	if uint32(e) < 4 {
		t = 0
		goto m
	}
	H = 0
	q = f
	r = o
n:
	j = d + q
	k = 4
	l = d + r
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(ag)
	I = 6
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+I))) = uint16(ah)
	J = 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+I))))
	*(*uint16)(unsafe.Add(a, uint32(j+J))) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(aj)
	s = H + k
	if e&-4 != s {
		H = s
		q = q + J
		r = r + k
		goto n
	}
	if G == 0 {
		goto f
	}
	t = s
m:
	K = 4
	u = t + o + d + K
	v = f + t<<1 + d + K
	L = G
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ak)
	N = L + -1
	if N != 0 {
		u = u + 1
		v = v + 2
		L = N
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
d:
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = base.I32_trunc_sat_f64_u(av)
	al = *(*int32)(unsafe.Add(a, uint32(w+O)))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 1 {
		goto p
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = aw
q:
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		c = h
		goto b
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	c = g
b:
	V = 195
	if base.F64_lt(c, float64(0)) != 0 {
		z = h
		A = V
		goto g
	}
	if base.F64_ge(c, base.F64_convert_i32_s(al)) != 0 {
		z = h
		A = V
		goto g
	}
	ao = 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	Q = 67
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(ao)%32))+uint32(_consts[8]))))
	x = P * 12
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	ap = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(ap) <= uint32(n) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = n + R
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(n)>>4)))) = uint8(Q)
	y = n
t:
	S = w + y
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(O))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(as)
	z = base.F64_convert_i32_u(y)
	A = 67
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 48
	return
i:
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(at) != 0 {
		goto c
	}
	Fn3694(m, 42, 52568)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3694(m, 42, 52568)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	Fn1506(m, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+13)>>3))+uint32(_consts[62]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[8]))))
	p = E * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if !(uint32(ac) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = i + F
		ad = *(*int32)(unsafe.Add(a, _consts[11]))
		ae = 67
		*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(i)>>4)))) = uint8(ae)
		f = i
		goto e
	}
	af = Fn3696(m, F, 67)
	a = m.M
	f = af
	goto e
p:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn1514(m, b+32, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+32))
	g = ax
	goto q
r:
	T = float64(0)
	U = base.F64_trunc(g)
	if base.F64_eq(U, T) != 0 {
		c = T
		goto b
	}
	c = U
	goto b
s:
	ar = Fn3696(m, R, Q)
	a = m.M
	y = ar
	goto t
}
func Fn1708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, g, d, h, e, f, r, s, t, i, u, v, j int32
	var w, x, c, k, l, n, y, o, z, A, B, C, D, E, F, G int64
	var H int64
	var I float64
	p = 0
	q = m.G0
	b = q - 112
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = g + base.I32_trunc_sat_f64_u(I)
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h < 1 {
		goto d
	}
	e = p
	f = g
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(r) <= uint32(e) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= uint32(e) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+t)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
b:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	if o&4294967167 == 67 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn1506(m, b+80, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if B&4294967167 == 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn1506(m, b+96, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1709(m, l0, b+16, b)
	a = m.M
	j = e + 1
	if h != j {
		e = j
		f = f + 8
		goto e
	}
d:
	m.G0 = b + 112
	return
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	goto b
f:
	if c&4398046511104 != 0 {
		i = b + 96
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
}
func Fn1723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, Y, i, j, s, b, k, t, Z, u, d, v, w, x, y, z int32
	var A, B, aa, C, D, l, E, F, G, H, I, n, ab, e, f, J int32
	var g, c, K, o, p, L, N, O, ac, P, Q, R, S, T, U, V int32
	var W, h, X, q int32
	var ad, ae float64
	_, _ = Y, ab
	r = l1 + l0
	if l1 < 2 {
		goto d
	}
	Y = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = *(*float64)(unsafe.Add(a, _consts[86]))
	j = base.I32_trunc_sat_f64_u(ad)
	s = i + j
	b = l0 + 1
e:
	k = b << 3
	t = s + k
	Z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if b <= l0 {
		l = k
		goto a
	}
	d = k
	v = b + -1
f:
	w = s + d
	x = *(*int32)(unsafe.Add(a, uint32(w+-8)))
	if x <= u {
		l = d
		goto a
	}
	y = j + d
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto g
	}
	A = z
h:
	B = i + A
	aa = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	C = d + -8
	D = v + -1
	if l0 <= D {
		d = C
		v = D
		goto f
	}
	l = C
a:
	E = l + j
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto i
	}
	G = F
j:
	H = i + G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	I = b + 1
	if I < b {
		goto k
	}
	n = I
l:
	if n < r {
		b = n
		goto e
	}
d:
	if l1 < 1 {
		q = l0
		goto m
	}
	ab = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*float64)(unsafe.Add(a, _consts[86]))
	f = base.I32_trunc_sat_f64_u(ae)
	J = e + f
	g = e + (f + l0<<3)
	c = l0
	K = l0
n:
	o = c << 3
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if c <= l0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(J+o+-4)))
	if N+1 < L {
		goto b
	}
	if p <= N {
		h = c
		goto c
	}
	O = o + -8
	ac = *(*int32)(unsafe.Add(a, uint32(J+O)))
	P = O + f
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto o
	}
	R = Q
p:
	S = e + R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(S))) = ac
	h = c
c:
	X = K + 1
	if X < r {
		g = g + 8
		c = h
		K = X
		goto n
	}
	q = h
m:
	*(*int32)(unsafe.Add(a, _consts[87])) = q
	return q - l0
g:
	A = y
	goto h
i:
	G = E
	goto j
k:
	n = 2147483647
	goto l
b:
	T = o + f
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto q
	}
	V = U
r:
	W = e + V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	h = c + 1
	goto c
o:
	R = P
	goto p
q:
	V = T
	goto r
}
func Fn1772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, E, d, F, G, h, o, H, p, f, I, J, q, K, r int32
	var L, i, s, j, t, u, v, N, w, x, g, k, O, l, P, Q int32
	var R, S, T, y, z, b int32
	var A, U, n, B, C float64
	var e int64
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	if E != 0 {
		C = float64(0)
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(A))+12))
	b = G
a:
	if b != 0 {
		goto f
	}
	B = float64(1)
g:
	C = B
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = c + 16
	return
e:
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	if o == h {
		b = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&28)+uint32(_consts[90])))
	if int32(uint32(H)>>(uint(d)%32))&1 == 0 {
		b = h
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(f+o)))
	if I == p {
		b = p
		goto a
	}
	J = 0
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	if q != 0 {
		r = q
		goto h
	}
	Fn1918(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	r = K
h:
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	i = base.I32_trunc_sat_f64_u(A)
	s = 2147483647
	if uint32(i) < uint32(s) {
		goto i
	}
	j = s
j:
	t = (int32(uint32(j)>>16) ^ j) * 2146121005
	u = (L + -1) & (int32(uint32(t)>>15) ^ d ^ t)
	v = *(*int32)(unsafe.Add(a, uint32(f+r+u<<2)))
	if v == 0 {
		b = J
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[89]))
	w = v
	x = u
	g = N
k:
	k = f + g + w<<4
	e = *(*int64)(unsafe.Add(a, uint32(k+-8)))
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	n = base.F64_reinterpret_i64(e)
	l = g
b:
	if base.I32_trunc_sat_f64_u(n) != i {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if d != P {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	b = Q
	goto a
i:
	j = i
	goto j
m:
	b = R
	goto a
l:
	if e&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		O = *(*int32)(unsafe.Add(a, _consts[89]))
		U = *(*float64)(unsafe.Add(a, uint32(c)))
		n = U
		l = O
		goto b
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = g
	goto b
c:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[91]))
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	y = (T + -1) & (x + 1)
	z = *(*int32)(unsafe.Add(a, uint32(f+S+y<<2)))
	if z != 0 {
		w = z
		x = y
		g = l
		goto k
	}
	goto m
f:
	B = float64(0)
	goto g
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, i, j, d, k, B, l, C, D, E, n, o, F, G, p int32
	var e, f, c, q, H, I, r, J, s, K, t, u, v, L, N, w int32
	var x, g, y, z, O, h, P, Q, R, S, T int32
	var U float64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	_, _, _, _, _ = E, G, H, Q, S
	A = m.G0
	b = A - 96
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		v = j
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(U) == k) == k {
		goto h
	}
d:
	Fn3694(m, 42, 51512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = T + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = R + -1
	goto b
a:
	N = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
c:
	if v != 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn1771(m, b+80, b+24, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l < 6 {
		goto n
	}
	if l&-129 != 67 {
		goto o
	}
n:
	Fn3694(m, 42, 51544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
o:
	if d != 33 {
		goto p
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn1788(m, l0, b+56, b+40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
p:
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[93])) = o
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	if n < F {
		s = o
		goto e
	}
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	e = *(*int32)(unsafe.Add(a, _consts[94]))
	if p <= e {
		q = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < p {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	q = c
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[95]))
	r = Fn1423(m, I, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[95])) = r
	if r != 0 {
		goto u
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[95]))
	t = K + s*164 + -164
	u = b + 76
	if u == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto c
u:
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	s = J
	goto e
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = int32(ad)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 76
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O == y {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn21(m, g, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = x
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = z
	goto x
}
func Fn1816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, t, u, e, f, g, v, w, h, i, x, y, j, k, z, A int64
	var l, n int64
	var B, b, o, p, q, c, C, D, E, F, G, H int32
	var I, r, s float64
	d = 0
	B = m.G0
	b = B - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = base.I32_trunc_sat_f64_u(I)
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	c = Fn1676(m, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == -1 {
		goto d
	}
	if c < q {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
a:
	m.G0 = b + 192
	return
d:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 195 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	G = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(s))))
	if G != 6 {
		goto c
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	l = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	H = Fn3787(m, b+16, b)
	a = m.M
	if H == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(q)
	goto a
b:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(p)
	r = base.F64_convert_i32_s(c)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 195 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn1679(m, l0, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	h = 67
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn1679(m, l0, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto a
}
func Fn1855(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[96]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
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
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4679908515907633152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn1811(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1823(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1786(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4678516534186868736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1811(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[96]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn3696(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1857(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[99]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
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
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4679914563221585920
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn1811(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1823(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1786(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4678519832721752064
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1811(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[99]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn3696(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1858(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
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
	*(*int32)(unsafe.Add(a, _consts[100])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4679915662733213696
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn1811(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1823(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1786(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4678522031745007616
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1811(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[100]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn3696(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1859(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[101]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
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
	*(*int32)(unsafe.Add(a, _consts[101])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4679916762244841472
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn1811(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1823(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1786(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4678524230768263168
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1811(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn3696(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, e, p, q, r, s, t, f, u, v, w, x, y, g, c int32
	var z, A, B, C, h, i, d, j, D, E, k int32
	var l, F, G, H, I, J, n, K, L, N, O, P, Q, R int64
	var S, T, U float64
	_ = A
	o = m.G0
	b = o - 96
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	e = base.I32_wrap_i64(l)
	if e == 7 {
		goto c
	}
	if e != 33 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn1869(m, b+80, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(S, float64(0)) != 0 {
		goto b
	}
	Fn3694(m, 42, 72984)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	if base.I32_wrap_i64(n) == 7 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn1767(m, b+64, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x != 7 {
		goto d
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn1533(m, b+80, b)
	a = m.M
	y = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+64))
	c = g + base.I32_trunc_sat_f64_u(U)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&16 == y {
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = B + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	h = C * 20
	if h < 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i
h:
	j = g + 16 + d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = D & 29
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
	k = d + 20
	if k < h+i {
		d = k
		goto h
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 96
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = t + base.I32_trunc_sat_f64_u(T)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(v)
	goto b
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn1767(m, b+64, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s != 7 {
		goto b
	}
	goto c
a:
	return
}
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, i, j, h, f, u, v, w, x, d, y, k, g, l, n int32
	var z, A, o, B, C int32
	var p, D, E, e, c, q, F, r, G, s, H int64
	var I float64
	t = m.G0
	b = t - 272
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	i = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[8]))))
	h = i * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(u) <= uint32(f) {
		x = Fn3696(m, j, 72)
		a = m.M
		d = x
	} else {
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = f + j
		v = *(*int32)(unsafe.Add(a, _consts[11]))
		w = 72
		*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(f)>>4)))) = uint8(w)
		d = f
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	g = k + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
	l = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, k+l, int32(0), int32(64))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn3771(m, d, 0, b+128)
	a = m.M
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	n = 1
	Fn3771(m, d, n, b+112)
	a = m.M
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn3771(m, d, 2, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn3771(m, d, 3, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	Fn3771(m, d, 4, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	Fn3771(m, d, 5, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn3771(m, d, 6, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) < uint32(z+-11) {
	} else {
		A = *(*int32)(unsafe.Add(a, _consts[2]))
		I = *(*float64)(unsafe.Add(a, uint32(l1)))
		o = A + base.I32_trunc_sat_f64_u(I)
		B = *(*int32)(unsafe.Add(a, uint32(o)+20))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(B)
		r = 1
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
		G = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
		Fn3771(m, d, 1, b+16)
		a = m.M
		C = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(C)
		s = 72
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
		H = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b))) = H
		Fn3771(m, d, 7, b)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 272
	return
}
func Fn1918(m *base.Module, l0 int32) {
	a := m.M
	var ap, aq, L, h, b, ar, as, i, j, at, c, k, au, av, aw, u int32
	var ax, p, v, d, ay, az, aA, aB, aC, w, aD, aE, aF, aG, N, q int32
	var x, e, aH, aI, aJ, aK, aL, f, l, aM, aN, aO, y, aP, r, z int32
	var g, aQ, aR, aS, aT, aU, A, aV, aW, aX, aY, n, aZ, a0, a1, O int32
	var B, a2, P, Q, R, C, S, a3, a4, a5, a6, T, U, V, a7, D int32
	var a8, a9, W, E, ba, bb, X, Y, F, Z, G, aa, ab, s, ac, ad int64
	var ae, bc, bd, be, af, H, bf, bg, ag, ah, I, ai, J, aj, ak, t int64
	var al, am, an, bh, o, ao int64
	var bi, K float64
	_, _, _, _, _, _, _, _, _ = ap, av, aD, aG, aN, aV, aY, a0, a4
	ap = 0
	aq = m.G0
	L = 16
	h = aq - L
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
	as = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	i = L
g:
	if i*3 < as<<3+8 {
		i = i << 1
		goto g
	}
	j = i << 2
	if uint32(j) < 8193 {
		goto h
	}
	at = m.G0
	c = at - 32
	m.G0 = c
	k = j
d:
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	if au != 0 {
		goto i
	}
	Fn3698(m)
	a = m.M
	goto d
a:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = n
	if j == aZ {
		goto j
	}
	base.MemoryFill(m, b+n, int32(0), j)
j:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = i
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	O = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	if O < 1 {
		goto k
	}
	B = 0
l:
	a2 = *(*int32)(unsafe.Add(a, _consts[89]))
	P = b + a2 + B<<4 + 8
	o = *(*int64)(unsafe.Add(a, uint32(P)))
	if 18444492273895866367 < uint64(o) {
		goto m
	}
	K = base.F64_reinterpret_i64(o)
e:
	Q = base.I32_trunc_sat_f64_u(K)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto n
	}
	C = R
o:
	S = (int32(uint32(C)>>16) ^ C) * 2146121005
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[91]))
	a6 = *(*int32)(unsafe.Add(a, _consts[92]))
	T = int32(uint32(S)>>15) ^ a3 ^ S
p:
	U = T & (a6 + -1)
	V = b + a5 + U<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a7 != 0 {
		T = U + 1
		goto p
	}
	D = B + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = D
	if D != O {
		B = D
		goto l
	}
k:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = h + 16
	return
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>3))+uint32(_consts[62]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[8]))))
	x = N * 12
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aH) <= uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = e + q
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = 254
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(e)>>4)))) = uint8(aK)
	if q == aI {
		n = e
		goto a
	}
	base.MemoryFill(m, b+e, int32(0), q)
	n = e
	goto a
r:
	n = w
	goto a
s:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	bc = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	aG = Fn3668(m, aF, 33562026, c)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = d + p
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(d)>>4)))) = uint8(aA)
	if p == 0 {
		w = d
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aC+d, aB, p)
	w = d
	goto b
i:
	av = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[66]))
	a9 = *(*int64)(unsafe.Add(a, _consts[67]))
	W = a8 + a9
	E = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	ba = *(*int64)(unsafe.Add(a, _consts[69]))
	if ba < 51 {
		G = E
		goto u
	}
	bb = *(*int64)(unsafe.Add(a, _consts[70]))
	X = bb << 1
	Y = 134217728
	if X < Y {
		goto v
	}
	F = Y
w:
	if E < F {
		goto x
	}
	Z = E
y:
	G = Z
u:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ab) < uint64(aa) {
		goto z
	}
	s = 0
A:
	ac = 1048576
	if uint64(ac) < uint64(s) {
		goto B
	}
	ad = ac
C:
	if uint64(s) < uint64(G) {
		goto D
	}
	ae = G
E:
	if W < ae {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, W)
	a = m.M
F:
	if uint32(k) < 8193 {
		goto G
	}
	aw = Fn3718(m, k, 0)
	a = m.M
	w = aw
	goto b
v:
	F = X
	goto w
x:
	Z = F
	goto y
z:
	s = int64(uint64(aa-ab) >> 2)
	goto A
B:
	ad = s
	goto C
D:
	ae = ad
	goto E
G:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[62]))))
	ax = Fn3716(m, u)
	a = m.M
	if ax == 0 {
		goto s
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[8]))))
	v = u * 12
	d = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(ay) <= uint32(d) {
		k = p
		goto d
	}
	goto t
q:
	aL = m.G0
	f = aL - 32
	m.G0 = f
	l = q
f:
	aM = *(*int32)(unsafe.Add(a, _consts[60]))
	if aM != 0 {
		goto H
	}
	Fn3698(m)
	a = m.M
	goto f
I:
	n = A
	goto a
J:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	bh = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[65]))
	aY = Fn3668(m, aX, 33562026, f)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = g + r
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = -2
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(g)>>4)))) = uint8(aS)
	if r == 0 {
		A = g
		goto c
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aU+g, aT, r)
	A = g
	goto c
H:
	aN = 0
	bd = *(*int64)(unsafe.Add(a, _consts[66]))
	be = *(*int64)(unsafe.Add(a, _consts[67]))
	af = bd + be
	H = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bf = *(*int64)(unsafe.Add(a, _consts[69]))
	if bf < 51 {
		J = H
		goto L
	}
	bg = *(*int64)(unsafe.Add(a, _consts[70]))
	ag = bg << 1
	ah = 134217728
	if ag < ah {
		goto M
	}
	I = ah
N:
	if H < I {
		goto O
	}
	ai = H
P:
	J = ai
L:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ak) < uint64(aj) {
		goto Q
	}
	t = 0
R:
	al = 1048576
	if uint64(al) < uint64(t) {
		goto S
	}
	am = al
T:
	if uint64(t) < uint64(J) {
		goto U
	}
	an = J
V:
	if af < an {
		goto W
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, af)
	a = m.M
W:
	if uint32(l) < 8193 {
		goto X
	}
	aO = Fn3718(m, l, 0)
	a = m.M
	A = aO
	goto c
M:
	I = ag
	goto N
O:
	ai = I
	goto P
Q:
	t = int64(uint64(aj-ak) >> 2)
	goto R
S:
	am = t
	goto T
U:
	an = am
	goto V
X:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[62]))))
	aP = Fn3716(m, y)
	a = m.M
	if aP == 0 {
		goto J
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[8]))))
	z = y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aQ) <= uint32(g) {
		l = r
		goto f
	}
	goto K
m:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		bi = *(*float64)(unsafe.Add(a, uint32(h)))
		K = bi
		goto e
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
n:
	C = Q
	goto o
}
func Fn1927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, b, B, C, l, D, E, e, F, n, G, o, H, g, p int32
	var h, q, r, s, I, t, u, f, i, J, j, K, L, N, O, v int32
	var w, x, y int32
	var P, Q, d int64
	var z, R, k float64
	_ = L
	A = m.G0
	c = A - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 7 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
b:
	m.G0 = c + 16
	return
d:
	if !(5 < b) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if b != 72 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	x = B + base.I32_trunc_sat_f64_u(z) + 12
f:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(y)
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	C = 0
	l = *(*int32)(unsafe.Add(a, _consts[89]))
	if l == C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&28)+uint32(_consts[90])))
	if int32(uint32(D)>>(uint(b)%32))&1 == 0 {
		goto a
	}
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(e+l)))
	if F == E {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	if n != 0 {
		o = n
		goto g
	}
	Fn1918(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[91]))
	o = G
g:
	H = *(*int32)(unsafe.Add(a, _consts[92]))
	g = base.I32_trunc_sat_f64_u(z)
	p = 2147483647
	if uint32(g) < uint32(p) {
		goto h
	}
	h = p
i:
	q = (int32(uint32(h)>>16) ^ h) * 2146121005
	r = (H + -1) & (int32(uint32(q)>>15) ^ b ^ q)
	s = *(*int32)(unsafe.Add(a, uint32(e+o+r<<2)))
	if s == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	t = s
	u = r
	f = I
j:
	i = e + f + t<<4
	d = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	if 18444492273895866367 < uint64(d) {
		goto k
	}
	k = base.F64_reinterpret_i64(d)
	j = f
c:
	if base.I32_trunc_sat_f64_u(k) != g {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if b == K {
		x = i
		goto f
	}
l:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[91]))
	O = *(*int32)(unsafe.Add(a, _consts[92]))
	v = (O + -1) & (u + 1)
	w = *(*int32)(unsafe.Add(a, uint32(e+N+v<<2)))
	if w != 0 {
		t = w
		u = v
		f = j
		goto j
	}
	goto a
h:
	h = g
	goto i
k:
	if d&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		J = *(*int32)(unsafe.Add(a, _consts[89]))
		R = *(*float64)(unsafe.Add(a, uint32(c)))
		k = R
		j = J
		goto c
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	j = f
	goto c
}
func Fn2060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, d, S, bg, w, x, T, e, y, U, bh, V, i, W, X, Y int32
	var Z, aa, ab, ac, bi, ad, ae, z, af, ag, ah, ai, aj, A, bj, o int32
	var p, ak, q, f, al, B, C, am, an, ao, bk, ap, aq, ar, as, at int32
	var au, av, aw, r, ax, D, ay, az, bl, s, aA, bm, t, E, F, aB int32
	var aC, aD, bn, bo, aE, G, bp, aF, b, bq, aG, u, H, g, br, bs int32
	var bt, bu, bv, bw, bx, j, aH, I, by, bz, aI, aJ, bA, bB, bC, aK int32
	var aL, aM, aN, aO, bD, bE, aP, J, aQ, K, aR, aS, bF, bG, aT, L int32
	var bH, aU, c, bI, aV, v, N, h, bJ, bK, bL, bM, bN, bO, bP, k int32
	var aW, O, bQ, bR, aX, aY, bS, bT, bU, aZ, a0, a1, a2, a3, bV, bW int32
	var a4, a5, a6, P, a7, a8, a9 int32
	var bX, bY, bZ, Q, l, ba, bb, R, n, bc, b0 float64
	var bd, be int64
	_, _, _, _, _, _, _, _, _, _ = bg, bj, bn, bA, bB, bD, bF, bS, bT, bV
	bf = m.G0
	d = bf - 16
	m.G0 = d
	S = l1 + l0
	if l1 < 2 {
		goto k
	}
	bg = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = *(*float64)(unsafe.Add(a, _consts[86]))
	x = base.I32_trunc_sat_f64_u(bX)
	T = w + x
	e = l0 + 1
l:
	y = e << 3
	U = T + y
	bh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if e <= l0 {
		z = y
		goto c
	}
	i = y
	W = e + -1
m:
	X = T + i
	Y = *(*int32)(unsafe.Add(a, uint32(X+-8)))
	if Y <= V {
		z = i
		goto c
	}
	Z = x + i
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto n
	}
	ab = aa
o:
	ac = w + ab
	bi = *(*int32)(unsafe.Add(a, uint32(X+-4)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	ad = i + -8
	ae = W + -1
	if l0 <= ae {
		i = ad
		W = ae
		goto m
	}
	z = ad
c:
	af = z + x
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto p
	}
	ah = ag
q:
	ai = w + ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ai))) = V
	aj = e + 1
	if aj < e {
		goto r
	}
	A = aj
s:
	if A < S {
		e = A
		goto l
	}
k:
	if l1 < 1 {
		D = l0
		goto t
	}
	bj = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	bY = *(*float64)(unsafe.Add(a, _consts[86]))
	p = base.I32_trunc_sat_f64_u(bY)
	ak = o + p
	q = o + (p + l0<<3)
	f = l0
	al = l0
u:
	B = f << 3
	C = *(*int32)(unsafe.Add(a, uint32(q+4)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if f <= l0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(ak+B+-4)))
	if an+1 < am {
		goto d
	}
	if C <= an {
		r = f
		goto e
	}
	ao = B + -8
	bk = *(*int32)(unsafe.Add(a, uint32(ak+ao)))
	ap = ao + p
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto v
	}
	ar = aq
w:
	as = o + ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	r = f
e:
	ax = al + 1
	if ax < S {
		q = q + 8
		f = r
		al = ax
		goto u
	}
	D = r
t:
	*(*int32)(unsafe.Add(a, _consts[87])) = D
	ay = D - l0
	az = ay + l0
	bl = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, _consts[87]))
	if ay < 1 {
		aS = bl
		goto f
	}
	bm = 0
	bZ = *(*float64)(unsafe.Add(a, _consts[86]))
	t = s + l0<<3
	E = bm
	F = l0 + 1
	Q = bZ
	aB = aA
x:
	aC = base.I32_trunc_sat_f64_u(Q)
	aD = *(*int32)(unsafe.Add(a, uint32(t+aC)))
	if aD <= E {
		R = Q
		J = aB
		aQ = aC
		goto y
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[87]))
	aE = (bo + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	if aE <= G {
		goto z
	}
	if G != 0 {
		goto A
	}
	l = float64(4096)
B:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	aF = base.I32_trunc_sat_f64_s(l)
C:
	b = aF
D:
	if b < aE {
		b = b << 1
		goto D
	}
	if uint32(b) < 8193 {
		goto E
	}
	bq = Fn3696(m, b, 0)
	a = m.M
	j = bq
a:
	aH = 2147483647
	if uint32(j) < uint32(aH) {
		goto F
	}
	I = aH
G:
	ba = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(ba, float64(0)) != 0 {
		goto h
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[87]))
	aI = bz << 3
	if aI == by {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, aJ+I, aJ+base.I32_trunc_sat_f64_u(ba), aI)
h:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	bA = 0
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[104])) = b
z:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[87]))
	bb = *(*float64)(unsafe.Add(a, _consts[86]))
	aK = base.I32_trunc_sat_f64_u(bb)
	aL = bC<<3 + aK
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto H
	}
	aN = aM
I:
	aO = s + aN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[87]))
	aP = bE + 1
	*(*int32)(unsafe.Add(a, _consts[87])) = aP
	R = bb
	J = aP
	aQ = aK
y:
	K = *(*int32)(unsafe.Add(a, uint32(t+aQ+4)))
	aR = K + 1
	if 1114110 < K {
		goto J
	}
	if F < az {
		t = t + 8
		E = aR
		F = F + 1
		Q = R
		aB = J
		goto x
	}
J:
	if K < 1114111 {
		aS = aR
		goto f
	}
	a5 = base.I32_trunc_sat_f64_u(R)
	a6 = J
K:
	P = a6 - aA
	a7 = P << 3
	if a7 == 0 {
		goto L
	}
	a8 = s + a5
	a9 = 3
	base.MemoryCopy(m, a8+l0<<(uint(a9)%32), a8+az<<(uint(a9)%32), a7)
L:
	*(*int32)(unsafe.Add(a, _consts[87])) = P + l0
	m.G0 = d + 16
	return P
n:
	ab = Z
	goto o
p:
	ah = af
	goto q
r:
	A = 2147483647
	goto s
d:
	at = B + p
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto M
	}
	av = au
N:
	aw = o + av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aw))) = am
	r = f + 1
	goto e
v:
	ar = ap
	goto w
M:
	av = at
	goto N
f:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[87]))
	aT = (bG + 1) << 3
	L = *(*int32)(unsafe.Add(a, _consts[104]))
	if aT <= L {
		goto O
	}
	if L != 0 {
		goto P
	}
	n = float64(4096)
Q:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aU = base.I32_trunc_sat_f64_s(n)
R:
	c = aU
S:
	if c < aT {
		c = c << 1
		goto S
	}
	if uint32(c) < 8193 {
		goto T
	}
	bI = Fn3696(m, c, 0)
	a = m.M
	k = bI
b:
	aW = 2147483647
	if uint32(k) < uint32(aW) {
		goto U
	}
	O = aW
V:
	bc = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto j
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[87]))
	aX = bR << 3
	if aX == bQ {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, aY+O, aY+base.I32_trunc_sat_f64_u(bc), aX)
j:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	bS = 0
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(O)
	*(*int32)(unsafe.Add(a, _consts[104])) = c
O:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[87]))
	b0 = *(*float64)(unsafe.Add(a, _consts[86]))
	aZ = base.I32_trunc_sat_f64_u(b0)
	a0 = bU<<3 + aZ
	a1 = 2147483647
	if uint32(a0) < uint32(a1) {
		goto W
	}
	a2 = a1
X:
	a3 = s + a2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(a3))) = aS
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[87]))
	a4 = bW + 1
	*(*int32)(unsafe.Add(a, _consts[87])) = a4
	a5 = aZ
	a6 = a4
	goto K
g:
	bp = Fn3683(m, l)
	a = m.M
	aF = bp
	goto C
A:
	l = base.F64_convert_i32_s(G)
	goto B
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[62]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[8]))))
	H = aG * 12
	g = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	br = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	if uint32(br) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9]))) = g + u
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[11]))
	bu = 254
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(g)>>4)))) = uint8(bu)
	if u == bs {
		j = g
		goto a
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, bw+g, bv, u)
	j = g
	goto a
Y:
	bx = Fn3696(m, u, 0)
	a = m.M
	j = bx
	goto a
F:
	I = j
	goto G
H:
	aN = aL
	goto I
i:
	bH = Fn3683(m, n)
	a = m.M
	aU = bH
	goto R
P:
	n = base.F64_convert_i32_s(L)
	goto Q
T:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[62]))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[8]))))
	N = aV * 12
	h = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if uint32(bJ) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9]))) = h + v
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
	bM = 254
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(h)>>4)))) = uint8(bM)
	if v == bK {
		k = h
		goto b
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, bO+h, bN, v)
	k = h
	goto b
Z:
	bP = Fn3696(m, v, 0)
	a = m.M
	k = bP
	goto b
U:
	O = k
	goto V
W:
	a2 = a0
	goto X
}
func Fn2069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, e, f, i, q, r, s, t, u, v, w int32
	var x, g, y, j, k, z, c, h, l, d float64
	var A, n, B, C, o, D, E, F, G int64
	p = m.G0
	b = p - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto b
	}
	if e < 6 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(x) == 0) != 0 {
		goto b
	}
	g = float64(0)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f&-129 == 67 {
		d = g
		goto c
	}
	if f < 6 {
		d = g
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(y) == 0) != 0 {
		d = g
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	i = base.I32_wrap_i64(n)
	if i == 7 {
		goto e
	}
	if i != 33 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn1817(m, b+64, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(o+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+64))
	k = float64(0)
	c = base.F64_convert_i32_u(base.F64_gt(j, k) | base.F64_lt(j, k) ^ 1)
a:
	h = float64(0)
	if base.F64_gt(c, h)|base.F64_lt(c, h) != 0 {
		goto h
	}
	l = float64(1)
i:
	d = l
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 80
	return
b:
	Fn3694(m, 42, 51352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*float64)(unsafe.Add(a, uint32(b)+48))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(z))+4)))
	c = base.F64_convert_i32_u(v & 1)
	goto a
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn1767(m, b+48, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t != 7 {
		c = float64(0)
		goto a
	}
	goto e
d:
	return
g:
	if base.B2i32(o == 0) != 0 {
		c = base.F64_convert_i32_u(int32(1))
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	r = Fn3680(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(r == 0))
	goto a
h:
	l = h
	goto i
}
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, k, l, H, n, o, p, f, d, I, J, K, c, q int32
	var L, r, s, N, t, O, u, e, P, g, Q, h, R, S, T, v int32
	var i, w, U, V, j, x, W, X, Y int32
	var y, z, Z, A, aa, ab, B, C, ac, ad, ae, af, ag, ah int64
	var ai, D, E, aj, ak float64
	_, _ = O, R
	F = m.G0
	b = F - 128
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = base.I32_wrap_i64(y)
	if k&-129 == 67 {
		goto c
	}
	if k < 5 {
		goto c
	}
	z = y & 4294967295
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = base.I32_trunc_sat_f64_u(ai)
	if base.B2i32(z == 7)&base.B2i32(l == 0) != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	o = 28
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	f = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if uint32(I) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = d + p
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(d)>>4)))) = uint8(o)
	c = d
g:
	q = H + c
	L = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(q))) = z<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = r + c
	N = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = *(*int32)(unsafe.Add(a, _consts[107]))
	if N == t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	O = 0
	u = *(*int32)(unsafe.Add(a, _consts[108]))
	e = *(*int32)(unsafe.Add(a, _consts[109]))
	P = *(*int32)(unsafe.Add(a, _consts[110]))
	if e != P {
		v = r
		i = e
		w = u
		goto i
	}
	if e != 0 {
		goto j
	}
	g = 64
k:
	*(*int32)(unsafe.Add(a, _consts[110])) = g
	Q = 0
	h = Fn1423(m, u, g<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[108])) = h
	if h == Q {
		goto l
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	v = T
	i = S
	w = h
i:
	*(*int32)(unsafe.Add(a, _consts[109])) = i + 1
	Z = *(*int64)(unsafe.Add(a, uint32(v+c)))
	*(*int64)(unsafe.Add(a, uint32(w+i<<3))) = Z
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 28
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(A+-1) {
		goto m
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto d
	}
a:
	m.G0 = b + 128
	return
c:
	Fn3694(m, 42, 53176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3694(m, 42, 53136)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = Fn3696(m, p, o)
	a = m.M
	c = K
	goto g
l:
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = e << 1
	goto k
d:
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) == 73864 {
		goto a
	}
	B = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1777(m, b+112, b+48, b+32, 132808088)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j&-129 == 67 {
		goto a
	}
	if j < 6 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+112))
	x = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ak) != x) == x {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1786(m, b+80, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
m:
	if A == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	U = Fn3680(m, b+64)
	a = m.M
	if U == 0 {
		goto a
	}
	goto d
b:
	return
}
func Fn2109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, c, j, s, g, G, H, ap, d, h, aq, ar, as, t, at, I int32
	var u, k, au, av, J, aw, ax, ay, az, K, L, v, l, aA, aB, aC int32
	var N, aD, e, i, aE, aF, aG, w, aH, O, x, n, aI, aJ, P, aK int32
	var aL, aM, aN, f, Q, y, R, S, o, z, b, p, T, U, V int32
	var aO float64
	var aP, aQ, W, A, aR, aS, X, Y, B, Z, C, aa, ab, q, ac, ad int64
	var ae, aT, aU, aV, af, D, aW, aX, ag, ah, E, ai, F, aj, ak, r int64
	var al, am, an, aY, aZ, a0, a1, a2 int64
	_, _, _, _, _, _ = ar, aw, az, aF, aK, aN
	ao = m.G0
	c = ao - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(aO)
	g = *(*int32)(unsafe.Add(a, uint32(j+s)))
	G = g + 6
	if uint32(G) < 8193 {
		goto h
	}
	H = 195
	ap = m.G0
	d = ap - 32
	m.G0 = d
	h = G
c:
	aq = *(*int32)(unsafe.Add(a, _consts[60]))
	if aq != 0 {
		goto i
	}
	Fn3698(m)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(j+f))) = g
	if g < 1 {
		goto j
	}
	Q = 2147483647
	if uint32(s) < uint32(Q) {
		goto k
	}
	y = Q
l:
	R = 2147483647
	if uint32(f) < uint32(R) {
		goto m
	}
	S = R
n:
	o = S
	z = y
o:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(j+4+z))))
	if uint32(b) < 97 {
		p = b
		goto b
	}
	if uint32(b) <= 122 {
		goto p
	}
	if uint32(b) < 224 {
		goto q
	}
	switch b + -247 {
	case 0:
		p = b
		goto b
	default:
	case 8:
		goto r
	}
p:
	p = b + -32
b:
	*(*uint8)(unsafe.Add(a, uint32(j+o)+4)) = uint8(p)
	T = o + 1
	if T < o {
		goto s
	}
	U = T
t:
	V = z + 1
	if V < y+g {
		o = U
		z = V
		goto o
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
d:
	m.G0 = c + 32
	return
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[62]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[8]))))
	v = K * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(aA) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = l + L
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = 195
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(l)>>4)))) = uint8(aC)
	f = l
	goto a
v:
	f = J
	goto a
w:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aT = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aT) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[65]))
	az = Fn3668(m, ay, 33562026, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = k + I
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(k)>>4)))) = uint8(H)
	J = k
	goto e
i:
	ar = 0
	aP = *(*int64)(unsafe.Add(a, _consts[66]))
	aQ = *(*int64)(unsafe.Add(a, _consts[67]))
	W = aP + aQ
	A = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	aR = *(*int64)(unsafe.Add(a, _consts[69]))
	if aR < 51 {
		C = A
		goto y
	}
	aS = *(*int64)(unsafe.Add(a, _consts[70]))
	X = aS << 1
	Y = 134217728
	if X < Y {
		goto z
	}
	B = Y
A:
	if A < B {
		goto B
	}
	Z = A
C:
	C = Z
y:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ab) < uint64(aa) {
		goto D
	}
	q = 0
E:
	ac = 1048576
	if uint64(ac) < uint64(q) {
		goto F
	}
	ad = ac
G:
	if uint64(q) < uint64(C) {
		goto H
	}
	ae = C
I:
	if W < ae {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, W)
	a = m.M
J:
	if uint32(h) < 8193 {
		goto K
	}
	as = Fn3718(m, h, H)
	a = m.M
	J = as
	goto e
z:
	B = X
	goto A
B:
	Z = B
	goto C
D:
	q = int64(uint64(aa-ab) >> 2)
	goto E
F:
	ad = q
	goto G
H:
	ae = ad
	goto I
K:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[62]))))
	at = Fn3716(m, t)
	a = m.M
	if at == 0 {
		goto w
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[8]))))
	u = t * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if uint32(au) <= uint32(k) {
		h = I
		goto c
	}
	goto x
u:
	N = 195
	aD = m.G0
	e = aD - 32
	m.G0 = e
	i = L
f:
	aE = *(*int32)(unsafe.Add(a, _consts[60]))
	if aE != 0 {
		goto L
	}
	Fn3698(m)
	a = m.M
	goto f
M:
	f = P
	goto a
N:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	aY = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aY) >> 20)
	aM = *(*int32)(unsafe.Add(a, _consts[65]))
	aN = Fn3668(m, aM, 33562026, e)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = n + O
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(n)>>4)))) = uint8(N)
	P = n
	goto g
L:
	aF = 0
	aU = *(*int64)(unsafe.Add(a, _consts[66]))
	aV = *(*int64)(unsafe.Add(a, _consts[67]))
	af = aU + aV
	D = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	aW = *(*int64)(unsafe.Add(a, _consts[69]))
	if aW < 51 {
		F = D
		goto P
	}
	aX = *(*int64)(unsafe.Add(a, _consts[70]))
	ag = aX << 1
	ah = 134217728
	if ag < ah {
		goto Q
	}
	E = ah
R:
	if D < E {
		goto S
	}
	ai = D
T:
	F = ai
P:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ak) < uint64(aj) {
		goto U
	}
	r = 0
V:
	al = 1048576
	if uint64(al) < uint64(r) {
		goto W
	}
	am = al
X:
	if uint64(r) < uint64(F) {
		goto Y
	}
	an = F
Z:
	if af < an {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, af)
	a = m.M
aa:
	if uint32(i) < 8193 {
		goto ab
	}
	aG = Fn3718(m, i, N)
	a = m.M
	P = aG
	goto g
Q:
	E = ag
	goto R
S:
	ai = E
	goto T
U:
	r = int64(uint64(aj-ak) >> 2)
	goto V
W:
	am = r
	goto X
Y:
	an = am
	goto Z
ab:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[62]))))
	aH = Fn3716(m, w)
	a = m.M
	if aH == 0 {
		goto N
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	x = w * 12
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aI) <= uint32(n) {
		i = O
		goto f
	}
	goto O
k:
	y = s
	goto l
m:
	S = f
	goto n
q:
	if b == 223 {
		goto ac
	}
	if b != 181 {
		p = b
		goto b
	}
ac:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	Fn1687(m, l0, c+16, 1)
	a = m.M
	goto d
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	Fn1687(m, l0, c, 1)
	a = m.M
	goto d
s:
	U = 2147483647
	goto t
}
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, j, k, g, e, E, F, G, H, d, I, l, f, n, J int32
	var o, p, q int32
	var K, L, N, O, r, s, h, t, P int64
	var i, u, v, w, x, y, z, c, A, B, C float64
	D = m.G0
	b = D - 96
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[8]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(E) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = e + k
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = 72
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(G)
	d = e
d:
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(48))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn3771(m, d, 0, b+48)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn3771(m, d, 1, b+32)
	a = m.M
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn3771(m, d, 2, b+16)
	a = m.M
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch J + -53 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = float64(0)
	}
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	q = base.I32_trunc_sat_f64_s(c)
h:
	A = base.F64_convert_i32_s(l3)
	if q&1 != 0 {
		goto i
	}
	B = A
j:
	if l3 != 1 {
		goto k
	}
	C = B
l:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = C
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn3771(m, d, 3, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 96
	return
c:
	H = Fn3696(m, k, 72)
	a = m.M
	d = H
	goto d
e:
	if base.I32_trunc_sat_f64_u(i) == 75264 {
		goto m
	}
	y = float64(0)
n:
	if h == 6 {
		goto o
	}
	z = float64(0)
p:
	c = z
	goto a
g:
	if base.I32_trunc_sat_f64_u(i) == 75368 {
		goto q
	}
	w = float64(0)
r:
	if h == 6 {
		goto s
	}
	x = float64(0)
t:
	c = x
	goto a
f:
	if base.I32_trunc_sat_f64_u(i) == 75352 {
		goto u
	}
	u = float64(0)
v:
	if h == 6 {
		goto w
	}
	v = float64(0)
x:
	c = v
	goto a
u:
	u = float64(1)
	goto v
w:
	v = u
	goto x
q:
	w = float64(1)
	goto r
s:
	x = w
	goto t
m:
	y = float64(1)
	goto n
o:
	z = y
	goto p
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto y
	}
	o = 2147483647
z:
	if base.F64_ne(c, c) != 0 {
		goto A
	}
	p = o
B:
	q = p
	goto h
y:
	o = -2147483648
	goto z
A:
	p = 0
	goto B
i:
	B = float64(4)
	goto j
k:
	C = A
	goto l
}
func Fn2116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, i, j, z, k, l, A, B, n, e, f, c, o, C, D int32
	var p, E, q, F, r, s, t, G, H, I, J, K, L, N, O, u int32
	var v, g, w, x, P, h, Q int32
	var d, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	_, _, _, _, _ = z, B, C, H, J
	y = m.G0
	b = y - 160
	m.G0 = b
	i = -1
	j = 0
e:
	if i == 1 {
		t = j
		goto b
	}
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[93]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[93])) = l
	A = *(*int32)(unsafe.Add(a, _consts[94]))
	if k < A {
		q = l
		goto c
	}
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	e = *(*int32)(unsafe.Add(a, _consts[94]))
	if n <= e {
		o = e
		goto f
	}
	f = e
g:
	if f != 0 {
		goto h
	}
	c = 8
i:
	if c < n {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	o = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	p = Fn1423(m, D, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[95])) = p
	if p != 0 {
		goto j
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
a:
	O = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
b:
	if t != 0 {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	Fn2469(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = I + -1
	m.G0 = b + 160
	return
c:
	F = *(*int32)(unsafe.Add(a, _consts[95]))
	r = F + q*164 + -164
	s = b + 108
	if s == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
j:
	E = *(*int32)(unsafe.Add(a, _consts[93]))
	q = E
	goto c
h:
	c = f << 1
	goto i
p:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = K + -1
	X = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn2118(m, b+112, b+88)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn3692(m, b+72)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
m:
	u = int32(ad)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 108
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == 0 {
		goto d
	}
	if w == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == w {
		goto q
	}
	h = 0
r:
	if h != 0 {
		goto s
	}
	Fn21(m, g, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i = h
	j = v
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = x
	goto r
}
func Fn2164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, c, i, r, s, j, t, u, v, w, x, k, y, z, A int64
	var B, b, C, D, l, n, f, E, o, d, F, G, H, p, I, J int32
	var e, K, q float64
	g = 0
	B = m.G0
	b = B - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 72 {
		goto d
	}
	q = base.F64_convert_i32_s(l2)
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn1759(m, l0, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
f:
	m.G0 = b + 144
	return
d:
	e = base.F64_convert_i32_s(l2)
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(K)
	f = l + n
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(e, base.F64_convert_i32_u(E)) == D {
		q = e
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(n)
	if -1 < l2 {
		d = l2
		goto g
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto h
	}
	o = 0
i:
	d = o
g:
	if 2147483646 < uint32(d) {
		goto c
	}
	if base.F64_ne(e, base.F64_convert_i32_u(d)) != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(d) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(d) < uint32(G) {
		goto k
	}
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
a:
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
h:
	o = -1
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = e
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn1759(m, b+112, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto l
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+H+d<<3)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		p = b + 96
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	return
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, f, p, g, h, q, r, i, s, j, t, u int32
	var v, w, d float64
	var x, y, k, z, A, B, C, D, l, E, F, G, H, I int64
	n = m.G0
	b = n - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 31 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 5 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(v) == e) == e {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 160
	return
d:
	Fn3694(m, 42, 52328)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 12
	f = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(f)
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, uint32(g+f)+8))
	if h == p {
		goto g
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	q = Fn2101(m, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(q)
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	i = Fn2102(m, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != -1 {
		goto h
	}
g:
	d = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto f
h:
	j = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if j != 0 {
		goto i
	}
	d = float64(0)
	goto c
a:
	return
i:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(j + -1)
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn2121(m, b+128, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = float64(1)
	goto c
}
func Fn2231(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var f int64
	var d, a, g, h, i, j, e, b, k, l float64
	f = 0
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	d = *(*float64)(unsafe.Add(c, uint32(l1)))
	a = base.F64_add(base.F64_floor(base.F64_div(d, float64(3.1556952e+10))), float64(1970))
	g = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(a, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(a, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(a, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(a, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(g, d) == 0 {
		goto d
	}
	b = base.F64_add(a, float64(-1))
a:
	k = float64(400)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, k)), k)), float64(0)) != 0 {
		goto e
	}
	l = float64(100)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, l)), l)), float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_add(b, base.F64_mul(base.F64_floor(base.F64_mul(b, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(c, uint32(l0))) = 4607182418800017408
b:
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = 1
	return
d:
	h = float64(366)
	i = float64(400)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, i)), i)), float64(0)) != 0 {
		e = h
		goto c
	}
	j = float64(100)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, j)), j)), float64(0)) != 0 {
		goto f
	}
	if base.F64_eq(base.F64_add(a, base.F64_mul(base.F64_floor(base.F64_mul(a, float64(0.25))), float64(-4))), float64(0)) != 0 {
		e = h
		goto c
	}
f:
	e = float64(365)
c:
	if base.F64_le(base.F64_add(base.F64_mul(e, float64(8.64e+07)), g), d) == 0 {
		b = a
		goto a
	}
	b = base.F64_add(a, float64(1))
	goto a
}
func Fn2236(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var r, K, L, N, O, P, s, Q, R, S, T, U, V, W, X, Y int64
	var Z, b, aa, t, ab, ac, u, ad, k, f, v, h, w, x, g, l int32
	var y, n, c, z, ae, A, B, o, i, af, ag, ah, ai, j, C, D int32
	var E, F, p, aj, ak int32
	var al, am, an, d, q, G, H, e, I, J, ao float64
	r = 0
	Z = m.G0
	b = Z - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if K&4294967167 != 67 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
g:
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	t = base.I32_wrap_i64(s)
	if t == 195 {
		goto h
	}
	if t != 67 {
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn2219(m, b+80, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj != 1 {
		goto k
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = am
l:
	q = float64(0)
	if base.F64_gt(d, q)|base.F64_lt(d, q) != 1 {
		e = q
		goto b
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto m
	}
	e = d
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	I = base.F64_sub(e, e)
	if base.F64_ne(I, I) != 0 {
		goto n
	}
	J = e
o:
	ao = Fn3795(m, b, base.I32_trunc_sat_f64_s(J))
	a = m.M
	m.G0 = b + 128
	return ao
f:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn1506(m, b+112, b+64)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto g
	}
a:
	return float64(0)
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	u = b + 80
	ad = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*float64)(unsafe.Add(a, uint32(b+48)))
	f = base.I32_trunc_sat_f64_u(al)
	v = k + f
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h < 1 {
		p = f
		goto c
	}
	w = 2147483647
	if uint32(f) < uint32(w) {
		goto p
	}
	x = w
q:
	g = ad
r:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(x+k+4+g))))
	if uint32(l+-9) < 5 {
		goto d
	}
	if l == 160 {
		goto d
	}
	if l != 32 {
		goto s
	}
d:
	y = g + 1
	if h != y {
		g = y
		goto r
	}
	n = h
t:
	c = h - n
	z = c + 6
	if uint32(z) < 8193 {
		goto u
	}
	ae = Fn3696(m, z, 195)
	a = m.M
	j = ae
e:
	C = k + j
	if c == 0 {
		goto v
	}
	D = 4
	base.MemoryCopy(m, C+D, v+n+D, c)
v:
	E = 0
	if E < c {
		goto w
	}
	F = E
x:
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	p = j
c:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(p)
	goto j
i:
	Fn3694(m, 42, 6928)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	x = f
	goto q
s:
	if g == 0 {
		p = f
		goto c
	}
	n = g
	goto t
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+13)>>3))+uint32(_consts[62]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[8]))))
	o = A * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if !(uint32(af) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = i + B
		ag = *(*int32)(unsafe.Add(a, _consts[11]))
		ah = 195
		*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(i)>>4)))) = uint8(ah)
		j = i
		goto e
	}
	ai = Fn3696(m, B, 195)
	a = m.M
	j = ai
	goto e
w:
	F = c
	goto x
k:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn1514(m, b+112, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = an
	goto l
m:
	G = float64(0)
	H = base.F64_trunc(d)
	if base.F64_eq(H, G) != 0 {
		e = G
		goto b
	}
	e = H
	goto b
n:
	J = float64(0)
	goto o
}
func Fn2238(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var v, a, w, x, y, f, h, z, A, B, C, i int32
	var D, E, j, k, l, n, c, F, G, H, I, J, g, K, L, N int64
	var o, p, d int64
	var q, r, O, s, t, u, e float64
	v = m.G0
	a = v - 2176
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(w-(a+112)) < 131073 {
		goto d
	}
	Fn1427(m, a+112)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	Fn2267(m, a+96, a+80)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 1
	k = *(*int64)(unsafe.Add(b, uint32(a)+104))
	if k != j {
		goto g
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if base.F64_eq(q, q) != 0 {
		goto b
	}
	g = j
e:
	d = g
	e = float64(0)
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2176
	return
a:
	return
f:
	K = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn1671(m, a+2160, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	o = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	s = float64(9.007199254740991e+15)
	t = *(*float64)(unsafe.Add(b, uint32(a)+96))
	i = base.F64_gt(t, s)
	if i != 0 {
		goto h
	}
	u = t
i:
	if i != 0 {
		goto j
	}
	p = o
k:
	d = p
	e = u
	goto c
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = 0
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	F = *(*int64)(unsafe.Add(b, uint32(a)+104))
	if F != c {
		goto l
	}
	r = float64(0)
	O = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if base.F64_le(O, r) != 0 {
		d = c
		e = r
		goto c
	}
	goto f
g:
	f = base.I32_wrap_i64(k)
	h = f & -129
	if h != 67 {
		goto m
	}
	if h == 67 {
		goto n
	}
m:
	if f != f {
		d = 1
		e = float64(0)
		goto c
	}
	goto b
n:
	l = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	z = Fn3787(m, a+64, a+48)
	b = m.M
	if z != 0 {
		goto b
	}
	g = 1
	goto e
l:
	G = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	A = Fn3800(m, a+32, a+16)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 1 <= A {
		goto f
	}
	g = c
	goto e
h:
	u = s
	goto i
j:
	p = 1
	goto k
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n int32
	var c, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H int64
	var I, J float64
	d = m.G0
	b = d - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+240)) < 131073 {
		goto b
	}
	Fn1427(m, b+240)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	o = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn2475(m, b+208, b+128, b+112)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	Fn3806(m, b+192, b+96, 370928, 1707776)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn2471(m, b+224, b+80, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if j != 0 {
		goto d
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn2471(m, b+160, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l != 0 {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto c
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn2471(m, b+144, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l2))) = F
c:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2288
	return
a:
	return
}
func Fn2305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, d, C, D, E, F int64
	var G, H, I, J, e int64
	var f, g float64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto c
	}
	Fn1427(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn2272(m, b+160, b+112, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn3806(m, l0, b+80, 401472, 1712960)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn2284(m, b+176, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn3806(m, b+160, b+48, 370912, 1713032)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(d+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
f:
	m.G0 = b + 2240
	return
a:
	return
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn3806(m, b+144, b+16, 370912, 1713104)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn2278(m, b+128, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
e:
	if d == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	p = Fn3680(m, b+32)
	a = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, d, C, D, E, F int64
	var G, H, I, J, e int64
	var f, g float64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto c
	}
	Fn1427(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn2272(m, b+160, b+112, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn3806(m, l0, b+80, 401472, 1713176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn2284(m, b+176, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn3806(m, b+160, b+48, 370832, 1713248)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(d+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
f:
	m.G0 = b + 2240
	return
a:
	return
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn3806(m, b+144, b+16, 370832, 1713320)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn2371(m, b+128, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
e:
	if d == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	p = Fn3680(m, b+32)
	a = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, e, f, c, q, r, g, s, t, u int32
	var v, w, x, y, z, h, i, A, B, C, d, D, E, F, G, H int64
	var I, J, K, j int64
	var L, N float64
	_, _ = o, p
	k = m.G0
	b = k - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+208)) < 131073 {
		goto a
	}
	Fn1427(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	v = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	p = 8
	w = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = 4
	Fn1511(m, b+160, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = f + base.I32_trunc_sat_f64_u(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(z)
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	r = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(r)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	if g != 0 {
		goto c
	}
	s = Fn3774(m, 403336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(s)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn2020(m, b+128, b+96, 1701080, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn3633(m, b+128, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2256
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn2354(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, h, i, e, u, v, w, j, x, y int32
	var k, l, c, z, f, n, A, B, d, C, D, E, F, G, H, I int64
	var J, K, o, L, g float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto c
	}
	Fn1427(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn3806(m, b+128, b+80, 401176, 1719880)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	e = h + i
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == t {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+w)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	d = 1
	g = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn2469(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn2157(m, b+112, b+64, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = B
	g = L
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	j = b + 112
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = z
	o = K
g:
	if base.I32_wrap_i64(f) != 0 {
		d = f
		g = o
		goto d
	}
	goto a
f:
	f = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, h, i, e, u, v, w, j, x, y int32
	var k, l, c, z, f, n, A, B, d, C, D, E, F, G, H, I int64
	var J, K, o, L, g float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto c
	}
	Fn1427(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn3806(m, b+128, b+80, 402384, 1721032)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	e = h + i
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == t {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+w)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	d = 1
	g = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn2469(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn2157(m, b+112, b+64, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = B
	g = L
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	j = b + 112
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = z
	o = K
g:
	if base.I32_wrap_i64(f) != 0 {
		d = f
		g = o
		goto d
	}
	goto a
f:
	f = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, h, i, e, u, v, w, j, x, y int32
	var k, l, c, z, f, n, A, B, d, C, D, E, F, G, H, I int64
	var J, K, o, L, g float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto c
	}
	Fn1427(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn3806(m, b+128, b+80, 402384, 1721104)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	e = h + i
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == t {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+w)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	d = 1
	g = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn2469(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn2157(m, b+112, b+64, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = B
	g = L
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	j = b + 112
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = z
	o = K
g:
	if base.I32_wrap_i64(f) != 0 {
		d = f
		g = o
		goto d
	}
	goto a
f:
	f = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q int32
	var e, f, r, s, t, g, d, u, h, v, w, x, y, z, A, B int64
	var C, D int64
	var E, i, F, G float64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+208)) < 131073 {
		goto b
	}
	Fn1427(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	c = n + l1
	E = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn2471(m, b+176, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(g) != 0 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
c:
	m.G0 = b + 2256
	return
a:
	return
e:
	F = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn2464(m, b+144, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn2466(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, j, w, x, y, z, A, B, C int32
	var k, l, i, d, D, E, F, G, c, H, n, e, o, f int32
	var g, I, J, h, K, L, N, O, P, Q, R, S, T, U, V, W int64
	p = m.G0
	b = p - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+176)) < 131073 {
		goto c
	}
	Fn1427(m, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	s = Fn3786(m, b+112, 401912, 2)
	a = m.M
	if s == 0 {
		goto d
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	K = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn2464(m, b+160, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn3806(m, b+144, b+48, 370808, 1717432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	v = Fn3786(m, b+32, 457312, 2)
	a = m.M
	if v != 0 {
		goto e
	}
	j = 457864
f:
	w = Fn3774(m, j)
	a = m.M
	f = w
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = b + 2224
	return
a:
	return
d:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	x = Fn3786(m, b+16, 401936, 2)
	a = m.M
	if x == 0 {
		goto g
	}
	y = Fn3774(m, 457904)
	a = m.M
	f = y
	goto b
e:
	j = 457816
	goto f
g:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	z = Fn3786(m, b, 401944, 2)
	a = m.M
	if z != 0 {
		A = Fn3774(m, 457944)
		a = m.M
		f = A
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[8]))))
	i = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if uint32(D) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = d + l
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = 72
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(d)>>4)))) = uint8(F)
	c = d
i:
	H = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	e = n + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	o = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	base.MemoryFill(m, n+o, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(C+c))) = 0
	f = c
	goto b
h:
	G = Fn3696(m, l, 72)
	a = m.M
	c = G
	goto i
}
func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, h, i, e, u, v, w, j, x, y int32
	var k, l, c, z, f, n, A, B, d, C, D, E, F, G, H, I int64
	var J, K, o, L, g float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto c
	}
	Fn1427(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn3806(m, b+128, b+80, 401176, 1719808)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	e = h + i
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == t {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+w)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	d = 1
	g = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn2469(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn2157(m, b+112, b+64, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = B
	g = L
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	j = b + 112
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = z
	o = K
g:
	if base.I32_wrap_i64(f) != 0 {
		d = f
		g = o
		goto d
	}
	goto a
f:
	f = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn2489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, e, f, p, q, r, d, s, t int32
	var g, u, v, w, x, y, z, A, B, c, C, D, E, F, G, H int64
	var I float64
	_ = t
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn3806(m, b+160, b+128, 497432, 1724416)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l == 6 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn2463(m, b+144, b+112, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2272
	return
a:
	return
e:
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	t = Fn3668(m, s, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = base.I32_trunc_sat_f64_u(I)
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if 2646 <= uint32(f) {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	p = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[125])))
	m.T0[p].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+144, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, g, d, c, v, e, f, w, h, i, j int32
	var k, x, y, z int32
	var l, A, B, C, n, D, E, F, G, H, I int64
	var o, p, J, K float64
	q = m.G0
	b = q - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+48)) < 131073 {
		goto c
	}
	Fn1427(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	Fn3694(m, 42, 497160)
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
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto i
	}
	c = g
j:
	if c == 0 {
		e = g
		goto k
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
k:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[126])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto b
	}
	Fn3723(m, c)
	a = m.M
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2112
	return
g:
	if l == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	t = Fn3680(m, b+32)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
h:
	Fn3694(m, 42, 497112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = base.I32_trunc_sat_f64_u(J)
	goto j
f:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1559(m, b+2096, b+16, 497152, b, 1721248, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, g, d, c, v, e, f, w, h, i, j int32
	var k, x, y, z int32
	var l, A, B, C, n, D, E, F, G, H, I int64
	var o, p, J, K float64
	q = m.G0
	b = q - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+48)) < 131073 {
		goto c
	}
	Fn1427(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	Fn3694(m, 42, 497216)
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
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto i
	}
	c = g
j:
	if c == 0 {
		e = g
		goto k
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
k:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[127])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto b
	}
	Fn3723(m, c)
	a = m.M
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2112
	return
g:
	if l == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	t = Fn3680(m, b+32)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
h:
	Fn3694(m, 42, 497112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = base.I32_trunc_sat_f64_u(J)
	goto j
f:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1559(m, b+2096, b+16, 497208, b, 1721320, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3641(m *base.Module) {
	a := m.M
	var aJ, b, g, p, ac, d, ad, aK, aL, aM, ae, aN, E, af, aO, F int32
	var c, q, h, r, i, ag, ah, G, H, e, aP, s, t, I, aQ, aR int32
	var ai, u, aj, ak, aS, al, J, K, L, am, j, aT, N, an, O, aU int32
	var P, aV, ao, aW, aX, v, k, w, l, ap, aq, Q, R, f, aY, x int32
	var y, S, aZ, a0, ar, z, as, at, a1, au, T, U, V, av, n, a2 int32
	var W, aw, a3, ax, A, a4, ay, X, B, az, a5, aA, C, aB, a6, D int32
	var a7, Y, a8, aC, aD, aE, a9, ba, bb, Z, bc, aF, aG, bd, be, aa int32
	var bf, bg, aH, aI int32
	var ab, o int64
	_, _, _, _ = aO, a3, ba, bf
	aJ = m.G0
	b = aJ - 4128
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, g+16, int32(33603600), int32(16368))
	base.MemoryCopy(m, g+540672, int32(34144256), int32(3984))
	p = int32(*(*int16)(unsafe.Add(a, _consts[128])))
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 28
	d = -1
a:
	if d < 16385 {
		goto m
	}
	base.MemoryCopy(m, g+16384, int32(33619968), int32(524288))
e:
	Fn2511(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto n
	}
	m.G0 = b + 4128
	return
m:
	ad = 33561579
	aK = int32(*(*int8)(unsafe.Add(a, _consts[130])))
	aL = Fn1403(m, 33561786, aK, 4)
	a = m.M
	if aL != 0 {
		goto o
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = 28
	c = aM
p:
	if c == 0 {
		goto q
	}
	q = b + 32
	h = 4095
	r = q
r:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == ag {
		ai = h
		u = r
		goto i
	}
	ah = ag - i
	G = Fn1403(m, i, 10, ah)
	a = m.M
	if G != 0 {
		goto s
	}
	H = ah
t:
	if uint32(H) < uint32(h) {
		goto u
	}
	e = h
v:
	if e == 0 {
		goto w
	}
	base.MemoryCopy(m, r, i, e)
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aP + e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = r + e
	if G != 0 {
		j = t
		goto b
	}
	I = h - e
	if I == 0 {
		j = t
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == aQ {
		ai = I
		u = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	al = I
	J = t
	K = aR
x:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	L = J + 1
	if K&255 == 10 {
		j = L
		goto b
	}
	am = al + -1
	if am != 0 {
		h = am
		r = L
		goto r
	}
	j = L
b:
	if q != 0 {
		goto y
	}
	an = 0
z:
	if an == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + O
	aU = m.G0
	P = aU - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	aV = Fn2449(m, b+32, 33561625, b)
	a = m.M
	m.G0 = P + O
	if aV < 3 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 33603584 < uint32(aW) {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 33603584 < uint32(aX) {
		goto C
	}
f:
	v = b + 32
	k = 4095
	w = v
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == ap {
		ar = k
		z = w
		goto j
	}
	aq = ap - l
	Q = Fn1403(m, l, 10, aq)
	a = m.M
	if Q != 0 {
		goto E
	}
	R = aq
F:
	if uint32(R) < uint32(k) {
		goto G
	}
	f = k
H:
	if f == 0 {
		goto I
	}
	base.MemoryCopy(m, w, l, f)
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = aY + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = w + f
	if Q != 0 {
		n = y
		goto c
	}
	S = k - f
	if S == 0 {
		n = y
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == aZ {
		ar = S
		z = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	au = S
	T = y
	U = a0
J:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	V = T + 1
	if U&255 == 10 {
		n = V
		goto c
	}
	av = au + -1
	if av != 0 {
		k = av
		w = V
		goto D
	}
	n = V
c:
	if v != 0 {
		goto K
	}
	aw = 0
L:
	if aw != 0 {
		goto B
	}
A:
	a3 = Fn2454(m, c)
	a = m.M
q:
	base.MemoryCopy(m, g+16384, int32(33619968), int32(524288))
	goto e
l:
	if -2 < p {
		goto M
	}
	switch p&255 + -1 {
	case 0:
		ac = 200809
		goto N
	case 1:
		goto O
	default:
	case 3:
		goto P
	case 5, 6:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	}
M:
	ac = p
N:
	d = ac
	goto a
R:
	d = 0
	goto a
Q:
	d = 1
	goto a
S:
	d = 2147483647
	goto a
P:
	d = 65536
	goto a
O:
	d = 131072
	goto a
C:
	ax = b + 32 + ao
	A = 0
T:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+A))))
	if a4 != 0 {
		A = A + 1
		goto T
	}
	ay = A + 1
	if ay == 0 {
		goto U
	}
	base.MemoryCopy(m, b+32, ax, ay)
U:
	X = b + 32
	B = 0
V:
	az = B + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(X+B))))
	if a5 != 0 {
		B = az
		goto V
	}
	aH = 0
	aA = B + aH
	C = aH
W:
	aB = C + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[131]))))
	if a6 != 0 {
		C = aB
		goto W
	}
	ab = 0
	if az == 1 {
		o = ab
		goto d
	}
	if aB == 1 {
		o = ab
		goto d
	}
	aI = 0
	D = aI
X:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X+D))))
	Y = 0
Y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[131]))))
	if a7&255 == a8 {
		goto Z
	}
	aC = Y + 1
	if C+aI == aC {
		goto aa
	}
	Y = aC
	goto Y
o:
	ae = 0
	aN = Fn2412(m, ad)
	a = m.M
	E = Fn2420(m, 33561541, aN)
	a = m.M
	if E < ae {
		F = ae
		goto k
	}
	af = Fn2434(m, E, ad)
	a = m.M
	if af != 0 {
		F = af
		goto k
	}
	aO = Fn1425(m, E)
	a = m.M
	F = 0
k:
	c = F
	goto p
g:
	an = N
	goto z
y:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aT)
	N = q
	goto g
i:
	aj = Fn2438(m, c)
	a = m.M
	if -1 < aj {
		al = ai
		J = u
		K = aj
		goto x
	}
	ak = 0
	if u == q {
		N = ak
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aS&16 == 0 {
		N = ak
		goto g
	}
	j = u
	goto b
s:
	H = G - i + 1
	goto t
u:
	e = H
	goto v
h:
	aw = W
	goto L
K:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a2)
	W = v
	goto h
j:
	as = Fn2438(m, c)
	a = m.M
	if -1 < as {
		au = ar
		T = z
		U = as
		goto J
	}
	at = 0
	if z == v {
		W = at
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a1&16 == 0 {
		W = at
		goto h
	}
	n = z
	goto c
E:
	R = Q - l + 1
	goto F
G:
	f = R
	goto H
ab:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+aE))) = uint8(a9)
	ba = Fn2454(m, c)
	a = m.M
	bb = m.G0
	Z = bb - 16
	m.G0 = Z
	bc = *(*int32)(unsafe.Add(a, _consts[132]))
	aF = Fn2416(m, b+32, Z+12, 34165652, bc)
	a = m.M
	aG = -1
	if aF != aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 44
	aa = aG
ad:
	m.G0 = Z + 16
	base.MemoryCopy(m, g+16384, int32(33619968), int32(524288))
	if aa < 0 {
		goto e
	}
	bf = Fn1425(m, aa)
	a = m.M
	goto e
d:
	if o&4294967296 == 0 {
		goto ae
	}
	aE = base.I32_wrap_i64(o)
af:
	goto ab
ag:
	o = ab
	goto d
aa:
	aD = D + 1
	if aA != aD {
		D = aD
		goto X
	}
	goto ag
Z:
	o = base.I64_extend_i32_u(D) | 4294967296
	goto d
ae:
	aE = aA
	goto af
ac:
	bd = *(*int32)(unsafe.Add(a, _consts[133]))
	be = Fn2418(m, aF, bd, 67108864)
	a = m.M
	aa = be
	goto ad
n:
	return
}
func Fn3662(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var s, t, c, u, T, d, i, v, U, e, j, w, V, f, x, b int32
	var k, y, z, A, l, B, g, C, W, n, D, E, F, G, h, X int32
	var H, I, Y, J, o int32
	var K, L, N, p, O, q, P, Q, r, R, S int64
	s = -1
	if uint64(l0+-67908586878892801) < 18310926899920143615 {
		o = s
	} else {
		K = l0 + -951868800
		L = 86400
		N = base.I64_div_s(K, L)
		p = K - N*L
		O = 63
		q = p>>(uint(O)%64) + N
		P = 146097
		Q = base.I64_div_s(q, P)
		r = q - Q*P
		t = base.I32_wrap_i64(r)
		if r < 0 {
			c = t + 146097
		} else {
			c = t
		}
		u = 36524
		T = base.I32_div_u_s(c, u)
		if uint32(c+-146096) < uint32(u) {
			d = 3
		} else {
			d = T
		}
		i = d*-36524 + c
		v = 1461
		U = base.I32_div_s(i, v)
		if uint32(i+-36525) < uint32(v) {
			e = 24
		} else {
			e = U
		}
		j = e*-1461 + i
		w = 365
		V = base.I32_div_s(j, w)
		if uint32(j+-1460) < uint32(w) {
			f = 3
		} else {
			f = V
		}
		x = 31
		R = base.I64_rem_s(q+3, int64(7))
		b = f*-365 + j
		if b < x {
			g = 0
			C = b
		} else {
			k = 0
			y = x
			z = b
			for {
				A = k + 1
				l = z - y
				B = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[134]))))
				if B <= l {
					k = A
					y = B
					z = l
					continue
				}
				break
				break
			}
			g = A
			C = l
		}
		W = base.B2i32(9 < uint32(g))
		S = (r>>(uint(O)%64)+Q)*400 + base.I64_extend_i32_s(e<<2+d*100+f) + base.I64_extend_i32_u(W)
		if uint64(S+-2147483548) < 18446744069414584320 {
			o = s
		} else {
			n = 0
			if b < 306 {
				D = b + base.B2i32(f == n)&(base.B2i32(d == n)|base.B2i32(e != n)) + 59
			} else {
				D = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D
			E = base.I32_wrap_i64(R)
			if R < 0 {
				F = E + 7
			} else {
				F = E
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C + 1
			G = base.I32_wrap_i64(p)
			if p < 0 {
				h = G + 86400
			} else {
				h = G
			}
			X = base.I32_div_u_s(h, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(S) + 100
			H = 60
			I = base.I32_div_u_s(h, H)
			Y = base.I32_rem_u_s(I, H)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
			if 9 < uint32(g) {
				J = -10
			} else {
				J = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = J + g
			*(*int32)(unsafe.Add(a, uint32(l1))) = h - I*60
			o = 0
		}
	}
	return o
}
func Fn3696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, d, af, ag, g, z, ah, ai, l, A, B, aj, C, e, D int32
	var ak, al, am, an, E, ao, ap, aq, ar, as, f, at, au, av, n, F int32
	var G, o, h, H, I, aw, J, ax, ay, p, az, i, q, c, aA, aB int32
	var aC, K, L, N, aD, aE, j, r, aF, aG, aH, aI, s, aJ int32
	var aK, aL, t, u, aM, aN, O, P, v, Q, w, R, S, k, T, U int64
	var V, aO, aP, W, x, X, Y, y, Z, aa, ab, aQ, aR, ac, ad, aS int64
	var aT int64
	_, _, _, _, _, _, _, _, _, _, _ = ah, aj, al, an, ap, aq, ar, at, aw, aF, aJ
	ae = m.G0
	b = ae - 32
	m.G0 = b
	d = l0
c:
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	if af != 0 {
		goto g
	}
	ag = m.G0
	g = ag - 16
	m.G0 = g
	z = base.MemoryGrow(m, int32(2048))
	a = m.M
	if z == -1 {
		goto h
	}
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[135])) = 134217728
	*(*int32)(unsafe.Add(a, _consts[2])) = z << 16
	ai = *(*int32)(unsafe.Add(a, _consts[136]))
	l = (ai + 8191) & -8192
	*(*int32)(unsafe.Add(a, _consts[60])) = l
	*(*int32)(unsafe.Add(a, _consts[63])) = l
	A = l + 65536
	if 134217729 <= uint32(A) {
		goto i
	}
	B = base.MemoryGrow(m, int32(300))
	a = m.M
	if B == -1 {
		goto j
	}
	aj = 0
	C = 16
	e = B << (uint(C) % 32)
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	*(*int32)(unsafe.Add(a, _consts[81])) = e + 8388608
	*(*int32)(unsafe.Add(a, _consts[80])) = e + 12582912
	*(*int32)(unsafe.Add(a, _consts[82])) = e + 12845056
	*(*int32)(unsafe.Add(a, _consts[83])) = e + 13369344
	m.G0 = g + C
	goto c
k:
	r = 16
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aT = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aT) >> 20)
	aH = *(*int32)(unsafe.Add(a, _consts[65]))
	aI = m.G0
	s = aI - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	aJ = Fn3653(m, aH, 33562026, b)
	a = m.M
	m.G0 = s + r
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))) = c + i
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	if l1 == 250 {
		goto m
	}
	K = aB
n:
	if uint32(l1) < 196 {
		goto o
	}
	L = K
p:
	if l1 != 0 {
		goto q
	}
	N = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>4)))) = uint8(N)
	if l1 != 0 {
		j = c
		goto a
	}
	if i == 0 {
		j = c
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, aE+c, aD, i)
	j = c
	goto a
g:
	aq = 0
	aK = *(*int64)(unsafe.Add(a, _consts[66]))
	aL = *(*int64)(unsafe.Add(a, _consts[67]))
	t = aK + aL
	u = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	aM = *(*int64)(unsafe.Add(a, _consts[69]))
	if aM < 51 {
		w = u
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, _consts[70]))
	O = aN << 1
	P = 134217728
	if O < P {
		goto t
	}
	v = P
u:
	if u < v {
		goto v
	}
	Q = u
w:
	w = Q
s:
	R = 134217728
	S = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(S) < uint64(R) {
		goto x
	}
	k = 0
y:
	T = 1048576
	if uint64(T) < uint64(k) {
		goto z
	}
	U = T
A:
	if uint64(k) < uint64(w) {
		goto B
	}
	V = w
C:
	if t < V {
		goto D
	}
	ar = 0
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	as = m.G0
	f = as - 16
	m.G0 = f
	at = Fn1646(m, 34148244, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[137])) = 1
	aO = *(*int64)(unsafe.Add(a, _consts[138]))
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = base.I32_div_s(au, int32(1000000))
	W = aP*1000 + base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, _consts[138])) = W
	x = *(*int64)(unsafe.Add(a, _consts[70]))
	X = x << 3
	Y = 1048576
	if uint64(Y) < uint64(X) {
		goto E
	}
	y = Y
F:
	Z = 8388608
	if uint64(y) < uint64(Z) {
		goto G
	}
	aa = Z
H:
	if 8388607 < uint64(x) {
		goto I
	}
	n = base.I32_wrap_i64(aa)
J:
	ab = W - aO
	if 49 < ab {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	G = F << 1
	if uint32(n) < uint32(G) {
		h = F
		goto d
	}
	I = G
L:
	*(*int32)(unsafe.Add(a, _consts[68])) = I
b:
	aw = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[69]))
	J = base.B2i32(8388607 < uint64(x)) & base.B2i32(aQ < 51)
	Fn3704(m, J)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, _consts[139]))
	ac = 1
	if ac < t {
		goto M
	}
	ad = ac
N:
	aS = base.I64_div_s(aR*100, ad)
	*(*int64)(unsafe.Add(a, _consts[69])) = aS
	if J != 1 {
		goto e
	}
	ax = Fn3701(m, 0)
	a = m.M
	if ax == 0 {
		goto e
	}
	Fn3704(m, 0)
	a = m.M
e:
	m.G0 = f + 16
D:
	if uint32(d) < 8193 {
		goto O
	}
	ay = Fn3718(m, d, l1)
	a = m.M
	j = ay
	goto a
j:
	E = 1
	ao = *(*int32)(unsafe.Add(a, _consts[65]))
	ap = Fn3647(m, 33561914, 39, E, ao)
	a = m.M
	Fn3667(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(A&-1048576) + 1048576
	am = *(*int32)(unsafe.Add(a, _consts[65]))
	an = Fn3668(m, am, 33561988, g)
	a = m.M
	Fn3667(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = 1
	ak = *(*int32)(unsafe.Add(a, _consts[65]))
	al = Fn3647(m, 33561954, 33, D, ak)
	a = m.M
	Fn3667(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	v = O
	goto u
v:
	Q = v
	goto w
x:
	k = int64(uint64(R-S) >> 2)
	goto y
z:
	U = k
	goto A
B:
	V = U
	goto C
E:
	y = X
	goto F
G:
	aa = y
	goto H
I:
	n = 33554432
	goto J
f:
	I = int32(uint32(H) >> 1)
	goto L
P:
	if uint32(o) < 1048577 {
		goto b
	}
	H = o
	goto f
d:
	if uint32(h) <= uint32(n) {
		goto b
	}
	if 1048576 < uint32(h) {
		H = h
		goto f
	}
	goto b
K:
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1000 < uint64(ab) {
		goto P
	}
	h = o
	goto d
M:
	ad = t
	goto N
O:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[62]))))
	az = Fn3716(m, p)
	a = m.M
	if az == 0 {
		goto k
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[8]))))
	q = p * 12
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if uint32(aA) <= uint32(c) {
		d = i
		goto c
	}
	goto l
m:
	K = l1
	goto n
o:
	L = l1
	goto p
q:
	N = L
	goto r
}
func Fn3726(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, q, r, I, i, J, K, L, N, O, s, P, t, u, Q, e int32
	var R, S, v, w, d, T, U, x, j, V, k, W, X, Y, Z, aa int32
	var l, y, c, z, f, b, ab, A, ac, ad, n, ae, af, ag, ah, ai int32
	var B, C, g int32
	var aj, h, ak, D, al, o, am, E, F, G, p int64
	_ = ab
	if !(1 <= l0) {
		return 0
	}
	H = 0
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	r = int32(uint32(l0) >> 5)
	aj = *(*int64)(unsafe.Add(a, uint32(q+r&67108608+r&224)))
	if int64(uint64(aj)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[82]))
	i = int32(uint32(l0) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+i))))
	switch J + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		s = H
	}
j:
	h = base.I64_extend_i32_u(s)
c:
	u = 0
	if h < 16 {
		g = u
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	e = Q + l0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if R != 0 {
		goto k
	}
	S = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = v + l0
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if d < 1 {
		c = S
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[81]))
	x = int32(uint32(d) >> 5)
	ak = *(*int64)(unsafe.Add(a, uint32(U+x&67108608+x&224)))
	if int64(uint64(ak)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		c = T
		goto a
	}
	j = 0
	V = *(*int32)(unsafe.Add(a, _consts[82]))
	k = int32(uint32(d) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+k))))
	switch W + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = j
	}
a:
	return c
b:
	return g
g:
	P = 0
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(t) <= uint32(l0) {
		g = P
		goto b
	}
	h = base.I64_extend_i32_u(t) - base.I64_extend_i32_u(l0)
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	O = *(*int32)(unsafe.Add(a, uint32(N+i*12)+8))
	s = O << 13
	goto j
h:
	K = *(*int32)(unsafe.Add(a, _consts[83]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+i*12))))
	h = base.I64_extend_i32_u(L)
	goto c
k:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(f) < uint32(z) {
		g = u
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != 0 {
		goto n
	}
	return base.B2i32(z == 0)
d:
	if uint32(l) < 80 {
		c = j
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v+d)+19)))
	if y&224 != 160 {
		c = j
		goto a
	}
	D = base.I64_extend_i32_u(y & 31)
	al = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	c = base.B2i32(uint64(al) <= uint64(int64(1)<<(uint(D)%64))) & base.B2i32(uint64(int64(20)<<(uint(D)%64)) <= uint64(base.I64_extend_i32_u(l)))
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+k*12)+8))
	l = aa << 13
	goto d
l:
	X = *(*int32)(unsafe.Add(a, _consts[83]))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+k*12))))
	l = Y
	goto d
n:
	if uint32(f) < 9 {
		goto o
	}
	o = base.I64_extend_i32_u(f) * 9
p:
	if b != l0+16 {
		goto q
	}
	return base.B2i32(uint64(o+16) <= uint64(h))
o:
	o = base.I64_extend_i32_u(f<<3+8) & 65528
	goto p
q:
	ab = base.B2i32(b < 1)
	if b < 1 {
		goto e
	}
	A = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(q+A&67108608+A&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto e
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[82]))
	n = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+n))))
	switch ae + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		B = ac
	}
t:
	p = base.I64_extend_i32_u(B)
f:
	g = base.B2i32(o <= p)
	goto b
e:
	E = -1
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(C) <= uint32(b) {
		goto u
	}
	F = base.I64_extend_i32_u(C) - base.I64_extend_i32_s(b)
v:
	if b < 1 {
		goto w
	}
	G = F
x:
	p = G
	goto f
s:
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n*12)+8))
	B = ai << 13
	goto t
r:
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+n*12))))
	p = base.I64_extend_i32_u(ag)
	goto f
u:
	F = E
	goto v
w:
	G = E
	goto x
}
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, l, n, o, T, U, V, W, X, p, q, r, Y, Z, aa, ab int32
	var s, t, ac, h, ad, ae, af, ag, ah, u, ai, v, aj, i, w, x int32
	var y, c, ak, z, al, am, j, an, ao, ap, aq, ar, A, B, C, d int32
	var e, as, D, E, F, at, au, f, av, G, H, I, aw, ax, b int32
	var ay, J, az, aA, K, aB, aC, g, L, aD, N, O, P, k, aE, Q int64
	var aF, aG, R, aH int64
	_ = ak
	switch l1 + -5 {
	case 0, 1, 4, 6, 7, 10, 23, 24, 25, 26, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto i
	case 2:
		goto j
	default:
		b = 0
	case 27:
		goto k
	case 67:
		goto l
	}
a:
	return b
i:
	f = 1
	if l0 < f {
		b = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[81]))
	G = int32(uint32(l0) >> 5)
	H = av + G&67108608 + G&224
	aG = *(*int64)(unsafe.Add(a, uint32(H)))
	I = int32(uint32(l0) >> 4)
	R = int64(1) << (uint(base.I64_extend_i32_u(I)) % 64)
	if aG&R == 0 {
		b = f
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if aH&R == 0 {
		b = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+I))))
	b = base.B2i32(ax != l1&255)
	goto a
k:
	e = 1
	if l0 < e {
		b = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[81]))
	D = int32(uint32(l0) >> 5)
	E = as + D&67108608 + D&224
	aE = *(*int64)(unsafe.Add(a, uint32(E)))
	F = int32(uint32(l0) >> 4)
	Q = int64(1) << (uint(base.I64_extend_i32_u(F)) % 64)
	if aE&Q == 0 {
		b = e
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if aF&Q == 0 {
		b = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+F))))
	return base.B2i32(au != 32)
l:
	if l0 < 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	p = int32(uint32(l0) >> 5)
	q = X + p&67108608 + p&224
	aA = *(*int64)(unsafe.Add(a, uint32(q)))
	r = int32(uint32(l0) >> 4)
	K = int64(1) << (uint(base.I64_extend_i32_u(r)) % 64)
	if aA&K == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aB&K == 0 {
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+r))))
	if aa == 72 {
		b = Y
		goto a
	}
b:
	if 1 <= l0 {
		goto m
	}
	d = 0
c:
	return d
j:
	if l0 < 1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	l = int32(uint32(l0) >> 5)
	n = S + l&67108608 + l&224
	ay = *(*int64)(unsafe.Add(a, uint32(n)))
	o = int32(uint32(l0) >> 4)
	J = int64(1) << (uint(base.I64_extend_i32_u(o)) % 64)
	if ay&J == 0 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if az&J == 0 {
		goto d
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+o))))
	if V == 7 {
		b = T
		goto a
	}
d:
	W = Fn3726(m, l0)
	a = m.M
	return W
m:
	ab = 0
	s = *(*int32)(unsafe.Add(a, _consts[81]))
	t = int32(uint32(l0) >> 5)
	aC = *(*int64)(unsafe.Add(a, uint32(s+t&67108608+t&224)))
	if int64(uint64(aC)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[82]))
	h = int32(uint32(l0) >> 13)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+h))))
	switch ad + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		u = ab
	}
q:
	g = base.I64_extend_i32_u(u)
e:
	if 16 <= g {
		goto r
	}
	d = 0
	goto c
f:
	d = C
	goto c
n:
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(v) <= uint32(l0) {
		C = ai
		goto f
	}
	g = base.I64_extend_i32_u(v) - base.I64_extend_i32_u(l0)
	goto e
p:
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h*12)+8))
	u = ah << 13
	goto q
o:
	ae = *(*int32)(unsafe.Add(a, _consts[83]))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae+h*12))))
	g = base.I64_extend_i32_u(af)
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	i = aj + l0
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(w) < uint32(x) {
		goto s
	}
	y = x
t:
	L = base.I64_extend_i32_u(y) << 3
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if c != l0+16 {
		goto u
	}
	d = base.B2i32(uint64(L+16) <= uint64(g))
	goto c
s:
	y = w
	goto t
u:
	ak = base.B2i32(c < 1)
	if c < 1 {
		goto g
	}
	z = int32(uint32(c) >> 5)
	aD = *(*int64)(unsafe.Add(a, uint32(s+z&67108608+z&224)))
	if int64(uint64(aD)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		goto g
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[82]))
	j = int32(uint32(c) >> 13)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+j))))
	switch an + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		A = al
	}
x:
	k = base.I64_extend_i32_u(A)
h:
	C = base.B2i32(L <= k)
	goto f
g:
	N = -1
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(B) <= uint32(c) {
		goto y
	}
	O = base.I64_extend_i32_u(B) - base.I64_extend_i32_s(c)
z:
	if c < 1 {
		goto A
	}
	P = O
B:
	k = P
	goto h
w:
	aq = *(*int32)(unsafe.Add(a, _consts[83]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+j*12)+8))
	A = ar << 13
	goto x
v:
	ao = *(*int32)(unsafe.Add(a, _consts[83]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+j*12))))
	k = base.I64_extend_i32_u(ap)
	goto h
y:
	O = N
	goto z
A:
	P = N
	goto B
}
func Fn3748(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, e, p, ab, B, ac, ad, ae, f, C, q, r, h, i, s, D int32
	var l, E, af, j, t, g, ag, F, G, H, I, J, K, L, N, ah int32
	var u, O, ai, aj, b, v, P, w, ak, al, x, Q, n, am, y int32
	var an, c, ao, R, z, S, T, U, V, W, ap, X, aq, ar int64
	var Y, as, d, o, A, k, Z float64
	aa = m.G0
	e = aa - 16
	m.G0 = e
	p = 1
	if l0 < p {
		y = p
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[81]))
	B = int32(uint32(l0) >> 5)
	an = *(*int64)(unsafe.Add(a, uint32(ab+B&67108608+B&224)))
	if int64(uint64(an)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		y = p
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[140]))
	ae = *(*int32)(unsafe.Add(a, _consts[141]))
	if ae != 0 {
		goto h
	}
	f = ac
i:
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	q = C + l0
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) <= uint32(f) {
		n = f
		goto j
	}
	h = l0 + f<<4 + C + 16
	i = f
	s = f
k:
	c = *(*int64)(unsafe.Add(a, uint32(h+-8)))
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	Y = base.F64_reinterpret_i64(c)
	l = 1
	o = Y
	A = Y
c:
	E = base.I32_trunc_sat_f64_s(A)
	if E < 1 {
		j = l
		k = o
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(E) < uint32(af) {
		goto m
	}
	j = l
	k = o
d:
	t = 1
	if uint32(j) < 3 {
		b = t
		goto a
	}
	if j != 4 {
		Z = k
		goto n
	}
	if base.F64_lt(k, float64(2.251799813685248e+15)) != 0 {
		b = t
		goto a
	}
	Z = base.F64_add(k, float64(-2.251799813685248e+15))
n:
	g = base.I32_trunc_sat_f64_s(Z)
	if g == 0 {
		b = t
		goto a
	}
	if g < 1 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(ag) <= uint32(g) {
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[142]))
	if G == F {
		b = F
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[143]))
	J = G + -1
	z = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(j&255) | int64(-9223372036854775807-1)
	S = 33
	T = (int64(uint64(z)>>(uint(S)%64)) ^ z) * -49064778989728563
	K = J & base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))^T)
	U = *(*int64)(unsafe.Add(a, uint32(I+K<<3)))
	if U == 0 {
		b = H
		goto a
	}
	L = K
	V = U
o:
	if V != z {
		goto p
	}
	v = 1
f:
	if v == 0 {
		x = i
		goto q
	}
m:
	if s == i {
		goto r
	}
	P = 4
	w = q + 8 + i<<(uint(P)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(w))) = c
	al = *(*int32)(unsafe.Add(a, uint32(h+P)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = al
r:
	x = i + 1
q:
	Q = s + 1
	if r != Q {
		h = h + 16
		i = x
		s = Q
		goto k
	}
	n = x
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	am = *(*int32)(unsafe.Add(a, _consts[141]))
	if am != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = n
s:
	y = base.B2i32(n != r)
b:
	m.G0 = e + 16
	return y
h:
	f = ad
	goto i
l:
	if c&4398046511104 == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	d = as
	R = ao
u:
	D = base.I32_wrap_i64(R)
	if D == 4 {
		goto v
	}
	l = D
	o = d
	A = d
	goto c
t:
	d = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	R = int64(uint64(c)>>43) & 255
	goto u
v:
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		j = 4
		k = d
		goto d
	}
	l = 4
	o = d
	A = base.F64_add(d, float64(-2.251799813685248e+15))
	goto c
a:
	v = b
	goto f
e:
	ah = *(*int32)(unsafe.Add(a, _consts[81]))
	u = ah + int32(uint32(g)>>5)&134217696
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	O = int32(uint32(g) >> 4)
	X = int64(1) << (uint(base.I64_extend_i32_u(O)) % 64)
	if ap&X == 0 {
		b = 0
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[141]))
	if aj == ai {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(aq&X == 0) == 0 {
		goto g
	}
	v = 1
	goto f
p:
	N = (L + 1) & J
	W = *(*int64)(unsafe.Add(a, uint32(I+N<<3)))
	if base.B2i32(W == 0) == 0 {
		L = N
		V = W
		goto o
	}
	b = H
	goto a
g:
	ar = *(*int64)(unsafe.Add(a, uint32(u)+8))
	b = base.I32_wrap_i64(int64(uint64(ar)>>(uint(base.I64_extend_i32_u(O&63))%64))) & 1
	goto a
}
func Fn3771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, P, Q, R, S, d, c, T, q, r, e, U, V, W, g int32
	var s, h, t, u, v, i, w, X, j, Y, x, y, Z, aa, z, ab int32
	var A, B, ac, ad, ae, C, D, af, k, ag, ah, ai, l, aj, ak, E int32
	var al, am, an, ao, F, ap, G, H, aq, ar int32
	var b float64
	var n, I, J, K, L, f, N, as, O, at, au, av, aw, ax int64
	_, _ = R, T
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = o + l0
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(l1) < uint32(Q) {
		d = o
		goto h
	}
	R = Fn3770(m, l0, l1+1)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	d = S
h:
	if uint32(l1) < uint32(P) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+l0))) = l1 + 1
i:
	c = *(*int32)(unsafe.Add(a, uint32(d+l0)+4))
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = n + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	J = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(J) {
		goto k
	}
	K = J
l:
	i = d
	f = K
e:
	w = l1 << 3
	if f == 0 {
		goto m
	}
	N = f
n:
	*(*int64)(unsafe.Add(a, uint32(i+c+w))) = N
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto b
	}
	if c == l0+16 {
		goto o
	}
	X = 0
	j = *(*int32)(unsafe.Add(a, _consts[60]))
	if j == X {
		goto a
	}
	if c&15 != 0 {
		goto d
	}
	if uint32(c) < uint32(j) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	x = int32(uint32(c) >> 5)
	y = Y + x&134217472 + x&224
	as = *(*int64)(unsafe.Add(a, uint32(y)))
	O = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if as&O == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if at&O != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[80]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c+w)>>9)))) = uint8(aa)
p:
	return
c:
	i = d
	f = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto e
j:
	if base.F64_ge(b, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto c
	}
q:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
	v = d
r:
	i = v
	f = base.I64_extend_i32_u(u) | -2212217395085312
	goto e
k:
	K = 9221120237041090560
	goto l
f:
	T = 0
	q = 4
	r = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(U) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = e + r
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(e)>>4)))) = uint8(q)
	g = e
t:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	h = g + s
	L = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(b, float64(0))
	if uint64(L) < 4294967296 {
		goto u
	}
	t = 2
v:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	u = g
	v = s
	goto r
s:
	W = Fn3696(m, r, q)
	a = m.M
	g = W
	goto t
u:
	t = 1
	goto v
m:
	N = -2243003720663040
	goto n
b:
	return
o:
	ao = 0
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F == ao {
		goto b
	}
	if uint32(l0) < uint32(F) {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, _consts[81]))
	G = int32(uint32(l0) >> 5)
	H = ap + G&134217472 + G&224
	aw = *(*int64)(unsafe.Add(a, uint32(H)))
	ax = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(ax^-1) == 0 {
		goto b
	}
w:
	aq = *(*int32)(unsafe.Add(a, _consts[80]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l0)>>9)))) = uint8(ar)
	goto b
a:
	goto p
d:
	if l0 == 0 {
		goto a
	}
	z = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(j) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, _consts[81]))
	A = int32(uint32(l0) >> 5)
	B = ab + A&134217472 + A&224
	au = *(*int64)(unsafe.Add(a, uint32(B)))
	av = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(z))%64))&(av^-1) == 0 {
		goto y
	}
x:
	ac = *(*int32)(unsafe.Add(a, _consts[80]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(l0)>>9)))) = uint8(ad)
y:
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	C = ae + z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == 72 {
		goto a
	}
	if D == 246 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[82]))
	k = int32(uint32(l0) >> 13)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+k))))
	switch ag + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		goto a
	}
g:
	an = 72
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(an)
	goto a
A:
	if l0&8191 != 0 {
		goto a
	}
	goto g
z:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[83]))
	l = ai + k*12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if aj&8 == ah {
		E = k
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = ak
B:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	am = base.I32_rem_u_s(l0-E<<13, al)
	if am == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn3779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, g, d, O, P, Q, c, R, o, p, e, S, T, U, h, V int32
	var i, q, r, s, t, u, W, j, X, v, w, Y, Z, x, aa, y int32
	var z, ab, ac, ad, A, B, ae, k, af, ag, ah, l, ai, aj, C, ak int32
	var al, am, an, D, ao, E, F, ap, aq int32
	var b float64
	var n, G, H, I, J, f, K, ar, L, as, at, au, av, aw int64
	_ = R
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	g = N + l1
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) <= uint32(d) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = P
i:
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = n + -1
	if 3 < uint64(G) {
		goto c
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	H = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(H) {
		goto k
	}
	I = H
l:
	f = I
e:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = d + 1
	*(*int32)(unsafe.Add(a, uint32(s+l1))) = t
	u = d << 3
	if f == 0 {
		goto m
	}
	K = f
n:
	*(*int64)(unsafe.Add(a, uint32(s+c+u))) = K
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto b
	}
	if c == l1+16 {
		goto o
	}
	W = 0
	j = *(*int32)(unsafe.Add(a, _consts[60]))
	if j == W {
		goto a
	}
	if c&15 != 0 {
		goto d
	}
	if uint32(c) < uint32(j) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	v = int32(uint32(c) >> 5)
	w = X + v&134217472 + v&224
	ar = *(*int64)(unsafe.Add(a, uint32(w)))
	L = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if ar&L == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if as&L != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(c+u)>>9)))) = uint8(Z)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(t)
	return
h:
	Q = Fn3770(m, l1, d+1)
	a = m.M
	c = Q
	goto i
c:
	f = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto e
j:
	if base.F64_ge(b, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto c
	}
p:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
q:
	f = base.I64_extend_i32_u(r) | -2212217395085312
	goto e
k:
	I = 9221120237041090560
	goto l
f:
	R = 0
	o = 4
	p = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(S) <= uint32(e) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = e + p
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(e)>>4)))) = uint8(o)
	h = e
s:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	i = h + V
	J = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(b, float64(0))
	if uint64(J) < 4294967296 {
		goto t
	}
	q = 2
u:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	r = h
	goto q
r:
	U = Fn3696(m, p, o)
	a = m.M
	h = U
	goto s
t:
	q = 1
	goto u
m:
	K = -2243003720663040
	goto n
o:
	an = 0
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	if D == an {
		goto b
	}
	if uint32(l1) < uint32(D) {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, _consts[81]))
	E = int32(uint32(l1) >> 5)
	F = ao + E&134217472 + E&224
	av = *(*int64)(unsafe.Add(a, uint32(F)))
	aw = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aw^-1) == 0 {
		goto b
	}
v:
	ap = *(*int32)(unsafe.Add(a, _consts[80]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l1)>>9)))) = uint8(aq)
	goto b
a:
	goto b
d:
	if l1 == 0 {
		goto a
	}
	x = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(j) {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, _consts[81]))
	y = int32(uint32(l1) >> 5)
	z = aa + y&134217472 + y&224
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	au = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(x))%64))&(au^-1) == 0 {
		goto x
	}
w:
	ab = *(*int32)(unsafe.Add(a, _consts[80]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
x:
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	A = ad + x
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 72 {
		goto a
	}
	if B == 246 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	k = int32(uint32(l1) >> 13)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+k))))
	switch af + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		goto a
	}
g:
	am = 72
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(am)
	goto a
z:
	if l1&8191 != 0 {
		goto a
	}
	goto g
y:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	l = ah + k*12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if ai&8 == ag {
		C = k
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = aj
A:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	al = base.I32_rem_u_s(l1-C<<13, ak)
	if al == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn3792(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var ar, g, as, H, I, h, at, au, av, r, aw, ax, s, ay, az, aA int32
	var J, K, i, aB, aC, aD, t, aE, L, aF, N, O, j, aG, aH, aI int32
	var u, aJ, aK, v, aL, d, P, Q, aM, b, e, aN, aO, aP, w, aQ int32
	var R, x, k, aR, aS, S, aT, aU, aV, aW, T, U, y, l, aX, aY int32
	var aZ, V, a0, c, f, a1, a2, a3, z, a4, W, A, n, a5, a6, X int32
	var a7, a8, a9, ba, o, bb, bc, Y int32
	var bd, be, bf, Z, B, bg, bh, aa, ab, C, ac, D, ad, ae, p, af int64
	var ag, ah, bi, bj, bk, ai, E, bl, bm, aj, ak, F, al, G, am, an int64
	var q, ao, ap, aq, bn int64
	_, _, _, _, _, _, _, _, _, _, _ = as, aw, aA, aF, aJ, aO, aT, aW, a2, a7, ba
	ar = m.G0
	g = ar - 32
	m.G0 = g
	if base.F64_eq(l1, l1) != 0 {
		goto h
	}
	as = 0
	H = 195
	I = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(at) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = h + I
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(H)
	r = h
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	s = r + ax
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	ay = int32(*(*uint16)(unsafe.Add(a, _consts[144])))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(az)
a:
	m.G0 = g + 32
	return
h:
	if base.F64_ne(l1, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	aA = 0
	J = 195
	K = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(aB) <= uint32(i) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = i + K
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(i)>>4)))) = uint8(J)
	t = i
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	L = t + aE
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 8751735898823355977
	*(*int32)(unsafe.Add(a, uint32(L))) = 8
	goto a
i:
	av = Fn3696(m, I, H)
	a = m.M
	r = av
	goto j
k:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto n
	}
	aF = 0
	N = 195
	O = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(aG) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = j + O
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(j)>>4)))) = uint8(N)
	u = j
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	v = u + aK
	*(*int32)(unsafe.Add(a, uint32(v))) = 9
	bd = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bd
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(aL)
	goto a
l:
	aD = Fn3696(m, K, J)
	a = m.M
	t = aD
	goto m
n:
	d = Fn3791(m, g, l1)
	a = m.M
	P = d + 4
	if uint32(P) < 8193 {
		goto q
	}
	Q = 195
	aM = m.G0
	b = aM - 32
	m.G0 = b
	e = P
c:
	aN = *(*int32)(unsafe.Add(a, _consts[60]))
	if aN != 0 {
		goto r
	}
	Fn3698(m)
	a = m.M
	goto c
o:
	aI = Fn3696(m, O, N)
	a = m.M
	u = aI
	goto p
b:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = bc + o
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	if d == bb {
		goto s
	}
	base.MemoryCopy(m, Y+4, g, d)
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto a
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+11)>>3))+uint32(_consts[62]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[8]))))
	y = T * 12
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aX) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = l + U
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	aZ = 195
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>4)))) = uint8(aZ)
	o = l
	goto b
u:
	o = S
	goto b
v:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bi = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(bi) >> 20)
	aV = *(*int32)(unsafe.Add(a, _consts[65]))
	aW = Fn3668(m, aV, 33562026, b)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = k + R
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(k)>>4)))) = uint8(Q)
	S = k
	goto d
r:
	aO = 0
	be = *(*int64)(unsafe.Add(a, _consts[66]))
	bf = *(*int64)(unsafe.Add(a, _consts[67]))
	Z = be + bf
	B = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bg = *(*int64)(unsafe.Add(a, _consts[69]))
	if bg < 51 {
		D = B
		goto x
	}
	bh = *(*int64)(unsafe.Add(a, _consts[70]))
	aa = bh << 1
	ab = 134217728
	if aa < ab {
		goto y
	}
	C = ab
z:
	if B < C {
		goto A
	}
	ac = B
B:
	D = ac
x:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ae) < uint64(ad) {
		goto C
	}
	p = 0
D:
	af = 1048576
	if uint64(af) < uint64(p) {
		goto E
	}
	ag = af
F:
	if uint64(p) < uint64(D) {
		goto G
	}
	ah = D
H:
	if Z < ah {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, Z)
	a = m.M
I:
	if uint32(e) < 8193 {
		goto J
	}
	aP = Fn3718(m, e, Q)
	a = m.M
	S = aP
	goto d
y:
	C = aa
	goto z
A:
	ac = C
	goto B
C:
	p = int64(uint64(ad-ae) >> 2)
	goto D
E:
	ag = p
	goto F
G:
	ah = ag
	goto H
J:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[62]))))
	aQ = Fn3716(m, w)
	a = m.M
	if aQ == 0 {
		goto v
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	x = w * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aR) <= uint32(k) {
		e = R
		goto c
	}
	goto w
t:
	V = 195
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	f = U
e:
	a1 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a1 != 0 {
		goto K
	}
	Fn3698(m)
	a = m.M
	goto e
L:
	o = X
	goto b
M:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	bn = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bn) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[65]))
	ba = Fn3668(m, a9, 33562026, c)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto L
g:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = n + W
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(n)>>4)))) = uint8(V)
	X = n
	goto f
K:
	a2 = 0
	bj = *(*int64)(unsafe.Add(a, _consts[66]))
	bk = *(*int64)(unsafe.Add(a, _consts[67]))
	ai = bj + bk
	E = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bl = *(*int64)(unsafe.Add(a, _consts[69]))
	if bl < 51 {
		G = E
		goto N
	}
	bm = *(*int64)(unsafe.Add(a, _consts[70]))
	aj = bm << 1
	ak = 134217728
	if aj < ak {
		goto O
	}
	F = ak
P:
	if E < F {
		goto Q
	}
	al = E
R:
	G = al
N:
	am = 134217728
	an = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(an) < uint64(am) {
		goto S
	}
	q = 0
T:
	ao = 1048576
	if uint64(ao) < uint64(q) {
		goto U
	}
	ap = ao
V:
	if uint64(q) < uint64(G) {
		goto W
	}
	aq = G
X:
	if ai < aq {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn3717(m, ai)
	a = m.M
Y:
	if uint32(f) < 8193 {
		goto Z
	}
	a3 = Fn3718(m, f, V)
	a = m.M
	X = a3
	goto f
O:
	F = aj
	goto P
Q:
	al = F
	goto R
S:
	q = int64(uint64(am-an) >> 2)
	goto T
U:
	ap = q
	goto V
W:
	aq = ap
	goto X
Z:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[62]))))
	a4 = Fn3716(m, z)
	a = m.M
	if a4 == 0 {
		goto M
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[8]))))
	A = z * 12
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if uint32(a5) <= uint32(n) {
		f = W
		goto e
	}
	goto g
	goto g
}
func Fn3811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, c, aJ, aK, b, aL, aM, H, d, aN, I, aO, J, K, aP, L int32
	var N, aQ, aR, aS, O, aT, aU, q, aV, aW, aX, r, aY, aZ, P, a0 int32
	var a1, a2, a3, e, Q, a4, a5, a6, n, j, R, h, S, k, T, i int32
	var s, o, l, a7, U, a8, a9, ba, t, u, v, V, w, bb, W, X int32
	var bc, Y, Z, aa, ab, bd, be, bf, x, ac, ad, ae, f, bg, af, ag int32
	var bh, ah, ai, bi, bj, bk, aj, bl, bm, y, bn, bo, bp, z, bq, br int32
	var ak, bs, bt, bu, bv, bw, bx, al, am, by, an, ao, bz, bA, bB, ap int32
	var aq, bC, A, bD, bE, bF, B, bG, bH, ar, bI, bJ, bK, C, as, at int32
	var au, g, bL, av, aw, bM, ax, ay, bN, bO, bP, az, bQ, bR, D, bS int32
	var bT, bU, E, bV, bW, aA, bX, bY, bZ, b0, b1, b2, aB, aC, b3, aD int32
	var aE, b4, b5, b6, aF, aG, b7, F, b8, b9, ca, G, cb, cc, aH, cd int32
	var ce, cf, cg, p, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA int64
	var cB float64
	_, _, _, _ = a3, a4, bd, ci
	aI = m.G0
	c = aI - 48
	m.G0 = c
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cj != 32 {
		goto m
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	cB = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = base.I32_trunc_sat_f64_u(cB)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK+b)+34)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aM+b)+32)))
	if H == aJ {
		goto n
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	d = Fn3809(m, l1, c+32, base.B2i32(H == 2))
	a = m.M
	aN = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	cm = *(*int64)(unsafe.Add(a, uint32(I+b)))
	*(*int64)(unsafe.Add(a, uint32(d+I)+16)) = cm
	if d == aN {
		goto c
	}
	aO = 0
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J == aO {
		goto c
	}
	K = int32(uint32(d) >> 4)
	if uint32(d) < uint32(J) {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, _consts[81]))
	L = int32(uint32(d) >> 5)
	N = aP + L&134217472 + L&224
	cn = *(*int64)(unsafe.Add(a, uint32(N)))
	co = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if cn&(int64(1)<<(uint(base.I64_extend_i32_u(K))%64))&(co^-1) == 0 {
		goto p
	}
o:
	aQ = *(*int32)(unsafe.Add(a, _consts[80]))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(d)>>9)))) = uint8(aR)
p:
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	O = aS + K
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch aT + -246 {
	case 0, 2:
		goto c
	default:
	}
	aU = *(*int32)(unsafe.Add(a, _consts[82]))
	q = int32(uint32(d) >> 13)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+q))))
	switch aV + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	if d == 0 {
		goto f
	}
	a3 = 0
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	Q = *(*int32)(unsafe.Add(a, _consts[149]))
	if e == Q {
		goto s
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[150]))
	a6 = *(*int32)(unsafe.Add(a, _consts[151]))
	Y = e
	Z = Q
	aa = a5
	ab = a6
t:
	*(*int32)(unsafe.Add(a, uint32(ab+(Z+-1)&(Y+aa)<<2))) = d
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = be + 1
f:
	m.G0 = c + 48
	return
m:
	cg = m.G0
	p = cg - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33561672
	*(*int32)(unsafe.Add(a, uint32(p))) = 33561850
	ch = *(*int32)(unsafe.Add(a, _consts[65]))
	ci = Fn3668(m, ch, 33561868, p)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cq
	bf = 0
	x = Fn3809(m, l1, c+16, bf)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = ac + b
	ae = 12
	f = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = x
d:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bw+b+ae))) = x
	if b == bv {
		goto b
	}
	bx = 0
	al = *(*int32)(unsafe.Add(a, _consts[60]))
	if al == bx {
		goto b
	}
	am = int32(uint32(b) >> 4)
	if uint32(b) < uint32(al) {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, _consts[81]))
	an = int32(uint32(b) >> 5)
	ao = by + an&134217472 + an&224
	ct = *(*int64)(unsafe.Add(a, uint32(ao)))
	cu = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if ct&(int64(1)<<(uint(base.I64_extend_i32_u(am))%64))&(cu^-1) == 0 {
		goto w
	}
v:
	bz = *(*int32)(unsafe.Add(a, _consts[80]))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(b)>>9)))) = uint8(bA)
w:
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = bB + am
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aq == 32 {
		goto b
	}
	if aq == 246 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, _consts[82]))
	A = int32(uint32(b) >> 13)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+A))))
	switch bD + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cw
	C = Fn3809(m, l1, c, 1)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = as + b
	au = 20
	g = *(*int32)(unsafe.Add(a, uint32(at+au)))
	if g != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(at+16))) = C
e:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b1+b+au))) = C
	if b == b0 {
		goto a
	}
	b2 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[60]))
	if aB == b2 {
		goto a
	}
	aC = int32(uint32(b) >> 4)
	if uint32(b) < uint32(aB) {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[81]))
	aD = int32(uint32(b) >> 5)
	aE = b3 + aD&134217472 + aD&224
	cz = *(*int64)(unsafe.Add(a, uint32(aE)))
	cA = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if cz&(int64(1)<<(uint(base.I64_extend_i32_u(aC))%64))&(cA^-1) == 0 {
		goto B
	}
A:
	b4 = *(*int32)(unsafe.Add(a, _consts[80]))
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(b)>>9)))) = uint8(b5)
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = b6 + aC
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 32 {
		goto a
	}
	if aG == 246 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[82]))
	F = int32(uint32(b) >> 13)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+F))))
	switch b8 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
a:
	goto f
g:
	a2 = 248
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(a2)
	goto c
r:
	if d&8191 != 0 {
		goto c
	}
	goto g
q:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[83]))
	r = aX + q*12
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aY&8 == aW {
		P = q
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = aZ
E:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	a1 = base.I32_rem_u_s(d-P<<13, a0)
	if a1 == 0 {
		goto g
	}
	goto c
F:
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if e != 0 {
		goto G
	}
	n = 64
H:
	j = Fn1420(m, n<<2)
	a = m.M
	if j == 0 {
		goto F
	}
	R = 0
	h = *(*int32)(unsafe.Add(a, _consts[151]))
	if e == R {
		goto h
	}
	S = e & 3
	k = e + -1
	T = *(*int32)(unsafe.Add(a, _consts[150]))
	if uint32(e) < 4 {
		u = R
		goto I
	}
	i = j
	s = 0
J:
	o = T + s
	l = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(h+o&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	U = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(h+(o+1)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h+(o+l)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h+(o+3)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ba
	t = s + U
	if e&-4 != t {
		i = i + 16
		s = t
		goto J
	}
	if S == 0 {
		goto h
	}
	u = t
I:
	v = u + T
	V = S
	w = j + u<<2
K:
	bb = *(*int32)(unsafe.Add(a, uint32(h+v&k<<2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	W = V + -1
	if W != 0 {
		v = v + 1
		V = W
		w = w + 4
		goto K
	}
h:
	Fn1422(m, h)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = n
	*(*int32)(unsafe.Add(a, _consts[151])) = j
	*(*int32)(unsafe.Add(a, _consts[150])) = X
	bc = *(*int32)(unsafe.Add(a, _consts[148]))
	Y = bc
	Z = n
	aa = X
	ab = j
	goto t
G:
	n = e << 1
	goto H
u:
	*(*int32)(unsafe.Add(a, uint32(ac+f)+24)) = x
	bg = 0
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	if af == bg {
		goto d
	}
	ag = int32(uint32(f) >> 4)
	if uint32(f) < uint32(af) {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, _consts[81]))
	ah = int32(uint32(f) >> 5)
	ai = bh + ah&134217472 + ah&224
	cr = *(*int64)(unsafe.Add(a, uint32(ai)))
	cs = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if cr&(int64(1)<<(uint(base.I64_extend_i32_u(ag))%64))&(cs^-1) == 0 {
		goto M
	}
L:
	bi = *(*int32)(unsafe.Add(a, _consts[80]))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(f)>>9)))) = uint8(bj)
M:
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = bk + ag
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch bl + -246 {
	case 0, 2:
		goto d
	default:
	}
	bm = *(*int32)(unsafe.Add(a, _consts[82]))
	y = int32(uint32(f) >> 13)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+y))))
	switch bn + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		goto d
	}
i:
	bu = 248
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bu)
	goto d
O:
	if f&8191 != 0 {
		goto d
	}
	goto i
N:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[83]))
	z = bp + y*12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if bq&8 == bo {
		ak = y
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ak = br
P:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bt = base.I32_rem_u_s(f-ak<<13, bs)
	if bt == 0 {
		goto i
	}
	goto d
j:
	bK = 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bK)
	goto b
y:
	if b&8191 != 0 {
		goto b
	}
	goto j
x:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[83]))
	B = bF + A*12
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if bG&8 == bE {
		ar = A
		goto Q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = bH
Q:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	bJ = base.I32_rem_u_s(b-ar<<13, bI)
	if bJ == 0 {
		goto j
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(as+g)+24)) = C
	bL = 0
	av = *(*int32)(unsafe.Add(a, _consts[60]))
	if av == bL {
		goto e
	}
	aw = int32(uint32(g) >> 4)
	if uint32(g) < uint32(av) {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, _consts[81]))
	ax = int32(uint32(g) >> 5)
	ay = bM + ax&134217472 + ax&224
	cx = *(*int64)(unsafe.Add(a, uint32(ay)))
	cy = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if cx&(int64(1)<<(uint(base.I64_extend_i32_u(aw))%64))&(cy^-1) == 0 {
		goto S
	}
R:
	bN = *(*int32)(unsafe.Add(a, _consts[80]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(g)>>9)))) = uint8(bO)
S:
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	az = bP + aw
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	switch bQ + -246 {
	case 0, 2:
		goto e
	default:
	}
	bR = *(*int32)(unsafe.Add(a, _consts[82]))
	D = int32(uint32(g) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+D))))
	switch bS + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto e
	}
k:
	bZ = 248
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bZ)
	goto e
U:
	if g&8191 != 0 {
		goto e
	}
	goto k
T:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[83]))
	E = bU + D*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bV&8 == bT {
		aA = D
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aA = bW
V:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bY = base.I32_rem_u_s(g-aA<<13, bX)
	if bY == 0 {
		goto k
	}
	goto e
l:
	cf = 32
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cf)
	goto a
D:
	if b&8191 != 0 {
		goto a
	}
	goto l
C:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[83]))
	G = ca + F*12
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if cb&8 == b9 {
		aH = F
		goto W
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aH = cc
W:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ce = base.I32_rem_u_s(b-aH<<13, cd)
	if ce == 0 {
		goto l
	}
	goto a
	goto a
}
func Fn3816(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, c, k, d, e, l, n, o, p int32
	var q, r, s, t, u, v int64
	_ = o
	f = 0
	g = m.G0
	m.G0 = g - 16
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = h
	q = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = q
	r = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = r
	i = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c == j {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[81]))
	d = int32(uint32(b) >> 5)
	e = k + d&134217472 + d&224
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	t = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[80]))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(b)>>9)))) = uint8(n)
a:
	o = 0
	u = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, _consts[154])) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, _consts[153])) = v
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[155])) = p
	Fn3697(m, 33561702)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3839(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, s, t, b, k, l, u, v, w, n, o, c, x float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370496 <= a {
		goto c
	}
	p = base.F64_eq(l0, float64(0))
	if p != 0 {
		goto d
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
e:
	if p != 0 {
		d = j
		goto a
	}
	if a < 0 {
		d = j
		goto a
	}
	g = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	h = a & 4294967295
b:
	r = base.I32_wrap_i64(g) + 614242
	s = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	t = base.F64_mul(s, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	u = float64(0.4342944818781689)
	v = base.F64_mul(l, u)
	w = base.F64_add(t, v)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	x = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(w, base.F64_add(base.F64_add(v, base.F64_sub(t, w)), base.F64_add(base.F64_mul(x, u), base.F64_add(base.F64_mul(s, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(x, l), float64(2.5082946711645275e-11))))))
a:
	return d
c:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	e = a & 4294967295
	q = -1023
	f = int64(uint64(a) >> 32)
	if f != 1072693248 {
		g = f
		i = q
		h = e
		goto b
	}
	if e != 0 {
		g = f
		i = q
		h = e
		goto b
	}
	d = float64(0)
	goto a
d:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
}
func Fn3843(m *base.Module, l0 float64, l1 float64) float64 {
	var b, i, a, v, w, x, y, z, A, B, C, D, E, F, j, k int64
	var l, n, G, H, o, p, c, q, I, r, J int64
	var K, d, s, L, M, N, e, O, P, Q, R, t, f, g, S, T int32
	var u, U, V, h int32
	var W, X float64
	b = base.I64_reinterpret_f64(l1)
	i = b << 1
	if i == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	K = 2047
	d = base.I32_wrap_i64(int64(uint64(a)>>52)) & K
	if d != K {
		goto f
	}
a:
	W = base.F64_mul(l0, l1)
	return base.F64_div(W, W)
f:
	v = a << 1
	if uint64(i) < uint64(v) {
		goto g
	}
	if v == i {
		goto h
	}
	X = l0
i:
	return X
g:
	s = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if d != 0 {
		goto j
	}
	L = 0
	w = a << 12
	if w < 0 {
		e = L
		goto k
	}
	x = w
	M = L
l:
	N = M + -1
	y = x << 1
	if -1 < y {
		x = y
		M = N
		goto l
	}
	e = N
k:
	z = a << (uint(base.I64_extend_i32_u(1-e)) % 64)
	if s != 0 {
		B = z
		O = e
		goto b
	}
	C = z
	P = e
m:
	D = b << 12
	if 0 <= D {
		goto n
	}
	t = 0
o:
	j = b << (uint(base.I64_extend_i32_u(1-t)) % 64)
	k = C
	f = P
	g = t
p:
	if f <= g {
		o = k
		u = f
		goto c
	}
	l = k
	S = f
q:
	n = l - j
	if n <= -1 {
		G = l
		goto d
	}
	if n != 0 {
		G = n
		goto d
	}
	return base.F64_mul(l0, float64(0))
h:
	X = base.F64_mul(l0, float64(0))
	goto i
b:
	j = b&4503599627370495 | 4503599627370496
	k = B
	f = O
	g = s
	goto p
j:
	A = a&4503599627370495 | 4503599627370496
	if s == 0 {
		C = A
		P = d
		goto m
	}
	B = A
	O = d
	goto b
n:
	E = D
	Q = 0
r:
	R = Q + -1
	F = E << 1
	if -1 < F {
		E = F
		Q = R
		goto r
	}
	t = R
	goto o
c:
	p = o - j
	if p <= -1 {
		c = o
		goto e
	}
	if p != 0 {
		c = p
		goto e
	}
	return base.F64_mul(l0, float64(0))
s:
	o = H
	u = g
	goto c
d:
	H = G << 1
	T = S + -1
	if g < T {
		l = H
		S = T
		goto q
	}
	goto s
e:
	if 4503599627370495 < uint64(c) {
		r = c
		h = u
		goto t
	}
	q = c
	U = u
u:
	V = U + -1
	I = q << 1
	if uint64(q) < 2251799813685248 {
		q = I
		U = V
		goto u
	}
	r = I
	h = V
t:
	if h <= 0 {
		goto v
	}
	J = r + -4503599627370496 | base.I64_extend_i32_u(h)<<52
w:
	return base.F64_reinterpret_i64(J | a&int64(-9223372036854775807-1))
v:
	J = int64(uint64(r) >> (uint(base.I64_extend_i32_u(1-h)) % 64))
	goto w
}
func Fn3859(m *base.Module, l0 int64, l1 int64) float64 {
	d := m.M
	var y, a, o, p, e, q, g int32
	var c, i, r, s, t, f, u, j, k, v, l, n, w, z, h, A int64
	var B, x, b int64
	y = m.G0
	a = y - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4899634919602388992) <= uint64(c+-4323737117252386816) {
		t = 9223090561878065152
		if c == t {
			o = base.B2i32(l0 != 0)
		} else {
			o = base.B2i32(uint64(t) < uint64(c))
		}
		if o != 0 {
			b = (int64(uint64(l0)>>60)|c<<4)&2251799813685247 | 9221120237041090560
		} else {
			if uint64(c) <= 4899634919602388991 {
				p = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 15361 - p
				if uint32(e) <= 112 {
					q = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (p + -1) & 127
					if g <= 63 {
						if g == 0 {
							j = l0
							k = f
						} else {
							u = base.I64_extend_i32_u(g)
							j = l0 << (uint(u) % 64)
							k = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(u)%64)
						}
					} else {
						j = 0
						k = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(q))) = j
					*(*int64)(unsafe.Add(d, uint32(q)+8)) = k
					if e <= 63 {
						if e == 0 {
							l = l0
							n = f
						} else {
							v = base.I64_extend_i32_u(e)
							l = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(v)%64))
							n = int64(uint64(f) >> (uint(v) % 64))
						}
					} else {
						l = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						n = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = l
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = n
					w = *(*int64)(unsafe.Add(d, uint32(a)))
					z = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = int64(uint64(w)>>60) | z<<4
					A = *(*int64)(unsafe.Add(d, uint32(a)+16))
					B = *(*int64)(unsafe.Add(d, uint32(a)+24))
					x = w&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(A|B != 0))
					if uint64(x) < 576460752303423489 {
						if x != 576460752303423488 {
							b = h
						} else {
							b = h&1 + h
						}
					} else {
						b = h + 1
					}
				} else {
					b = 0
				}
			} else {
				b = 9218868437227405312
			}
		}
	} else {
		i = int64(uint64(l0)>>60) | c<<4
		r = l0 & 1152921504606846975
		if uint64(r) <= 576460752303423488 {
			s = i + 4611686018427387904
			if r != 576460752303423488 {
				b = s
			} else {
				b = s + i&1
			}
		} else {
			b = i + 4611686018427387905
		}
	}
	m.G0 = a + 32
	return base.F64_reinterpret_i64(b | l1&int64(-9223372036854775807-1))
}
